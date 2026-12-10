// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"bytes"
	"cmp"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	// XMLReplace updates an existing scalar value. It is the default operation.
	XMLReplace XMLPatchOp = "replace"
	// XMLAdd inserts a missing field or an array record.
	XMLAdd XMLPatchOp = "add"
	// XMLRemove deletes an existing field or array record.
	XMLRemove XMLPatchOp = "remove"
)

// XMLPatchOp selects how an edit changes a model field.
type XMLPatchOp string

// XMLEdit addresses a scalar field, object or array record through the CE model.
type XMLEdit struct {
	// Path is a JSON Pointer using JSON field names and zero-based array indices.
	Path string `json:"path"`

	// Value is the unescaped XML value, including the lexical form of numbers and flags.
	Value string `json:"value"`

	// Op defaults to [XMLReplace]. [XMLRemove] requires an empty Value.
	Op XMLPatchOp `json:"op,omitempty"`

	// Record is a JSON object for [XMLAdd] at a missing object, array index or "-". Leave Value empty.
	Record json.RawMessage `json:"record,omitempty"`
}

// xmlProperty connects a model property to its representation in the XML index.
type xmlProperty struct {
	typ  reflect.Type // typ identifies arrays and the scalar value type.
	name string       // name is the local XML name.
	attr bool         // attr selects an attribute instead of a child element.
}

// xmlPatchTarget identifies a field on an original parent, optionally with a terminal array index.
type xmlPatchTarget struct {
	parent xmlRef      // parent contains the field before any edit.
	index  string      // index is empty for scalar fields and singular objects.
	field  xmlProperty // field supplies the XML name and Go type.
}

// xmlListKey distinguishes repeated fields of different parents or element names.
type xmlListKey struct {
	name   string // name identifies the repeated child field.
	parent int    // parent is the index of the containing element.
}

// xmlLists caches sibling indices for batches that edit many entries in a large catalog.
type xmlLists map[xmlListKey][]int

// xmlReplacement describes one splice in the original document.
type xmlReplacement struct {
	value string     // value is encoded for the selected XML context.
	path  string     // path identifies a conflicting edit.
	span  sourceSpan // span refers to the original input, regardless of earlier edits.
}

// PatchXML applies all edits to the same original document and returns an independent copy.
//
// On failure it returns nil and leaves data unchanged.
// Scalar fields support replacement, addition and removal.
// Singular objects support addition with Record and removal.
// Array records support insertion before an original index,
// append at "-" or the original length, and removal.
// Multiple appends at "-" retain request order. All parents must already exist.
//
// Paths use the JSON representation of kind, without the XML root name.
// Missing parents and missing replacement or removal targets return [ErrXMLPatchPath].
// Ambiguous targets, existing add targets and repeated edits return [ErrXMLPatchConflict].
// An unrepresentable value or a result that fails typed decoding returns [ErrXMLPatchValue].
// Use [ValidateContentAs] separately for semantic checks.
func PatchXML(kind Kind, data []byte, edits ...XMLEdit) ([]byte, error) {
	format, _ := DefaultRegistry().Get(kind)
	model, ok := format.(xmlModel)

	if !ok {
		return nil, fmt.Errorf("patch XML: %w: %q", ErrUnsupportedKind, kind)
	}

	src := validationSource{data: data}
	if _, err := src.checkXMLDocument("", model); err != nil {
		return nil, fmt.Errorf("index XML: %w", err)
	}

	changes, err := planXMLEdits(src.xmlRoot(), edits)
	if err != nil {
		return nil, err
	}

	result, err := applyXMLReplacements(data, changes)
	if err != nil {
		return nil, err
	}

	// Decode only the result so a patch can repair an invalid typed value.
	if _, err := format.Decode(result); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrXMLPatchValue, err)
	}

	return result, nil
}

// planXMLEdits groups insertions so a self-closing parent expands only once.
func planXMLEdits(root xmlRef, edits []XMLEdit) ([]xmlReplacement, error) {
	lists := make(xmlLists)
	seen := make(map[string]struct{}, len(edits))
	additions := make(xmlInsertions)
	changes := make([]xmlReplacement, 0, len(edits))

	for _, edit := range edits {
		appendRecord := edit.Op == XMLAdd && strings.HasSuffix(edit.Path, "/-")
		if _, exists := seen[edit.Path]; exists && !appendRecord {
			return nil, fmt.Errorf("%w: %q", ErrXMLPatchConflict, edit.Path)
		}

		seen[edit.Path] = struct{}{}

		target, err := lists.resolve(root, edit.Path)
		if err != nil {
			return nil, fmt.Errorf("patch %q: %w", edit.Path, err)
		}

		parent, field := target.parent, target.field
		if target.index != "" || !field.attr && parent.node().model.children[field.name] != nil {
			change, err := lists.editRecord(target, edit, additions)
			if err != nil {
				return nil, fmt.Errorf("patch %q: %w", edit.Path, err)
			}

			if change != nil {
				changes = append(changes, *change)
			}

			continue
		}

		if edit.Record != nil {
			return nil, fmt.Errorf("patch %q: %w", edit.Path, ErrXMLPatchValue)
		}

		if edit.Op == XMLAdd {
			if err := additions.group(parent, edit.Path).add(parent, field, edit); err != nil {
				return nil, fmt.Errorf("add %q: %w", edit.Path, err)
			}

			continue
		}

		change, err := parent.editField(field, edit)
		if err != nil {
			return nil, fmt.Errorf("patch %q: %w", edit.Path, err)
		}

		changes = append(changes, change)
	}

	for parent, group := range additions {
		changes = group.appendChanges(changes, parent)
	}

	return changes, nil
}

// xmlPointerToken encodes a JSON property as a single reference token.
func xmlPointerToken(name string) string {
	return strings.ReplaceAll(strings.ReplaceAll(name, "~", "~0"), "/", "~1")
}

// resolve follows model fields to the existing parent of a scalar or record.
func (lists xmlLists) resolve(row xmlRef, pointer string) (xmlPatchTarget, error) {
	path, ok := strings.CutPrefix(pointer, "/")
	if !ok {
		return xmlPatchTarget{}, ErrXMLPatchPath
	}

	tokens := strings.Split(path, "/")

	for {
		model := row.node().model
		if model == nil {
			return xmlPatchTarget{}, ErrXMLPatchPath
		}

		field, found := model.properties[tokens[0]]
		if !found {
			return xmlPatchTarget{}, ErrXMLPatchPath
		}

		tokens = tokens[1:]
		if len(tokens) == 0 {
			if field.typ.Kind() == reflect.Slice {
				return xmlPatchTarget{}, ErrXMLPatchPath
			}

			return xmlPatchTarget{parent: row, field: field}, nil
		}

		if field.attr {
			return xmlPatchTarget{}, ErrXMLPatchPath
		}

		var err error

		if field.typ.Kind() == reflect.Slice {
			if len(tokens) == 1 && tokens[0] != "" {
				return xmlPatchTarget{parent: row, field: field, index: tokens[0]}, nil
			}

			if len(tokens) < 2 {
				return xmlPatchTarget{}, ErrXMLPatchPath
			}

			row, err = lists.item(row, field.name, tokens[0])
			tokens = tokens[1:]
		} else {
			row, err = row.onlyChild(field.name)
		}

		if err != nil {
			return xmlPatchTarget{}, err
		}
	}
}

// editField applies the stricter checks required when deleting markup.
func (r xmlRef) editField(field xmlProperty, edit XMLEdit) (xmlReplacement, error) {
	switch edit.Op {
	case XMLRemove:
		if edit.Value != "" {
			return xmlReplacement{}, ErrXMLPatchValue
		}

	case "", XMLReplace:
		if edit.Value == "" && field.requiresValue() {
			return xmlReplacement{}, ErrXMLPatchValue
		}

	default:
		return xmlReplacement{}, fmt.Errorf("%w: operation %q", ErrXMLPatchValue, edit.Op)
	}

	if field.attr {
		return r.patchAttribute(field.name, edit)
	}

	child, err := r.onlyChild(field.name)
	if err != nil {
		return xmlReplacement{}, err
	}

	if edit.Op == XMLRemove {
		return child.removeElement(edit.Path)
	}

	return child.patchText(edit)
}

// requiresValue prevents encoding/xml from silently converting empty numbers to zero.
func (field xmlProperty) requiresValue() bool {
	typ := field.typ
	if typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}

	return typ.Kind() != reflect.String && typ.Kind() != reflect.Struct &&
		typ.Kind() != reflect.Slice && typ != reflect.TypeFor[WeatherToggle]()
}

// list returns the original sibling indices shared by all edits on this parent.
func (lists xmlLists) list(parent xmlRef, name string) []int {
	key := xmlListKey{parent: parent.index, name: name}
	items, found := lists[key]

	if !found {
		for child := range parent.children(name) {
			items = append(items, child.index)
		}

		lists[key] = items
	}

	return items
}

// xmlArrayIndex accepts only canonical nonnegative decimal indices.
func xmlArrayIndex(token string) (int, error) {
	index, err := strconv.Atoi(token)
	if err != nil || index < 0 || strconv.Itoa(index) != token {
		return 0, ErrXMLPatchPath
	}

	return index, nil
}

// item resolves an existing entry when navigating into a nested object.
func (lists xmlLists) item(parent xmlRef, name, token string) (xmlRef, error) {
	index, err := xmlArrayIndex(token)
	if err != nil {
		return xmlRef{}, err
	}

	items := lists.list(parent, name)
	if index >= len(items) {
		return xmlRef{}, ErrXMLPatchPath
	}

	return xmlRef{source: parent.source, index: items[index]}, nil
}

// onlyChild refuses repeated singular fields even when the decoder merges them.
func (r xmlRef) onlyChild(name string) (xmlRef, error) {
	var match xmlRef

	for child := range r.children(name) {
		if match.source != nil {
			return xmlRef{}, ErrXMLPatchConflict
		}

		match = child
	}

	if match.source == nil {
		return xmlRef{}, ErrXMLPatchPath
	}

	return match, nil
}

// patchAttribute requires a unique local name across namespace prefixes.
func (r xmlRef) patchAttribute(name string, edit XMLEdit) (xmlReplacement, error) {
	attr, repeated := r.attributeSpan(name)
	if repeated {
		return xmlReplacement{}, ErrXMLPatchConflict
	}

	if attr.name.start == 0 {
		return xmlReplacement{}, ErrXMLPatchPath
	}

	if edit.Op == XMLRemove {
		return xmlReplacement{
			path: edit.Path,
			span: sourceSpan{start: skipXMLSpaceBack(r.source.data, attr.name.start), end: attr.value.end + 1},
		}, nil
	}

	return edit.replacement(attr.value, false)
}

// patchText preserves layout and CDATA wrappers.
// Diagnostic fallback ranges may cover entire tags and must never be used for writes.
func (r xmlRef) patchText(edit XMLEdit) (xmlReplacement, error) {
	node := r.node()
	if node.model != nil {
		return xmlReplacement{}, ErrXMLPatchPath
	}

	if node.text.end == 0 {
		return r.patchEmptyText(edit)
	}

	span, ok := r.scalar()
	if !ok {
		return xmlReplacement{}, ErrXMLPatchConflict
	}

	cdata := span.start != node.text.start
	raw := r.source.data[span.start:span.end]
	content := bytes.Trim(raw, " \t\r\n")
	span.start += bytes.Index(raw, content)
	span.end = span.start + len(content)

	return edit.replacement(span, cdata)
}

// patchEmptyText fills a blank leaf. Only a single CDATA wrapper may contain markup.
func (r xmlRef) patchEmptyText(edit XMLEdit) (xmlReplacement, error) {
	node := r.node()
	data := r.source.data

	if node.open.end == node.end {
		change, err := edit.replacement(sourceSpan{}, false)
		if err != nil {
			return xmlReplacement{}, err
		}

		name := r.name()
		change.span = sourceSpan{start: skipXMLSpaceBack(data, node.end-2), end: node.end}
		change.value = ">" + change.value + "</" + string(data[name.start:name.end]) + ">"

		return change, nil
	}

	body := data[node.open.end:node.end]
	body = body[:bytes.LastIndexByte(body, '<')]
	span := sourceSpan{start: node.open.end, end: node.open.end + len(body)}

	if len(bytes.TrimSpace(body)) == 0 {
		return edit.replacement(span, false)
	}

	trimmed := bytes.Trim(body, " \t\r\n")
	if !bytes.HasPrefix(trimmed, []byte("<![CDATA[")) || bytes.Index(trimmed, []byte("]]>")) != len(trimmed)-3 {
		return xmlReplacement{}, ErrXMLPatchConflict
	}

	span.start += bytes.Index(body, trimmed)
	span.end = span.start + len(trimmed)

	return edit.replacement(r.source.xmlTextSpan(span), true)
}

// validXMLValue rejects characters that encoding/xml would silently replace with U+FFFD.
func validXMLValue(value string) bool {
	if !utf8.ValidString(value) {
		return false
	}

	for _, ch := range value {
		if (ch < 0x20 && ch != '\t' && ch != '\r' && ch != '\n') || ch == 0xfffe || ch == 0xffff {
			return false
		}
	}

	return true
}

// replacement escapes one scalar for its XML context.
func (edit XMLEdit) replacement(span sourceSpan, cdata bool) (xmlReplacement, error) {
	if !validXMLValue(edit.Value) {
		return xmlReplacement{}, ErrXMLPatchValue
	}

	value := edit.Value
	if cdata {
		// Literal carriage returns would be normalized during XML decoding.
		if strings.Contains(value, "]]>") || strings.ContainsRune(value, '\r') {
			return xmlReplacement{}, ErrXMLPatchValue
		}
	} else {
		var buf bytes.Buffer

		if err := xml.EscapeText(&buf, []byte(value)); err != nil {
			return xmlReplacement{}, fmt.Errorf("escape XML: %w", err)
		}

		value = buf.String()
	}

	return xmlReplacement{span: span, value: value, path: edit.Path}, nil
}

// applyXMLReplacements copies untouched ranges once in source order.
func applyXMLReplacements(data []byte, changes []xmlReplacement) ([]byte, error) {
	slices.SortFunc(changes, func(a, b xmlReplacement) int {
		return cmp.Compare(a.span.start, b.span.start)
	})

	size := len(data)
	pos := 0

	for i, change := range changes {
		if change.span.start < pos || (i > 0 && change.span.start == changes[i-1].span.start) {
			return nil, fmt.Errorf("%w: %q and %q", ErrXMLPatchConflict, changes[i-1].path, change.path)
		}

		size += len(change.value) - (change.span.end - change.span.start)
		pos = change.span.end
	}

	out := make([]byte, 0, size)
	pos = 0

	for _, change := range changes {
		out = append(out, data[pos:change.span.start]...)
		out = append(out, change.value...)
		pos = change.span.end
	}

	return append(out, data[pos:]...), nil
}

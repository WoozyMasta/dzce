// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"bytes"
	"cmp"
	"encoding/xml"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// XMLEdit replaces one existing XML scalar addressed through the CE model.
type XMLEdit struct {
	// Path is a JSON Pointer using JSON field names and zero-based array indices.
	Path string `json:"path"`

	// Value is the unescaped XML value, including the lexical form of numbers and flags.
	Value string `json:"value"`
}

// xmlProperty connects a model property to its representation in the XML index.
type xmlProperty struct {
	typ  reflect.Type // typ identifies arrays and the scalar value type.
	name string       // name is the local XML name.
	attr bool         // attr selects an attribute instead of a child element.
}

// xmlListKey distinguishes repeated fields of different parents or element names.
type xmlListKey struct {
	name   string // name identifies the repeated child field.
	parent int    // parent is the index of the containing element.
}

// xmlLists caches sibling indices for batches that edit many entries in a large catalog.
type xmlLists map[xmlListKey][]int

// xmlReplacement covers only the source bytes to splice, excluding XML delimiters.
type xmlReplacement struct {
	value string     // value is encoded for the selected XML context.
	path  string     // path identifies a conflicting edit.
	span  sourceSpan // span refers to the original input, regardless of earlier edits.
}

// PatchXML applies all edits to the same original document and returns an independent copy.
// On failure it returns nil and leaves data unchanged.
// Only existing attributes and contiguous element text are editable.
// Surrounding text whitespace is preserved.
//
// Paths use the JSON representation of kind, without the XML root name.
// Missing targets return [ErrXMLPatchPath].
// Ambiguous targets and repeated edits return [ErrXMLPatchConflict].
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

	lists := make(xmlLists)
	changes := make([]xmlReplacement, 0, len(edits))

	for _, edit := range edits {
		change, err := lists.resolve(src.xmlRoot(), edit)
		if err != nil {
			return nil, fmt.Errorf("patch %q: %w", edit.Path, err)
		}

		changes = append(changes, change)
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

// resolve follows model fields, consuming an index only for slices.
func (lists xmlLists) resolve(row xmlRef, edit XMLEdit) (xmlReplacement, error) {
	path, ok := strings.CutPrefix(edit.Path, "/")
	if !ok {
		return xmlReplacement{}, ErrXMLPatchPath
	}

	tokens := strings.Split(path, "/")
	for len(tokens) != 0 {
		model := row.node().model
		if model == nil {
			return xmlReplacement{}, ErrXMLPatchPath
		}

		field, found := model.properties[tokens[0]]
		if !found {
			return xmlReplacement{}, ErrXMLPatchPath
		}

		tokens = tokens[1:]
		if len(tokens) == 0 && edit.Value == "" && field.requiresValue() {
			return xmlReplacement{}, ErrXMLPatchValue
		}

		if field.attr {
			if len(tokens) != 0 {
				return xmlReplacement{}, ErrXMLPatchPath
			}

			return row.patchAttribute(field.name, edit)
		}

		var err error

		if field.typ.Kind() == reflect.Slice {
			if len(tokens) == 0 {
				return xmlReplacement{}, ErrXMLPatchPath
			}

			row, err = lists.item(row, field.name, tokens[0])
			tokens = tokens[1:]
		} else {
			row, err = row.onlyChild(field.name)
		}

		if err != nil {
			return xmlReplacement{}, err
		}
	}

	return row.patchText(edit)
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

// item accepts only canonical array indices and never interprets "-" as append.
func (lists xmlLists) item(parent xmlRef, name, token string) (xmlRef, error) {
	index, err := strconv.Atoi(token)
	if err != nil || index < 0 || strconv.Itoa(index) != token {
		return xmlRef{}, ErrXMLPatchPath
	}

	key := xmlListKey{parent: parent.index, name: name}
	items, found := lists[key]

	if !found {
		for child := range parent.children(name) {
			items = append(items, child.index)
		}

		lists[key] = items
	}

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
	span, repeated := r.attributeSpan(name)
	if repeated {
		return xmlReplacement{}, ErrXMLPatchConflict
	}

	if span.start == 0 {
		return xmlReplacement{}, ErrXMLPatchPath
	}

	return edit.replacement(span, false)
}

// patchText preserves layout and CDATA wrappers.
// Diagnostic fallback ranges may cover entire tags and must never be used for writes.
func (r xmlRef) patchText(edit XMLEdit) (xmlReplacement, error) {
	node := r.node()
	if node.model != nil || node.text.end == 0 {
		return xmlReplacement{}, ErrXMLPatchPath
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

// replacement rejects characters that encoding/xml would silently replace with U+FFFD.
func (edit XMLEdit) replacement(span sourceSpan, cdata bool) (xmlReplacement, error) {
	if !utf8.ValidString(edit.Value) {
		return xmlReplacement{}, ErrXMLPatchValue
	}

	for _, ch := range edit.Value {
		if (ch < 0x20 && ch != '\t' && ch != '\r' && ch != '\n') || ch == 0xfffe || ch == 0xffff {
			return xmlReplacement{}, ErrXMLPatchValue
		}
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

	out := make([]byte, 0, len(data))
	pos := 0

	for i, change := range changes {
		if change.span.start < pos || (i > 0 && change.span.start == changes[i-1].span.start) {
			return nil, fmt.Errorf("%w: %q and %q", ErrXMLPatchConflict, changes[i-1].path, change.path)
		}

		out = append(out, data[pos:change.span.start]...)
		out = append(out, change.value...)
		pos = change.span.end
	}

	return append(out, data[pos:]...), nil
}

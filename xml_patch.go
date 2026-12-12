// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"reflect"
	"strings"
	"unicode/utf8"
)

// xmlEdit retains the unescaped lexical form of a scalar, including numeric strings.
type xmlEdit struct {
	text string // text is escaped according to its destination.
	Edit        // Edit identifies the original operation.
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

// planXMLEdits groups insertions so a self-closing parent expands only once.
func planXMLEdits(root xmlRef, edits []Edit) ([]replacement, error) {
	lists := make(xmlLists)

	additions := make(xmlInsertions)
	changes := make([]replacement, 0, len(edits))

	for _, op := range edits {
		edit := xmlEdit{Edit: op}

		target, err := lists.resolve(root, edit.Path)
		if err != nil {
			return nil, fmt.Errorf("patch %q: %w", edit.Path, err)
		}

		parent, field := target.parent, target.field
		if target.index != "" || !field.attr && parent.node().model.children[field.name] != nil {
			change, err := lists.editRecord(target, op, additions)
			if err != nil {
				return nil, fmt.Errorf("patch %q: %w", edit.Path, err)
			}

			if change != nil {
				changes = append(changes, *change)
			}

			continue
		}

		if op.Op != Remove {
			raw := bytes.TrimSpace(op.Value)
			switch raw[0] {
			case '"':
				if err := json.Unmarshal(raw, &edit.text); err != nil {
					return nil, fmt.Errorf("%w: %w", ErrPatchValue, err)
				}

			case 'n', '{', '[':
				return nil, fmt.Errorf("patch %q: %w", edit.Path, ErrPatchValue)

			default:
				edit.text = string(raw)
			}
		}

		if edit.Op == Add {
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

// resolve follows model fields to the existing parent of a scalar or record.
func (lists xmlLists) resolve(row xmlRef, pointer string) (xmlPatchTarget, error) {
	path, ok := strings.CutPrefix(pointer, "/")
	if !ok {
		return xmlPatchTarget{}, ErrPatchPath
	}

	tokens := strings.Split(path, "/")

	for {
		model := row.node().model
		if model == nil {
			return xmlPatchTarget{}, ErrPatchPath
		}

		field, found := model.properties[tokens[0]]
		if !found {
			return xmlPatchTarget{}, ErrPatchPath
		}

		tokens = tokens[1:]
		if len(tokens) == 0 {
			if field.typ.Kind() == reflect.Slice {
				return xmlPatchTarget{}, ErrPatchPath
			}

			return xmlPatchTarget{parent: row, field: field}, nil
		}

		if field.attr {
			return xmlPatchTarget{}, ErrPatchPath
		}

		var err error

		if field.typ.Kind() == reflect.Slice {
			if len(tokens) == 1 && tokens[0] != "" {
				return xmlPatchTarget{parent: row, field: field, index: tokens[0]}, nil
			}

			if len(tokens) < 2 {
				return xmlPatchTarget{}, ErrPatchPath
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
func (r xmlRef) editField(field xmlProperty, edit xmlEdit) (replacement, error) {
	if edit.Op != Remove && edit.text == "" && field.requiresValue() {
		return replacement{}, ErrPatchValue
	}

	if field.attr {
		return r.patchAttribute(field.name, edit)
	}

	child, err := r.onlyChild(field.name)
	if err != nil {
		return replacement{}, err
	}

	if edit.Op == Remove {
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

// item resolves an existing entry when navigating into a nested object.
func (lists xmlLists) item(parent xmlRef, name, token string) (xmlRef, error) {
	index, err := arrayIndex(token)
	if err != nil {
		return xmlRef{}, err
	}

	items := lists.list(parent, name)
	if index >= len(items) {
		return xmlRef{}, ErrPatchPath
	}

	return xmlRef{source: parent.source, index: items[index]}, nil
}

// onlyChild refuses repeated singular fields even when the decoder merges them.
func (r xmlRef) onlyChild(name string) (xmlRef, error) {
	var match xmlRef

	for child := range r.children(name) {
		if match.source != nil {
			return xmlRef{}, ErrPatchConflict
		}

		match = child
	}

	if match.source == nil {
		return xmlRef{}, ErrPatchPath
	}

	return match, nil
}

// patchAttribute requires a unique local name across namespace prefixes.
func (r xmlRef) patchAttribute(name string, edit xmlEdit) (replacement, error) {
	attr, repeated := r.attributeSpan(name)
	if repeated {
		return replacement{}, ErrPatchConflict
	}

	if attr.name.start == 0 {
		return replacement{}, ErrPatchPath
	}

	if edit.Op == Remove {
		return replacement{
			path: edit.Path,
			span: sourceSpan{start: skipXMLSpaceBack(r.source.data, attr.name.start), end: attr.value.end + 1},
		}, nil
	}

	return edit.replacement(attr.value, false)
}

// patchText preserves layout and CDATA wrappers.
// Diagnostic fallback ranges may cover entire tags and must never be used for writes.
func (r xmlRef) patchText(edit xmlEdit) (replacement, error) {
	node := r.node()
	if node.model != nil {
		return replacement{}, ErrPatchPath
	}

	if node.text.end == 0 {
		return r.patchEmptyText(edit)
	}

	span, ok := r.scalar()
	if !ok {
		return replacement{}, ErrPatchConflict
	}

	cdata := span.start != node.text.start
	raw := r.source.data[span.start:span.end]
	content := bytes.Trim(raw, " \t\r\n")
	span.start += bytes.Index(raw, content)
	span.end = span.start + len(content)

	return edit.replacement(span, cdata)
}

// patchEmptyText fills a blank leaf. Only a single CDATA wrapper may contain markup.
func (r xmlRef) patchEmptyText(edit xmlEdit) (replacement, error) {
	node := r.node()
	data := r.source.data

	if node.open.end == node.end {
		change, err := edit.replacement(sourceSpan{}, false)
		if err != nil {
			return replacement{}, err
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
		return replacement{}, ErrPatchConflict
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
func (edit xmlEdit) replacement(span sourceSpan, cdata bool) (replacement, error) {
	if !validXMLValue(edit.text) {
		return replacement{}, ErrPatchValue
	}

	value := edit.text
	if cdata {
		// Literal carriage returns would be normalized during XML decoding.
		if strings.Contains(value, "]]>") || strings.ContainsRune(value, '\r') {
			return replacement{}, ErrPatchValue
		}
	} else {
		var buf bytes.Buffer

		if err := xml.EscapeText(&buf, []byte(value)); err != nil {
			return replacement{}, fmt.Errorf("escape XML: %w", err)
		}

		value = buf.String()
	}

	return replacement{span: span, value: value, path: edit.Path}, nil
}

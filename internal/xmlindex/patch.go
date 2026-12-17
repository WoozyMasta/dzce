// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package xmlindex

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"reflect"
	"strings"
	"unicode/utf8"

	"github.com/woozymasta/dzce/internal/source"
	"github.com/woozymasta/dzce/model"
)

// xmlEdit retains the unescaped lexical form of a scalar, including numeric strings.
type xmlEdit struct {
	text        string // text is escaped according to its destination.
	source.Edit        // source.Edit identifies the original operation.
}

// property connects a model property to its representation in the XML index.
type property struct {
	typ  reflect.Type // typ identifies arrays and the scalar value type.
	name string       // name is the local XML name.
	attr bool         // attr selects an attribute instead of a child element.
}

// xmlPatchTarget identifies a field on an original parent, optionally with a terminal array index.
type xmlPatchTarget struct {
	parent Element  // parent contains the field before any edit.
	index  string   // index is empty for scalar fields and singular objects.
	field  property // field supplies the XML name and Go type.
}

// xmlListKey distinguishes repeated fields of different parents or element names.
type xmlListKey struct {
	name   string // name identifies the repeated child field.
	parent int    // parent is the index of the containing element.
}

// xmlLists caches sibling indices for batches that edit many entries in a large catalog.
type xmlLists map[xmlListKey][]int

// Plan groups insertions so a self-closing parent expands only once.
func Plan(root Element, edits []source.Edit) ([]source.Change, error) {
	lists := make(xmlLists)

	additions := make(xmlInsertions)
	changes := make([]source.Change, 0, len(edits))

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

		if op.Op != source.Remove {
			raw := bytes.TrimSpace(op.Value)
			switch raw[0] {
			case '"':
				if err := json.Unmarshal(raw, &edit.text); err != nil {
					return nil, fmt.Errorf("%w: %w", source.ErrPatchValue, err)
				}

			case 'n', '{', '[':
				return nil, fmt.Errorf("patch %q: %w", edit.Path, source.ErrPatchValue)

			default:
				edit.text = string(raw)
			}
		}

		if edit.Op == source.Add {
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
func (lists xmlLists) resolve(row Element, pointer string) (xmlPatchTarget, error) {
	path, ok := strings.CutPrefix(pointer, "/")
	if !ok {
		return xmlPatchTarget{}, source.ErrPatchPath
	}

	tokens := strings.Split(path, "/")

	for {
		shape := row.node().model
		if shape == nil {
			return xmlPatchTarget{}, source.ErrPatchPath
		}

		field, found := shape.properties[tokens[0]]
		if !found {
			return xmlPatchTarget{}, source.ErrPatchPath
		}

		tokens = tokens[1:]
		if len(tokens) == 0 {
			if field.typ.Kind() == reflect.Slice {
				return xmlPatchTarget{}, source.ErrPatchPath
			}

			return xmlPatchTarget{parent: row, field: field}, nil
		}

		if field.attr {
			return xmlPatchTarget{}, source.ErrPatchPath
		}

		var err error

		if field.typ.Kind() == reflect.Slice {
			if len(tokens) == 1 && tokens[0] != "" {
				return xmlPatchTarget{parent: row, field: field, index: tokens[0]}, nil
			}

			if len(tokens) < 2 {
				return xmlPatchTarget{}, source.ErrPatchPath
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
func (r Element) editField(field property, edit xmlEdit) (source.Change, error) {
	if edit.Op != source.Remove && edit.text == "" && field.requiresValue() {
		return source.Change{}, source.ErrPatchValue
	}

	if field.attr {
		return r.patchAttribute(field.name, edit)
	}

	child, err := r.onlyChild(field.name)
	if err != nil {
		return source.Change{}, err
	}

	if edit.Op == source.Remove {
		return child.removeElement(edit.Path)
	}

	return child.patchText(edit)
}

// requiresValue prevents encoding/xml from silently converting empty numbers to zero.
func (field property) requiresValue() bool {
	typ := field.typ
	if typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}

	return typ.Kind() != reflect.String && typ.Kind() != reflect.Struct &&
		typ.Kind() != reflect.Slice && typ != reflect.TypeFor[model.WeatherToggle]()
}

// list returns the original sibling indices shared by all edits on this parent.
func (lists xmlLists) list(parent Element, name string) []int {
	key := xmlListKey{parent: parent.index, name: name}
	items, found := lists[key]

	if !found {
		for child := range parent.Children(name) {
			items = append(items, child.index)
		}

		lists[key] = items
	}

	return items
}

// item resolves an existing entry when navigating into a nested object.
func (lists xmlLists) item(parent Element, name, token string) (Element, error) {
	index, err := source.ArrayIndex(token)
	if err != nil {
		return Element{}, err
	}

	items := lists.list(parent, name)
	if index >= len(items) {
		return Element{}, source.ErrPatchPath
	}

	return Element{source: parent.source, index: items[index]}, nil
}

// onlyChild refuses repeated singular fields even when the decoder merges them.
func (r Element) onlyChild(name string) (Element, error) {
	var match Element

	for child := range r.Children(name) {
		if match.source != nil {
			return Element{}, source.ErrPatchConflict
		}

		match = child
	}

	if match.source == nil {
		return Element{}, source.ErrPatchPath
	}

	return match, nil
}

// patchAttribute requires a unique local name across namespace prefixes.
func (r Element) patchAttribute(name string, edit xmlEdit) (source.Change, error) {
	attr, repeated := r.attributeSpan(name)
	if repeated {
		return source.Change{}, source.ErrPatchConflict
	}

	if attr.name.Start == 0 {
		return source.Change{}, source.ErrPatchPath
	}

	if edit.Op == source.Remove {
		return source.Change{
			Path: edit.Path,
			Span: source.Span{
				Start: skipXMLSpaceBack(r.source.Data, attr.name.Start),
				End:   attr.value.End + 1,
			},
		}, nil
	}

	return edit.replacement(attr.value, false)
}

// patchText preserves layout and CDATA wrappers.
// Diagnostic fallback ranges may cover entire tags and must never be used for writes.
func (r Element) patchText(edit xmlEdit) (source.Change, error) {
	node := r.node()
	if node.model != nil {
		return source.Change{}, source.ErrPatchPath
	}

	if node.text.End == 0 {
		return r.patchEmptyText(edit)
	}

	span, ok := r.scalar()
	if !ok {
		return source.Change{}, source.ErrPatchConflict
	}

	cdata := span.Start != node.text.Start
	raw := r.source.Data[span.Start:span.End]
	content := bytes.Trim(raw, " \t\r\n")
	span.Start += bytes.Index(raw, content)
	span.End = span.Start + len(content)

	return edit.replacement(span, cdata)
}

// patchEmptyText fills a blank leaf. Only a single CDATA wrapper may contain markup.
func (r Element) patchEmptyText(edit xmlEdit) (source.Change, error) {
	node := r.node()
	data := r.source.Data

	if node.open.End == node.End {
		change, err := edit.replacement(source.Span{}, false)
		if err != nil {
			return source.Change{}, err
		}

		name := r.name()
		change.Span = source.Span{Start: skipXMLSpaceBack(data, node.End-2), End: node.End}
		change.Value = ">" + change.Value + "</" + string(data[name.Start:name.End]) + ">"

		return change, nil
	}

	body := data[node.open.End:node.End]
	body = body[:bytes.LastIndexByte(body, '<')]
	span := source.Span{Start: node.open.End, End: node.open.End + len(body)}

	if len(bytes.TrimSpace(body)) == 0 {
		return edit.replacement(span, false)
	}

	trimmed := bytes.Trim(body, " \t\r\n")
	if !bytes.HasPrefix(trimmed, []byte("<![CDATA[")) ||
		bytes.Index(trimmed, []byte("]]>")) != len(trimmed)-3 {
		return source.Change{}, source.ErrPatchConflict
	}

	span.Start += bytes.Index(body, trimmed)
	span.End = span.Start + len(trimmed)

	return edit.replacement(r.source.xmlTextSpan(span), true)
}

// validXMLValue rejects characters that encoding/xml would silently replace with U+FFFD.
func validXMLValue(value string) bool {
	if !utf8.ValidString(value) {
		return false
	}

	for _, ch := range value {
		if (ch < 0x20 && ch != '\t' && ch != '\r' && ch != '\n') ||
			ch == 0xfffe || ch == 0xffff {
			return false
		}
	}

	return true
}

// replacement escapes one scalar for its XML context.
func (edit xmlEdit) replacement(span source.Span, cdata bool) (source.Change, error) {
	if !validXMLValue(edit.text) {
		return source.Change{}, source.ErrPatchValue
	}

	value := edit.text
	if cdata {
		// Literal carriage returns would be normalized during XML decoding.
		if strings.Contains(value, "]]>") || strings.ContainsRune(value, '\r') {
			return source.Change{}, source.ErrPatchValue
		}
	} else {
		var buf bytes.Buffer

		if err := xml.EscapeText(&buf, []byte(value)); err != nil {
			return source.Change{}, fmt.Errorf("escape XML: %w", err)
		}

		value = buf.String()
	}

	return source.Change{Span: span, Value: value, Path: edit.Path}, nil
}

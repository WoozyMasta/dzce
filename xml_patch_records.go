// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"unicode/utf8"
)

// editRecord resolves indices against the original list.
// Appends join other additions on the parent, including when its opening tag is self-closing.
func (lists xmlLists) editRecord(
	target xmlPatchTarget,
	edit XMLEdit,
	additions xmlInsertions,
) (*xmlReplacement, error) {
	parent, field := target.parent, target.field
	items := lists.list(parent, field.name)
	index := len(items)

	if target.index != "-" {
		n, err := xmlArrayIndex(target.index)
		if err != nil || n > len(items) {
			return nil, ErrXMLPatchPath
		}

		index = n
	}

	if edit.Op == XMLRemove {
		if index == len(items) {
			return nil, ErrXMLPatchPath
		}

		if edit.Value != "" || edit.Record != nil {
			return nil, ErrXMLPatchValue
		}

		row := xmlRef{source: parent.source, index: items[index]}
		if !row.removableRecord() {
			return nil, ErrXMLPatchConflict
		}

		change := row.removal(edit.Path)

		return &change, nil
	}

	if edit.Op != XMLAdd || edit.Record == nil {
		return nil, ErrXMLPatchPath
	}

	if edit.Value != "" {
		return nil, ErrXMLPatchValue
	}

	if parent.node().text.end != 0 {
		return nil, ErrXMLPatchConflict
	}

	_, separator := parent.childInsertion()
	if index < len(items) {
		start := parent.source.nodes[items[index]].open.start
		data := parent.source.data
		separator = lastXMLIndent(data[skipXMLSpaceBack(data, start):start])
	}

	record, err := target.encodeRecord(edit.Record, separator)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrXMLPatchValue, err)
	}

	if index == len(items) {
		group := additions.group(parent)
		group.children = append(group.children, record)

		return nil, nil
	}

	pos := parent.source.nodes[items[index]].open.start

	return &xmlReplacement{
		path:  edit.Path,
		span:  sourceSpan{start: pos, end: pos},
		value: record + separator,
	}, nil
}

// encodeRecord marshals only the new entry.
// The enclosing field supplies the element name because the same Go type may appear under several tags.
func (target xmlPatchTarget) encodeRecord(raw json.RawMessage, separator string) (string, error) {
	field := target.field
	item := reflect.New(field.typ.Elem()).Interface()

	if !utf8.Valid(raw) {
		return "", errors.New("invalid UTF-8 in record")
	}

	if err := json.Unmarshal(raw, item); err != nil {
		return "", fmt.Errorf("decode %s: %w", field.name, err)
	}

	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()

	model := target.parent.node().model.children[field.name]
	if err := checkRecordJSON(decoder, model); err != nil {
		return "", err
	}

	var out bytes.Buffer

	encoder := xml.NewEncoder(&out)

	if strings.ContainsAny(separator, "\r\n") {
		indent := strings.TrimLeft(separator, "\r\n")
		start := target.parent.node().open.start
		data := target.parent.source.data
		base := lastXMLIndent(data[skipXMLSpaceBack(data, start):start])
		unit := strings.TrimPrefix(indent, strings.TrimLeft(base, "\r\n"))

		encoder.Indent("", unit)
	}

	tag := xml.StartElement{Name: xml.Name{Local: field.name}}
	if err := encoder.EncodeElement(item, tag); err != nil {
		return "", fmt.Errorf("encode %s: %w", field.name, err)
	}

	if strings.ContainsAny(separator, "\r\n") {
		return strings.ReplaceAll(out.String(), "\n", separator), nil
	}

	return out.String(), nil
}

// checkRecordJSON checks what typed decoding alone can silently discard.
// json.Unmarshal has already checked syntax, scalar types and the complete input.
func checkRecordJSON(decoder *json.Decoder, model *xmlElement) error {
	token, err := decoder.Token()
	if err != nil {
		return fmt.Errorf("read record: %w", err)
	}

	switch token {
	case nil:
		return errors.New("null has no XML representation")

	case json.Delim('['):
		for decoder.More() {
			if err := checkRecordJSON(decoder, model); err != nil {
				return err
			}
		}

	case json.Delim('{'):
		if model == nil {
			return errors.New("unexpected object")
		}

		seen := make(map[string]bool)

		for decoder.More() {
			key, err := decoder.Token()
			if err != nil {
				return fmt.Errorf("read key: %w", err)
			}

			name, _ := key.(string)
			field, ok := model.properties[xmlPointerToken(name)]

			if !ok || seen[name] {
				return fmt.Errorf("unknown or repeated property %q", name)
			}

			seen[name] = true

			if err := checkRecordJSON(decoder, model.children[field.name]); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
		}

	default:
		if value, ok := token.(string); ok && !validXMLValue(value) {
			return errors.New("invalid XML character")
		}

		return nil
	}

	if _, err := decoder.Token(); err != nil {
		return fmt.Errorf("close record: %w", err)
	}

	return nil
}

// removableRecord checks the gaps between modeled children for comments, directives and text.
// Unknown fields must survive unrelated edits.
func (r xmlRef) removableRecord() bool {
	node := r.node()
	data := r.source.data
	name := r.name()

	if bytes.ContainsRune(data[name.start:name.end], ':') {
		return false
	}

	if node.model == nil {
		_, err := r.removeElement("")

		return err == nil
	}

	for attr := range r.attributes() {
		if _, ok := node.model.attributes[string(data[attr.name.start:attr.name.end])]; !ok {
			return false
		}
	}

	if node.open.end == node.end {
		return true
	}

	pos := node.open.end
	for i := r.index + 1; i < node.next; i = r.source.nodes[i].next {
		child := xmlRef{source: r.source, index: i}
		tag := child.name()

		if _, ok := node.model.children[string(data[tag.start:tag.end])]; !ok {
			return false
		}

		if len(bytes.Trim(data[pos:child.node().open.start], " \t\r\n")) != 0 || !child.removableRecord() {
			return false
		}

		pos = child.node().end
	}

	end := pos + bytes.LastIndexByte(data[pos:node.end], '<')

	return len(bytes.Trim(data[pos:end], " \t\r\n")) == 0
}

// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"reflect"
	"strings"
)

// Symbol is one declaration or reference in source order.
//
// Names are decoded but the half-open span refers
// to the original spelling, excluding quotes.
type Symbol struct {
	// Name is the CE identifier. Project queries resolve file references.
	Name string `json:"name"`

	// Pointer addresses the field within this source revision.
	Pointer string `json:"pointer"`

	// Binding identifies the symbol namespace and direction.
	Binding Binding `json:"binding"`

	// Span locates the identifier in the original document.
	Span Span `json:"span"`
}

// Spans returns every occurrence of a pointer, including duplicate fields.
// Missing paths and invalid pointers have no occurrences.
func (d *Document) Spans(pointer string) []Span {
	if pointer != "" && !strings.HasPrefix(pointer, "/") {
		return nil
	}

	if root := d.source.json; root != nil {
		return root.spans(pointer, nil)
	}

	return d.source.xmlRoot().spans(pointer, nil)
}

// Symbols returns supported CE declarations and references without resolving other documents.
// A duplicate declaration keeps its own source location.
func (d *Document) Symbols() []Symbol {
	s := &d.source

	var out []Symbol

	k := d.Kind()

	if s.json != nil {
		if k == KindGameplay {
			s.walkJSON("", nil, func(_, ptr []byte, span sourceSpan) {
				if s.data[span.start] != '"' {
					return
				}

				field, ok := k.Field(string(ptr))
				if !ok || field.Binding.Domain == "" {
					return
				}

				var name string

				if json.Unmarshal(s.data[span.start:span.end], &name) == nil && name != "" {
					out = append(
						out,
						Symbol{
							Name:    name,
							Pointer: string(ptr),
							Binding: field.Binding,
							Span:    Span{Start: span.start + 1, End: span.end - 1},
						},
					)
				}
			})
		}

		return out
	}

	if bindings[k] == nil {
		return nil
	}

	for i := range s.nodes {
		r := xmlRef{source: s, index: i}
		node := r.node()

		if node.model == nil {
			if k == KindEvents && string(r.local(r.name())) == "secondary" {
				ptr := r.pointer("")
				field, ok := k.Field(ptr)

				if !ok || field.Binding.Domain == "" {
					continue
				}

				span, ok := r.scalar()
				if !ok {
					continue
				}

				var value string

				if xml.Unmarshal(s.data[node.open.start:node.end], &value) == nil &&
					strings.TrimSpace(value) != "" {
					out = append(
						out,
						Symbol{
							Name:    value,
							Pointer: ptr,
							Binding: field.Binding,
							Span:    span.public(),
						},
					)
				}
			}

			continue
		}

		if len(node.model.attributes) == 0 {
			continue
		}

		var pattern strings.Builder

		pattern.WriteByte('$')

		if !r.appendPointer(&pattern, true) {
			continue
		}

		for attr := range r.attributes() {
			key := "@" + r.attributeName(attr)
			token := node.model.tokens[key]

			if token == "" {
				continue
			}

			binding := k.binding(pattern.String() + "." + token)
			if binding.Domain == "" {
				continue
			}

			name := r.attributeValue(attr)
			if strings.TrimSpace(name) == "" {
				continue
			}

			out = append(out, Symbol{
				Name:    name,
				Pointer: r.pointer(key),
				Binding: binding,
				Span:    attr.value.public(),
			})
		}
	}

	return out
}

// attributeValue decodes entity references using the same XML decoder as the model.
func (r xmlRef) attributeValue(attr xmlAttrSpan) string {
	data := r.source.data
	raw := data[attr.value.start:attr.value.end]

	if !bytes.ContainsAny(raw, "&\r") {
		return string(raw)
	}

	open := r.node().open
	decoder := xml.NewDecoder(bytes.NewReader(data[open.start:open.end]))

	token, err := decoder.Token()
	if err != nil {
		return ""
	}

	tag := token.(xml.StartElement)
	for i, a := range tag.Attr {
		if r.attributeAt(i) == attr {
			return a.Value
		}
	}

	return ""
}

// public converts a private source range to detached byte offsets.
func (s sourceSpan) public() Span {
	return Span{Start: s.start, End: s.end}
}

// splitPointer takes one escaped token and leaves the next leading slash.
func splitPointer(pointer string) (string, string) {
	token, _, _ := strings.Cut(pointer[1:], "/")

	return token, pointer[len(token)+1:]
}

// spans visits just the requested JSON branch, preserving duplicate keys.
func (n *jsonNode) spans(pointer string, out []Span) []Span {
	if pointer == "" {
		return append(out, n.span.public())
	}

	key, tail := splitPointer(pointer)
	if n.kind == '[' {
		if i, err := arrayIndex(key); err == nil && i < len(n.children) {
			return n.children[i].spans(tail, out)
		}

		return out
	}

	for _, child := range n.children {
		if pointerToken(child.name) == key {
			out = child.spans(tail, out)
		}
	}

	return out
}

// spans follows authored XML occurrences without materializing absent fields.
func (r xmlRef) spans(pointer string, out []Span) []Span {
	node := r.node()
	if pointer == "" {
		return append(out, Span{Start: node.open.start, End: node.end})
	}

	if node.model == nil {
		return out
	}

	key, tail := splitPointer(pointer)
	prop, ok := node.model.properties[key]

	if !ok {
		return out
	}

	if prop.attr {
		if tail == "" {
			for attr := range r.attributes() {
				if r.attributeName(attr) == prop.name {
					out = append(out, attr.value.public())
				}
			}
		}

		return out
	}

	index := -1

	if prop.typ.Kind() == reflect.Slice {
		if tail == "" {
			return out
		}

		key, tail = splitPointer(tail)

		var err error

		index, err = arrayIndex(key)
		if err != nil {
			return out
		}
	}

	for child := range r.children(prop.name) {
		if index >= 0 && child.node().ordinal != index {
			continue
		}

		out = child.spans(tail, out)

		if index >= 0 {
			break
		}
	}

	return out
}

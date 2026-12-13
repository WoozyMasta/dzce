// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// Cursor identifies a source token or a completion position.
// Use [Kind.Field] with Pointer for hover text, constraints and binding.
type Cursor struct {
	// Pointer targets the field, or the enclosing object for a new name.
	Pointer string `json:"pointer"`

	// Part is "element", "attribute", "key" or "value".
	Part string `json:"part"`

	// Candidates contains unescaped names or literal values.
	// The caller supplies project-specific values, such as named usage flags.
	Candidates []string `json:"candidates,omitempty"`

	// Span covers the token without quotes, or is empty at an insertion point.
	Span Span `json:"span"`
}

// Cursor locates a byte in this revision. Offsets and spans use UTF-8 bytes.
// Use [Kind.XMLCursor] or [Kind.JSONCursor] for unfinished buffers.
func (d *Document) Cursor(offset int) (Cursor, bool) {
	s := &d.source
	if offset < 0 || offset >= len(s.data) {
		return Cursor{}, false
	}

	if s.json != nil {
		return d.jsonCursor(offset)
	}

	row, ok := s.xmlAt(offset)
	if !ok {
		return Cursor{}, false
	}

	name := row.name()
	ptr := row.pointer("")

	if row.index != 0 && ptr == "" {
		return Cursor{}, false
	}

	if offset >= name.start && offset < name.end {
		return Cursor{Pointer: ptr, Part: "element", Span: name.public()}, true
	}

	if offset < row.node().open.end {
		seen := make(map[string]int)

		for attr := range row.attributes() {
			key := row.attributeName(attr)
			seen[key]++

			if offset < attr.name.start || offset > attr.value.end {
				continue
			}

			target := row.pointer("@" + key)
			if target == "" {
				return Cursor{}, false
			}

			if offset <= attr.name.end {
				return Cursor{Pointer: target, Part: "attribute", Span: attr.name.public()}, true
			}

			return d.Kind().valueCursor(target, attr.value), true
		}

		return namesCursor(ptr, row.node().model, true, seen, "", offset)
	}

	if span, ok := row.scalar(); ok && offset >= span.start && offset < span.end {
		return d.Kind().valueCursor(ptr, span), true
	}

	// The decoder matched the closing name, including any namespace prefix.
	end := skipXMLSpaceBack(s.data, row.node().end-1)
	start := end - (name.end - name.start)

	if offset >= start && offset < end {
		return Cursor{Pointer: ptr, Part: "element", Span: Span{Start: start, End: end}}, true
	}

	if !strings.ContainsRune(" \t\r\n", rune(s.data[offset])) || s.inMarkup(offset) {
		return Cursor{}, false
	}

	return namesCursor(ptr, row.node().model, false, row.presentChildren(), "", offset)
}

// jsonCursor descends only into the child whose original token contains offset.
func (d *Document) jsonCursor(offset int) (Cursor, bool) {
	n := d.source.json
	model := d.format.schema().strict()
	ptr := ""

	for offset >= n.span.start && offset < n.span.end {
		index := sort.Search(len(n.children), func(i int) bool {
			return n.children[i].span.end > offset
		})

		if index == len(n.children) || offset < n.children[index].start() {
			span := n.span
			if n.kind == '{' {
				present := make(map[string]bool)
				for _, field := range n.children {
					present[field.name] = true
				}

				return jsonKeys(ptr, model, present, "", Span{Start: offset, End: offset}), true
			}

			if n.kind == '"' {
				span.start++
				span.end--
			}

			return d.Kind().valueCursor(ptr, span), true
		}

		child := n.children[index]
		if n.kind == '{' {
			name := child.name
			if model != nil {
				field := model.property(name)
				model = nil

				if field != nil {
					name, model = field.name, field.child
				}
			}

			ptr += "/" + pointerToken(name)
			if offset < child.key.end {
				return Cursor{
					Pointer: ptr,
					Part:    "key",
					Span:    Span{Start: child.key.start + 1, End: child.key.end - 1},
				}, true
			}
		} else {
			ptr += "/" + strconv.Itoa(index)

			if model != nil {
				model = model.item
			}
		}

		n = child
	}

	return Cursor{}, false
}

// valueCursor offers only declared values. Examples and defaults are not choices.
func (k Kind) valueCursor(pointer string, span sourceSpan) Cursor {
	c := Cursor{Pointer: pointer, Part: "value", Span: span.public()}
	if field, ok := k.Field(pointer); ok {
		for _, v := range field.Enum {
			c.Candidates = append(c.Candidates, fmt.Sprint(v))
		}

		if len(field.Enum) == 0 && field.Type == "boolean" {
			c.Candidates = []string{"false", "true"}
		}
	}

	return c
}

// namesCursor filters known names without suppressing repeatable records.
func namesCursor(
	ptr string,
	model *xmlElement,
	attr bool,
	seen map[string]int,
	prefix string,
	end int,
) (Cursor, bool) {
	if model == nil {
		return Cursor{}, false
	}

	c := Cursor{
		Pointer: ptr,
		Part:    "element",
		Span:    Span{Start: end - len(prefix), End: end},
	}
	if attr {
		c.Part = "attribute"
	}

	for _, prop := range model.properties {
		_, single := model.single[prop.name]
		if prop.attr != attr ||
			seen[prop.name] > 0 && (attr || single) ||
			!strings.HasPrefix(prop.name, prefix) {
			continue
		}

		c.Candidates = append(c.Candidates, prop.name)
	}

	slices.Sort(c.Candidates)

	return c, true
}

// presentChildren counts only direct children, skipping complete nested records.
func (r xmlRef) presentChildren() map[string]int {
	seen := make(map[string]int)

	for i := r.index + 1; i < len(r.source.nodes); {
		child := xmlRef{source: r.source, index: i}
		if child.node().parent != r.index {
			break
		}

		seen[string(child.local(child.name()))]++
		i = child.node().next

		if i == 0 {
			break
		}
	}

	return seen
}

// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package jsonindex

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/woozymasta/dzce/internal/source"
)

// jsonScope retains only the open containers on the path to the caret.
type jsonScope struct {
	keys    map[string]bool // keys records object properties. A nil map denotes an array.
	key     string          // key is the member awaiting a value.
	count   int             // count excludes the in-progress member or array entry.
	pending bool            // pending distinguishes an empty property name from a missing key.
}

// Prefix locates a completion target in unfinished native JSON.
func (shape *Shape) Prefix(prefix []byte) (source.Cursor, bool) {
	decoder := json.NewDecoder(bytes.NewReader(prefix))
	decoder.UseNumber()

	var stack []jsonScope

	for {
		start := decoder.InputOffset()

		token, err := decoder.Token()
		if err != nil {
			if !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
				return source.Cursor{}, false
			}

			return shape.jsonTail(stack, prefix[start:], len(prefix))
		}

		switch token {
		case json.Delim('{'):
			stack = append(stack, jsonScope{keys: make(map[string]bool)})

			continue

		case json.Delim('['):
			stack = append(stack, jsonScope{})

			continue

		case json.Delim('}'), json.Delim(']'):
			stack = stack[:len(stack)-1]
		}

		if len(stack) == 0 {
			return source.Cursor{}, false
		}

		top := &stack[len(stack)-1]
		if top.keys != nil && !top.pending {
			top.key = token.(string)
			top.keys[top.key] = true
			top.pending = true

			continue
		}

		if _, number := token.(json.Number); number &&
			decoder.InputOffset() == int64(len(prefix)) {
			return shape.jsonTail(stack, prefix[start:], len(prefix))
		}

		top.pending = false
		top.count++
	}
}

// jsonTail resolves just the active branch after the decoder consumes complete tokens.
func (shape *Shape) jsonTail(stack []jsonScope, tail []byte, end int) (source.Cursor, bool) {
	if len(stack) == 0 {
		return source.Cursor{}, false
	}

	top := &stack[len(stack)-1]
	tail = bytes.TrimLeft(tail, " \t\r\n")

	if top.pending || top.count != 0 {
		separator := byte(',')
		if top.pending {
			separator = ':'
		}

		if len(tail) == 0 || tail[0] != separator {
			return source.Cursor{}, false
		}

		tail = bytes.TrimLeft(tail[1:], " \t\r\n")
	}

	span := source.Span{Start: end - len(tail), End: end}
	quoted := len(tail) > 0 && tail[0] == '"'

	if quoted {
		span.Start++
	}

	var ptr strings.Builder

	for i := range stack {
		scope := &stack[i]
		switch {
		case shape == nil:
			return source.Cursor{}, false

		case scope.keys == nil:
			if shape.item == nil {
				return source.Cursor{}, false
			}

			ptr.WriteByte('/')
			ptr.WriteString(strconv.Itoa(scope.count))

			shape = shape.item

		case scope.pending:
			field := shape.property(scope.key)
			if field == nil {
				return source.Cursor{}, false
			}

			ptr.WriteByte('/')
			ptr.WriteString(source.PointerToken(field.name))

			shape = field.child

		default:
			var name string

			if len(tail) != 0 &&
				(!quoted || json.Unmarshal(append(bytes.Clone(tail), '"'), &name) != nil) {
				return source.Cursor{}, false
			}

			return jsonKeys(ptr.String(), shape, scope.keys, name, span), true
		}
	}

	return source.Value(ptr.String(), source.Span{Start: span.Start, End: end}), true
}

// jsonKeys filters schema properties already supplied by the object.
func jsonKeys(
	ptr string,
	shape *Shape,
	seen map[string]bool,
	prefix string,
	span source.Span,
) source.Cursor {
	c := source.Cursor{Pointer: ptr, Part: "key", Span: span}
	if shape == nil {
		return c
	}

	for name := range seen {
		if field := shape.property(name); field != nil {
			seen[field.name] = true
		}
	}

	for _, field := range shape.fields {
		if !seen[field.name] && strings.HasPrefix(field.name, prefix) {
			c.Candidates = append(c.Candidates, field.name)
		}
	}

	slices.Sort(c.Candidates)

	return c
}

// Cursor descends only into the child whose original token contains offset.
func (s *Index) Cursor(offset int) (source.Cursor, bool) {
	n := s.json
	shape := s.shape
	ptr := ""

	for offset >= n.span.Start && offset < n.span.End {
		index := sort.Search(len(n.children), func(i int) bool {
			return n.children[i].span.End > offset
		})

		if index == len(n.children) || offset < n.children[index].start() {
			span := n.span
			if n.kind == '{' {
				present := make(map[string]bool)
				for _, field := range n.children {
					present[field.name] = true
				}

				return jsonKeys(ptr, shape, present, "", source.Span{Start: offset, End: offset}), true
			}

			if n.kind == '"' {
				span.Start++
				span.End--
			}

			return source.Value(ptr, span), true
		}

		child := n.children[index]
		if n.kind == '{' {
			name := child.name
			if shape != nil {
				field := shape.property(name)
				shape = nil

				if field != nil {
					name, shape = field.name, field.child
				}
			}

			ptr += "/" + source.PointerToken(name)
			if offset < child.key.End {
				return source.Cursor{
					Pointer: ptr,
					Part:    "key",
					Span:    source.Span{Start: child.key.Start + 1, End: child.key.End - 1},
				}, true
			}
		} else {
			ptr += "/" + strconv.Itoa(index)

			if shape != nil {
				shape = shape.item
			}
		}

		n = child
	}

	return source.Cursor{}, false
}

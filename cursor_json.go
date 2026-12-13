// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"slices"
	"strconv"
	"strings"
)

// jsonScope retains only the open containers on the path to the caret.
type jsonScope struct {
	keys    map[string]bool // keys records object properties. A nil map denotes an array.
	key     string          // key is the member awaiting a value.
	count   int             // count excludes the in-progress member or array entry.
	pending bool            // pending distinguishes an empty property name from a missing key.
}

// JSONCursor inspects an unfinished JSON buffer through the caret (data[:offset]).
// Key candidates are decoded property names. The span excludes an opening quote.
func (k Kind) JSONCursor(prefix []byte) (Cursor, bool) {
	c := formats[k]
	if c == nil || c.Encoding != "json" {
		return Cursor{}, false
	}

	decoder := json.NewDecoder(bytes.NewReader(prefix))
	decoder.UseNumber()

	var stack []jsonScope

	for {
		start := decoder.InputOffset()

		token, err := decoder.Token()
		if err != nil {
			if !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
				return Cursor{}, false
			}

			return c.jsonTail(stack, prefix[start:], len(prefix))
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
			return Cursor{}, false
		}

		top := &stack[len(stack)-1]
		if top.keys != nil && !top.pending {
			top.key = token.(string)
			top.keys[top.key] = true
			top.pending = true

			continue
		}

		if _, number := token.(json.Number); number && decoder.InputOffset() == int64(len(prefix)) {
			return c.jsonTail(stack, prefix[start:], len(prefix))
		}

		top.pending = false
		top.count++
	}
}

// jsonTail resolves just the active branch after the decoder consumes complete tokens.
func (c *codec) jsonTail(stack []jsonScope, tail []byte, end int) (Cursor, bool) {
	if len(stack) == 0 {
		return Cursor{}, false
	}

	top := &stack[len(stack)-1]
	tail = bytes.TrimLeft(tail, " \t\r\n")

	if top.pending || top.count != 0 {
		separator := byte(',')
		if top.pending {
			separator = ':'
		}

		if len(tail) == 0 || tail[0] != separator {
			return Cursor{}, false
		}

		tail = bytes.TrimLeft(tail[1:], " \t\r\n")
	}

	span := Span{Start: end - len(tail), End: end}
	quoted := len(tail) > 0 && tail[0] == '"'

	if quoted {
		span.Start++
	}

	model := c.schema().strict()

	var ptr strings.Builder

	for i := range stack {
		scope := &stack[i]
		switch {
		case model == nil:
			return Cursor{}, false

		case scope.keys == nil:
			if model.item == nil {
				return Cursor{}, false
			}

			ptr.WriteByte('/')
			ptr.WriteString(strconv.Itoa(scope.count))

			model = model.item

		case scope.pending:
			field := model.property(scope.key)
			if field == nil {
				return Cursor{}, false
			}

			ptr.WriteByte('/')
			ptr.WriteString(pointerToken(field.name))

			model = field.child

		default:
			var name string

			if len(tail) != 0 && (!quoted || json.Unmarshal(append(bytes.Clone(tail), '"'), &name) != nil) {
				return Cursor{}, false
			}

			return jsonKeys(ptr.String(), model, scope.keys, name, span), true
		}
	}

	return c.Kind.valueCursor(ptr.String(), sourceSpan{start: span.Start, end: end}), true
}

// jsonKeys filters schema properties already supplied by the object.
func jsonKeys(ptr string, model *jsonProjection, seen map[string]bool, prefix string, span Span) Cursor {
	c := Cursor{Pointer: ptr, Part: "key", Span: span}
	if model == nil {
		return c
	}

	for name := range seen {
		if field := model.property(name); field != nil {
			seen[field.name] = true
		}
	}

	for _, field := range model.fields {
		if !seen[field.name] && strings.HasPrefix(field.name, prefix) {
			c.Candidates = append(c.Candidates, field.name)
		}
	}

	slices.Sort(c.Candidates)

	return c
}

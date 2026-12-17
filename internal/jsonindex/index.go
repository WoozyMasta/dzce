// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

// Package jsonindex indexes, queries and edits native JSON at the original byte offsets.
package jsonindex

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/woozymasta/dzce/internal/source"
)

// node retains duplicate members and exact value boundaries in source order.
type node struct {
	name     string      // name is the decoded object key.
	children []*node     // children are direct object members or array entries.
	key      source.Span // key includes the quotes of an object member.
	span     source.Span // span covers the value without surrounding whitespace.
	kind     byte        // kind is the first non-space byte of the value.
}

// jsonTarget pairs an original slot with its model branch.
type jsonTarget struct {
	parent *node  // parent owns the original slot.
	model  *Shape // model is nil for unconstrained JSON and source-only lookups.
	name   string // name is the decoded final token.
	index  int    // index can equal the container length on insertion.
}

// indexJSON bounds nesting and rejects trailing tokens before indexing.
// UseNumber keeps arbitrary numeric spellings in extension fields intact.
func indexJSON(data []byte) (*node, error) {
	if !json.Valid(data) {
		var raw json.RawMessage

		return nil, json.Unmarshal(data, &raw)
	}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()

	root := new(node)
	if err := root.read(decoder, data); err != nil {
		return nil, fmt.Errorf("read JSON: %w", err)
	}

	return root, nil
}

// read records offsets from encoding/json, including escaped property names.
func (n *node) read(decoder *json.Decoder, data []byte) error {
	rest := bytes.TrimLeft(data[decoder.InputOffset():], " \t\r\n,:")
	n.span.Start = len(data) - len(rest)
	n.kind = rest[0]

	if _, err := decoder.Token(); err != nil {
		return err
	}

	if n.kind == '{' || n.kind == '[' {
		for decoder.More() {
			child := new(node)

			if n.kind == '{' {
				before := int(decoder.InputOffset())

				key, err := decoder.Token()
				if err != nil {
					return err
				}

				child.name = key.(string)
				child.key.End = int(decoder.InputOffset())
				child.key.Start = before + bytes.IndexByte(data[before:child.key.End], '"')
			}

			if err := child.read(decoder, data); err != nil {
				return err
			}

			n.children = append(n.children, child)
		}

		if _, err := decoder.Token(); err != nil {
			return err
		}
	}

	n.span.End = int(decoder.InputOffset())

	return nil
}

// resolve walks the source and optional model in lockstep.
// With a model, reject alternate spellings that would shadow an edit during Go decoding.
func (n *node) resolve(pointer string, add bool, shape *Shape) (jsonTarget, error) {
	path, ok := strings.CutPrefix(pointer, "/")
	if !ok {
		return jsonTarget{}, source.ErrPatchPath
	}

	for {
		token, tail, more := strings.Cut(path, "/")
		name := strings.ReplaceAll(strings.ReplaceAll(token, "~1", "/"), "~0", "~")

		if source.PointerToken(name) != token {
			return jsonTarget{}, source.ErrPatchPath
		}

		index := len(n.children)
		switch n.kind {
		case '[':
			if shape != nil {
				shape = shape.item
				if shape == nil {
					return jsonTarget{}, source.ErrPatchPath
				}
			}

			if name != "-" {
				i, err := source.ArrayIndex(name)
				if err != nil || i > index {
					return jsonTarget{}, source.ErrPatchPath
				}

				index = i
			}

		case '{':
			for i, child := range n.children {
				if child.name == name {
					if index != len(n.children) {
						return jsonTarget{}, source.ErrPatchConflict
					}

					index = i
				} else if shape != nil && strings.EqualFold(name, child.name) {
					return jsonTarget{}, source.ErrPatchConflict
				}
			}

			if !more && add && index < len(n.children) {
				return jsonTarget{}, source.ErrPatchConflict
			}

			if shape != nil {
				field, _, message := shape.checkKey(name, make(map[string]bool))
				if message != "" {
					return jsonTarget{}, source.ErrPatchPath
				}

				shape = field
			}

		default:
			return jsonTarget{}, source.ErrPatchPath
		}

		if index == len(n.children) && (more || !add) {
			return jsonTarget{}, source.ErrPatchPath
		}

		if !more {
			return jsonTarget{parent: n, index: index, name: name, model: shape}, nil
		}

		n = n.children[index]
		path = tail
	}
}

// spans visits just the requested JSON branch, preserving duplicate keys.
func (n *node) spans(pointer string, out []source.Span) []source.Span {
	if pointer == "" {
		return append(out, n.span)
	}

	key, tail := source.SplitPointer(pointer)
	if n.kind == '[' {
		if i, err := source.ArrayIndex(key); err == nil && i < len(n.children) {
			return n.children[i].spans(tail, out)
		}

		return out
	}

	for _, child := range n.children {
		if source.PointerToken(child.name) == key {
			out = child.spans(tail, out)
		}
	}

	return out
}

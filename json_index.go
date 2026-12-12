// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// jsonNode retains duplicate members and exact value boundaries in source order.
type jsonNode struct {
	name     string      // name is the decoded object key.
	children []*jsonNode // children are direct object members or array entries.
	key      sourceSpan  // key includes the quotes of an object member.
	span     sourceSpan  // span covers the value without surrounding whitespace.
	kind     byte        // kind is the first non-space byte of the value.
}

// jsonTarget pairs an original slot with its model branch.
type jsonTarget struct {
	parent *jsonNode       // parent owns the original slot.
	model  *jsonProjection // model is nil for unconstrained JSON and source-only lookups.
	name   string          // name is the decoded final token.
	index  int             // index can equal the container length on insertion.
}

// indexJSON bounds nesting and rejects trailing tokens before indexing.
// UseNumber keeps arbitrary numeric spellings in extension fields intact.
func indexJSON(data []byte) (*jsonNode, error) {
	if !json.Valid(data) {
		var raw json.RawMessage

		return nil, json.Unmarshal(data, &raw)
	}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()

	root := new(jsonNode)
	if err := root.read(decoder, data); err != nil {
		return nil, fmt.Errorf("read JSON: %w", err)
	}

	return root, nil
}

// read records offsets from encoding/json, including escaped property names.
func (n *jsonNode) read(decoder *json.Decoder, data []byte) error {
	rest := bytes.TrimLeft(data[decoder.InputOffset():], " \t\r\n,:")
	n.span.start = len(data) - len(rest)
	n.kind = rest[0]

	if _, err := decoder.Token(); err != nil {
		return err
	}

	if n.kind == '{' || n.kind == '[' {
		for decoder.More() {
			child := new(jsonNode)

			if n.kind == '{' {
				before := int(decoder.InputOffset())

				key, err := decoder.Token()
				if err != nil {
					return err
				}

				child.name = key.(string)
				child.key.end = int(decoder.InputOffset())
				child.key.start = before + bytes.IndexByte(data[before:child.key.end], '"')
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

	n.span.end = int(decoder.InputOffset())

	return nil
}

// resolve walks the source and optional model in lockstep. With a model,
// reject alternate spellings that would shadow an edit during Go decoding.
func (n *jsonNode) resolve(pointer string, add bool, model *jsonProjection) (jsonTarget, error) {
	path, ok := strings.CutPrefix(pointer, "/")
	if !ok {
		return jsonTarget{}, ErrPatchPath
	}

	for {
		token, tail, more := strings.Cut(path, "/")
		name := strings.ReplaceAll(strings.ReplaceAll(token, "~1", "/"), "~0", "~")

		if pointerToken(name) != token {
			return jsonTarget{}, ErrPatchPath
		}

		index := len(n.children)
		switch n.kind {
		case '[':
			if model != nil {
				model = model.item
				if model == nil {
					return jsonTarget{}, ErrPatchPath
				}
			}

			if name != "-" {
				i, err := arrayIndex(name)
				if err != nil || i > index {
					return jsonTarget{}, ErrPatchPath
				}

				index = i
			}

		case '{':
			for i, child := range n.children {
				if child.name == name {
					if index != len(n.children) {
						return jsonTarget{}, ErrPatchConflict
					}

					index = i
				} else if model != nil && strings.EqualFold(name, child.name) {
					return jsonTarget{}, ErrPatchConflict
				}
			}

			if !more && add && index < len(n.children) {
				return jsonTarget{}, ErrPatchConflict
			}

			if model != nil {
				field, _, message := model.checkKey(name, make(map[string]bool))
				if message != "" {
					return jsonTarget{}, ErrPatchPath
				}

				model = field
			}

		default:
			return jsonTarget{}, ErrPatchPath
		}

		if index == len(n.children) && (more || !add) {
			return jsonTarget{}, ErrPatchPath
		}

		if !more {
			return jsonTarget{parent: n, index: index, name: name, model: model}, nil
		}

		n = n.children[index]
		path = tail
	}
}

// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package jsonindex

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/woozymasta/dzce/diagnostic"
	"github.com/woozymasta/dzce/internal/source"
	"github.com/woozymasta/dzce/model"
)

// LocateFields matches structured pointers independently of display text.
// Strict checks share this traversal and return findings with their own key and value spans.
func (s *Index) LocateFields(
	file string, findings []diagnostic.Finding, shape *Shape,
) []diagnostic.Finding {
	longest := 0
	targets := make(map[string][]int, len(findings))

	for i := range findings {
		field := findings[i].Pointer
		if field == "" {
			continue
		}

		key := strings.ToLower(field)
		targets[key] = append(targets[key], i)
		longest = max(longest, len(key))
	}

	return s.Walk(file, shape, func(_, path []byte, span source.Span) {
		if len(path) > longest {
			return
		}

		// encoding/json accepts case variants and later values replace earlier ones.
		for _, i := range targets[strings.ToLower(string(path))] {
			s.Locate(findings[i:i+1], span)
		}
	})
}

// LocateError translates encoding/json's one-based offsets into source ranges.
func (s *Index) LocateError(
	file string, failure []diagnostic.Finding, err error, shape *Shape,
) []diagnostic.Finding {
	var (
		syntax   *json.SyntaxError
		mismatch *json.UnmarshalTypeError
	)

	switch {
	case errors.As(err, &syntax):
		end := int(syntax.Offset)
		s.Locate(failure, source.Span{Start: max(0, end-1), End: end})

	case errors.As(err, &mismatch):
		offset := int(mismatch.Offset) - 1

		return s.Walk(file, shape, func(path, pointer []byte, span source.Span) {
			if span.Start == offset || span.End-1 == offset {
				s.Locate(failure, span)

				failure[0].Pointer = string(pointer)
				failure[0].Message = string(path) + ": " + failure[0].Message
			}
		})

	case errors.Is(err, model.ErrInvalidJSONRoot):
		start := bytes.Index(s.Data, []byte("null"))
		if start >= 0 && bytes.Equal(bytes.TrimSpace(s.Data), []byte("null")) {
			s.Locate(failure, source.Span{Start: start, End: start + 4})
		}
	}

	return nil
}

// Walk visits values after their children.
// Single-shot checks only index JSON
// when they need source locations or strict key diagnostics.
func (s *Index) Walk(
	file string, shape *Shape, visit func([]byte, []byte, source.Span),
) []diagnostic.Finding {
	if s.json == nil {
		// Syntax errors are reported separately by the typed decoder.
		root, err := indexJSON(s.Data)
		if err != nil {
			return nil
		}

		s.json = root
	}

	var findings []diagnostic.Finding

	var walk func(*node, []byte, []byte, *Shape)

	walk = func(n *node, path, pointer []byte, node *Shape) {
		var seen map[string]bool

		if node != nil {
			if n.kind == 'n' {
				findings = append(findings, diagnostic.New(
					diagnostic.ValidateJSONNull, file, string(path)+": unexpected null",
				))
				findings[len(findings)-1].Pointer = string(pointer)
				s.Locate(findings[len(findings)-1:], n.span)
			}

			if n.kind == '{' && len(node.fields) > 0 {
				seen = make(map[string]bool)
			}
		}

		for i, child := range n.children {
			var (
				p, ptr []byte
				next   *Shape
			)

			ptr = pointer
			ptr = append(ptr, '/')

			if n.kind == '{' {
				ptr = append(ptr, source.PointerToken(child.name)...)
				p = appendJSONKey(path, child.name)

				if seen != nil {
					field, code, message := node.checkKey(child.name, seen)
					next = field

					if message != "" {
						findings = append(findings, diagnostic.New(code, file, string(p)+": "+message))
						findings[len(findings)-1].Pointer = string(ptr)
						s.Locate(findings[len(findings)-1:], child.key)
					}
				}
			} else {
				if node != nil {
					next = node.item
				}

				ptr = strconv.AppendInt(ptr, int64(i), 10)
				p = strconv.AppendInt(append(path, '['), int64(i), 10)
				p = append(p, ']')
			}

			walk(child, p, ptr, next)
		}

		if visit != nil {
			visit(path, pointer, n.span)
		}
	}
	walk(s.json, []byte("$"), nil, shape)

	return findings
}

// appendJSONKey quotes names that would otherwise change or obscure the path.
func appendJSONKey(path []byte, name string) []byte {
	if name == "" ||
		strings.ContainsAny(name, ".[]\"\\") ||
		!strconv.CanBackquote(name) {
		path = strconv.AppendQuote(append(path, '['), name)

		return append(path, ']')
	}

	return append(append(path, '.'), name...)
}

// property prefers exact names, then the first folded match as in encoding/json.
func (p *Shape) property(name string) *property {
	var match *property

	for i := range p.fields {
		field := &p.fields[i]
		if field.name == name {
			match = field

			break
		}

		if match == nil && strings.EqualFold(field.name, name) {
			match = field
		}
	}

	return match
}

// checkKey reports a second spelling of the same field as a duplicate.
func (p *Shape) checkKey(name string, seen map[string]bool) (*Shape, diagnostic.Code, string) {
	var child *Shape

	key := name

	match := p.property(name)
	if match != nil {
		key = match.name
		child = match.child
	}

	if seen[key] {
		return child, diagnostic.ValidateDuplicateJSONKey, fmt.Sprintf("duplicate key %q", key)
	}

	seen[key] = true

	switch {
	case match == nil:
		return nil, diagnostic.ValidateUnknownJSONKey, "unknown key"

	case name != key:
		return child, diagnostic.ValidateJSONKeyCase, fmt.Sprintf("use %q", key)

	default:
		return child, 0, ""
	}
}

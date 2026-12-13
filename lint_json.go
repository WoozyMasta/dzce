// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/woozymasta/lintkit/lint"
)

// broadcastPeriods distinguishes explicit empty times from omitted fields.
//
// A repeated array replaces its predecessor, even if encoding/json reused
// the previous slice entries for missing fields in the new records.
func (s *validationSource) broadcastPeriods(settings *BunkerBroadcastSchedulerSettings) map[string]bool {
	if settings == nil || len(settings.Periods) == 0 {
		return nil
	}

	var (
		last           sourceSpan
		repeated       bool
		empty, pending map[string]bool
	)

	// walkJSON visits each array after its children.
	s.walkJSON("", nil, func(path, _ []byte, span sourceSpan) {
		const periods = "$.schedulersettings.periods"

		key := strings.ToLower(string(path))
		if key == periods {
			repeated = last.end != 0
			last = span
			empty, pending = pending, nil
		} else if strings.HasPrefix(key, periods+"[") && string(s.data[span.start:span.end]) == `""` {
			if pending == nil {
				pending = make(map[string]bool)
			}

			pending[key] = true
		}
	})

	if repeated {
		var fresh []BunkerBroadcastPeriod

		if err := json.Unmarshal(s.data[last.start:last.end], &fresh); err == nil {
			settings.Periods = fresh
		}
	}

	return empty
}

// locateJSONFields matches structured pointers independently of display text.
// Strict checks share this traversal and return findings with their own key and value spans.
func (s *validationSource) locateJSONFields(
	file string, findings []Finding, model *jsonProjection,
) []Finding {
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

	return s.walkJSON(file, model, func(_, path []byte, span sourceSpan) {
		if len(path) > longest {
			return
		}

		// encoding/json accepts case variants and later values replace earlier ones.
		for _, i := range targets[strings.ToLower(string(path))] {
			s.locate(findings[i:i+1], span)
		}
	})
}

// locateJSONError translates encoding/json's one-based offsets into source ranges.
func (s *validationSource) locateJSONError(
	file string, failure []Finding, err error, model *jsonProjection,
) []Finding {
	var (
		syntax   *json.SyntaxError
		mismatch *json.UnmarshalTypeError
	)

	switch {
	case errors.As(err, &syntax):
		end := int(syntax.Offset)
		s.locate(failure, sourceSpan{start: max(0, end-1), end: end})

	case errors.As(err, &mismatch):
		offset := int(mismatch.Offset) - 1

		return s.walkJSON(file, model, func(path, pointer []byte, span sourceSpan) {
			if span.start == offset || span.end-1 == offset {
				s.locate(failure, span)

				failure[0].Pointer = string(pointer)
				failure[0].Message = string(path) + ": " + failure[0].Message
			}
		})

	case errors.Is(err, ErrInvalidJSONRoot):
		start := bytes.Index(s.data, []byte("null"))
		s.locate(failure, sourceSpan{start: start, end: start + 4})
	}

	return nil
}

// walkJSON visits values after their children.
// Single-shot checks only index JSON
// when they need source locations or strict key diagnostics.
func (s *validationSource) walkJSON(
	file string, model *jsonProjection, visit func([]byte, []byte, sourceSpan),
) []Finding {
	if s.json == nil {
		// Syntax errors are reported separately by the typed decoder.
		root, err := indexJSON(s.data)
		if err != nil {
			return nil
		}

		s.json = root
	}

	var findings []Finding

	var walk func(*jsonNode, []byte, []byte, *jsonProjection)

	walk = func(n *jsonNode, path, pointer []byte, node *jsonProjection) {
		var seen map[string]bool

		if node != nil {
			if n.kind == 'n' {
				findings = append(findings, newDiagnostic(
					CodeValidateJSONNull, file, string(path)+": unexpected null",
				))
				findings[len(findings)-1].Pointer = string(pointer)
				s.locate(findings[len(findings)-1:], n.span)
			}

			if n.kind == '{' && len(node.fields) > 0 {
				seen = make(map[string]bool)
			}
		}

		for i, child := range n.children {
			var (
				p, ptr []byte
				next   *jsonProjection
			)

			ptr = pointer
			ptr = append(ptr, '/')

			if n.kind == '{' {
				ptr = append(ptr, pointerToken(child.name)...)
				p = appendJSONKey(path, child.name)

				if seen != nil {
					field, code, message := node.checkKey(child.name, seen)
					next = field

					if message != "" {
						findings = append(findings, newDiagnostic(code, file, string(p)+": "+message))
						findings[len(findings)-1].Pointer = string(ptr)
						s.locate(findings[len(findings)-1:], child.key)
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
	walk(s.json, []byte("$"), nil, model)

	return findings
}

// appendJSONKey quotes names that would otherwise change or obscure the path.
func appendJSONKey(path []byte, name string) []byte {
	if name == "" || strings.ContainsAny(name, ".[]\"\\") || !strconv.CanBackquote(name) {
		path = strconv.AppendQuote(append(path, '['), name)

		return append(path, ']')
	}

	return append(append(path, '.'), name...)
}

// property prefers exact names, then the first folded match as in encoding/json.
func (p *jsonProjection) property(name string) *jsonProperty {
	var match *jsonProperty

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
func (p *jsonProjection) checkKey(name string, seen map[string]bool) (*jsonProjection, lint.Code, string) {
	var child *jsonProjection

	key := name

	match := p.property(name)
	if match != nil {
		key = match.name
		child = match.child
	}

	if seen[key] {
		return child, CodeValidateDuplicateJSONKey, fmt.Sprintf("duplicate key %q", key)
	}

	seen[key] = true

	switch {
	case match == nil:
		return nil, CodeValidateUnknownJSONKey, "unknown key"

	case name != key:
		return child, CodeValidateJSONKeyCase, fmt.Sprintf("use %q", key)

	default:
		return child, 0, ""
	}
}

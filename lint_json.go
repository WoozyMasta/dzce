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
	s.walkJSON("", nil, func(path []byte, span sourceSpan) {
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

// locateJSONFields resolves the canonical "field: detail" prefix produced by the constraint checks.
// Strict checks share this traversal and return findings with their own key and value spans.
func (s *validationSource) locateJSONFields(
	file string, findings []lint.Diagnostic, model *jsonProjection,
) []lint.Diagnostic {
	longest := 0
	targets := make(map[string][]int, len(findings))

	for i := range findings {
		field, _, ok := strings.Cut(findings[i].Message, ": ")
		if !ok {
			continue
		}

		key := strings.ToLower(field)
		targets[key] = append(targets[key], i)
		longest = max(longest, len(key))
	}

	return s.walkJSON(file, model, func(path []byte, span sourceSpan) {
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
	file string, failure []lint.Diagnostic, err error, model *jsonProjection,
) []lint.Diagnostic {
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

		return s.walkJSON(file, model, func(path []byte, span sourceSpan) {
			if span.start == offset || span.end-1 == offset {
				s.locate(failure, span)

				failure[0].Message = string(path) + ": " + failure[0].Message
			}
		})

	case errors.Is(err, ErrInvalidJSONRoot):
		start := bytes.Index(s.data, []byte("null"))
		s.locate(failure, sourceSpan{start: start, end: start + 4})
	}

	return nil
}

// walkJSON revisits syntactically valid input to get exact value boundaries.
// UseNumber avoids rejecting large numbers in unknown fields.
func (s *validationSource) walkJSON(
	file string, model *jsonProjection, visit func([]byte, sourceSpan),
) []lint.Diagnostic {
	var findings []lint.Diagnostic

	decoder := json.NewDecoder(bytes.NewReader(s.data))
	decoder.UseNumber()

	// InputOffset before a key can still point at the preceding comma.
	// Keep the raw quoted span even when the decoded key contains escapes.
	readKey := func(path []byte, node *jsonProjection, seen map[string]bool) ([]byte, *jsonProjection, error) {
		before := int(decoder.InputOffset())

		key, err := decoder.Token()
		if err != nil {
			return nil, nil, err
		}

		name := key.(string)
		child := appendJSONKey(path, name)

		if seen == nil {
			return child, nil, nil
		}

		next, code, message := node.checkKey(name, seen)
		if message != "" {
			end := int(decoder.InputOffset())
			start := before + bytes.IndexByte(s.data[before:end], '"')

			findings = append(findings, newDiagnostic(code, file, string(child)+": "+message))
			s.locate(findings[len(findings)-1:], sourceSpan{start: start, end: end})
		}

		return child, next, nil
	}

	var walk func([]byte, *jsonProjection) error

	walk = func(path []byte, node *jsonProjection) error {
		rest := bytes.TrimLeft(s.data[decoder.InputOffset():], " \t\r\n,:")
		start := len(s.data) - len(rest)

		token, err := decoder.Token()
		if err != nil {
			return err
		}

		if token == nil && node != nil {
			findings = append(findings, newDiagnostic(CodeValidateJSONNull, file, string(path)+": unexpected null"))
			s.locate(findings[len(findings)-1:], sourceSpan{start: start, end: int(decoder.InputOffset())})
		}

		if delim, ok := token.(json.Delim); ok {
			var seen map[string]bool

			if node != nil && delim == '{' && len(node.fields) > 0 {
				seen = make(map[string]bool)
			}

			for i := 0; decoder.More(); i++ {
				var (
					child []byte
					next  *jsonProjection
				)

				if delim == '{' {
					child, next, err = readKey(path, node, seen)
					if err != nil {
						return err
					}
				} else {
					if node != nil {
						next = node.item
					}

					child = strconv.AppendInt(append(path, '['), int64(i), 10)
					child = append(child, ']')
				}

				if err := walk(child, next); err != nil {
					return err
				}
			}

			if _, err := decoder.Token(); err != nil {
				return err
			}
		}

		visit(path, sourceSpan{start: start, end: int(decoder.InputOffset())})

		return nil
	}

	// The typed decoder already checked syntax. Location lookup is best effort.
	_ = walk([]byte("$"), model)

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

// checkKey prefers exact names, then the first folded match as in encoding/json.
// A second spelling of the same field gets a single duplicate diagnostic.
func (p *jsonProjection) checkKey(name string, seen map[string]bool) (*jsonProjection, lint.Code, string) {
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

	var child *jsonProjection

	key := name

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

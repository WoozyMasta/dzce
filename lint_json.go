// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"bytes"
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"github.com/woozymasta/lintkit/lint"
)

// emptyJSONStrings distinguishes explicit empty strings from omitted fields
// when both decode to the same Go string. Omitted broadcast times use game defaults.
func (s *validationSource) emptyJSONStrings() map[string]bool {
	if !bytes.Contains(s.data, []byte(`""`)) {
		return nil
	}

	empty := make(map[string]bool)

	s.walkJSON(func(path []byte, span sourceSpan) {
		if string(s.data[span.start:span.end]) == `""` {
			empty[strings.ToLower(string(path))] = true
		}
	})

	return empty
}

// locateJSONFields resolves the canonical "field: detail" prefix produced by the constraint checks.
// Scan only documents with findings and keep only requested paths.
func (s *validationSource) locateJSONFields(findings []lint.Diagnostic) {
	longest := 0
	targets := make(map[string][]int, len(findings))

	for i := range findings {
		field, _, ok := strings.Cut(findings[i].Message, ": ")
		if !ok {
			continue
		}

		root := "$."
		if strings.HasPrefix(field, "[") {
			root = "$"
		}

		findings[i].Message = root + findings[i].Message
		key := strings.ToLower(root + field)
		targets[key] = append(targets[key], i)
		longest = max(longest, len(key))
	}

	s.walkJSON(func(path []byte, span sourceSpan) {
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
func (s *validationSource) locateJSONError(failure []lint.Diagnostic, err error) {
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

		s.walkJSON(func(path []byte, span sourceSpan) {
			if span.start == offset || span.end-1 == offset {
				s.locate(failure, span)

				failure[0].Message = string(path) + ": " + failure[0].Message
			}
		})

	case errors.Is(err, ErrInvalidJSONRoot):
		start := bytes.Index(s.data, []byte("null"))
		s.locate(failure, sourceSpan{start: start, end: start + 4})
	}
}

// walkJSON revisits syntactically valid input to get exact value boundaries.
// UseNumber avoids rejecting large numbers in unknown fields.
func (s *validationSource) walkJSON(visit func([]byte, sourceSpan)) {
	decoder := json.NewDecoder(bytes.NewReader(s.data))
	decoder.UseNumber()

	var walk func([]byte) error

	walk = func(path []byte) error {
		rest := bytes.TrimLeft(s.data[decoder.InputOffset():], " \t\r\n,:")
		start := len(s.data) - len(rest)

		token, err := decoder.Token()
		if err != nil {
			return err
		}

		if delim, ok := token.(json.Delim); ok {
			for i := 0; decoder.More(); i++ {
				var child []byte

				if delim == '{' {
					key, err := decoder.Token()
					if err != nil {
						return err
					}

					name := key.(string)
					if strings.ContainsAny(name, ".[]") {
						child = strconv.AppendQuote(append(path, '['), name)
						child = append(child, ']')
					} else {
						child = append(append(path, '.'), name...)
					}
				} else {
					child = strconv.AppendInt(append(path, '['), int64(i), 10)
					child = append(child, ']')
				}

				if err := walk(child); err != nil {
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
	_ = walk([]byte("$"))
}

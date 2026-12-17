// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package validate

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/woozymasta/dzce"
	"github.com/woozymasta/dzce/internal/jsonindex"
	"github.com/woozymasta/dzce/internal/source"
	"github.com/woozymasta/dzce/internal/xmlindex"
	"github.com/woozymasta/dzce/model"
)

// Generate creates a complete native file from schema-valid model JSON.
// Use [github.com/woozymasta/dzce/editor.Document.Patch]
// to retain comments, formatting and unmodeled content.
func Generate(k dzce.Kind, raw []byte) ([]byte, error) {
	c, ok := k.Format()
	if !ok || c.Schema == "" {
		return nil, fmt.Errorf("%w: %q", dzce.ErrUnsupportedKind, k)
	}

	if !source.ValidJSON(raw) {
		return nil, fmt.Errorf("%w: invalid JSON or Unicode", model.ErrUnsupportedValue)
	}

	check := schemaFor(c)

	violations, err := check.validator.ValidateJSON(raw)
	if err != nil {
		return nil, fmt.Errorf("validate %s: %w", k, err)
	}

	if len(violations) > 0 {
		first := violations[0]

		return nil, fmt.Errorf(
			"%w: %s %s: %s",
			model.ErrUnsupportedValue,
			k,
			first.InstancePath.String(),
			first.Keyword,
		)
	}

	value := reflect.New(c.Model).Interface()
	if err := json.Unmarshal(raw, value); err != nil {
		return nil, fmt.Errorf("decode model %s: %w", k, err)
	}

	if c.Encoding == "xml" {
		decoder := json.NewDecoder(bytes.NewReader(raw))
		decoder.UseNumber()

		if err := xmlindex.CheckRecord(decoder, xmlindex.Describe(c.Model)); err != nil {
			return nil, fmt.Errorf("%w: %w", model.ErrUnsupportedValue, err)
		}

		return k.Encode(value)
	}

	s := jsonindex.Index{Buffer: source.New(raw)}
	findings := s.Walk("", check.strict, nil)

	if len(findings) > 0 {
		return nil, fmt.Errorf("%w: %s", model.ErrUnsupportedValue, findings[0].Message)
	}

	// Native JSON can retain explicit zeroes even for omitempty fields.
	var out bytes.Buffer

	if err := json.Indent(&out, bytes.TrimSpace(raw), "", "    "); err != nil {
		return nil, fmt.Errorf("indent %s: %w", k, err)
	}

	out.WriteByte('\n')

	return out.Bytes(), nil
}

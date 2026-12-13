// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"unicode/utf8"
)

// Document owns an immutable XML or JSON revision.
//
// Construct it with [ParseDocument]. Its methods can run concurrently.
// Applying edits creates bytes for a new revision.
type Document struct {
	format   *codec           // format fixes the interpretation even for ambiguous roots.
	path     string           // path labels diagnostics and need not exist on disk.
	findings []Finding        // findings retain structural XML checks from indexing.
	source   validationSource // source owns the input and its index.
}

// Span addresses [Start, End) in original UTF-8 bytes.
type Span struct {
	// Start is the first included byte.
	Start int `json:"start"`

	// End is the first byte after the region.
	End int `json:"end"`
}

// ParseDocument indexes well-formed text without requiring valid typed values.
// Pass [KindUnknown] for detection. An explicit kind takes precedence over path.
func ParseDocument(kind Kind, path string, data []byte) (*Document, error) {
	path = strings.TrimSpace(path)
	if kind == KindUnknown {
		kind = DetectContent(path, data)
	}

	c := formats[kind]
	if c == nil || c.Schema == "" {
		return nil, fmt.Errorf("%w: %q", ErrUnsupportedKind, kind)
	}

	d, err := indexDocument(c, path, bytes.Clone(data))
	if err != nil {
		return nil, err
	}

	return d, nil
}

// indexDocument takes ownership of data.
// Failed scans retain their partial index for diagnostics and read-only navigation.
func indexDocument(c *codec, path string, data []byte) (*Document, error) {
	d := &Document{
		format: c,
		path:   path,
		source: validationSource{data: data, strictXML: true},
	}
	s := &d.source
	s.decoded = sync.OnceValues(func() (any, error) { return c.decode(s.data) })

	var err error

	if c.xml != nil {
		d.findings, err = s.checkXMLDocument(path, c.xml)
		if err == nil && string(s.xmlRoot().local(s.xmlRoot().name())) != c.XMLRoot {
			return d, fmt.Errorf("%w: expected <%s> for %s", ErrUnsupportedValue, c.XMLRoot, c.Kind)
		}
	} else {
		s.json, err = indexJSON(s.data)
		if err == nil && (!utf8.Valid(s.data) || !validRecordSurrogates(s.data)) {
			return d, fmt.Errorf("%w: invalid JSON Unicode", ErrUnsupportedValue)
		}
	}

	if err != nil {
		return d, fmt.Errorf("index %s: %w", c.Kind, err)
	}

	return d, nil
}

// Kind identifies the model selected when indexing this revision.
func (d *Document) Kind() Kind {
	return d.format.Kind
}

// Bytes returns an independent copy of the exact source.
func (d *Document) Bytes() []byte {
	return bytes.Clone(d.source.data)
}

// JSON projects the decoded model for a schema-driven editor.
//
// Omission and default values follow Go model tags.
// Use [Document.Span] for source presence.
func (d *Document) JSON() ([]byte, error) {
	value, err := d.source.decoded()
	if err != nil {
		return nil, err
	}

	data, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("project %s: %w", d.Kind(), err)
	}

	return data, nil
}

// Span locates a unique, present JSON Pointer.
//
// It covers the JSON value, the entire XML element, or the bytes inside an attribute's quotes.
// An XML list has no container of its own. Address a specific record.
func (d *Document) Span(pointer string) (Span, bool) {
	spans := d.Spans(pointer)
	if len(spans) != 1 {
		return Span{}, false
	}

	return spans[0], true
}

// Validate checks this revision without rebuilding its source index.
func (d *Document) Validate(mode ValidationMode) AnalysisResult {
	// Keep lazy line offsets and the sorted result private to this call.
	s := d.source

	var findings []Finding

	for i := range d.findings {
		f := &d.findings[i]
		if mode&StrictXML == 0 && f.strict {
			continue
		}

		findings = append(findings, *f)
	}

	return s.validateModel(d.format, d.path, mode&StrictJSON != 0, findings)
}

// Generate creates a complete native file from schema-valid model JSON.
// Use [Document.Patch] to retain comments, formatting and unmodeled content.
func (k Kind) Generate(raw []byte) ([]byte, error) {
	c := formats[k]
	if c == nil || c.Schema == "" {
		return nil, fmt.Errorf("%w: %q", ErrUnsupportedKind, k)
	}

	if !validJSONValue(raw) {
		return nil, fmt.Errorf("%w: invalid JSON or Unicode", ErrUnsupportedValue)
	}

	check := c.schema()

	violations, err := check.validator.ValidateJSON(raw)
	if err != nil {
		return nil, fmt.Errorf("validate %s: %w", k, err)
	}

	if len(violations) > 0 {
		first := violations[0]

		return nil, fmt.Errorf("%w: %s %s: %s", ErrUnsupportedValue, k, first.InstancePath.String(), first.Keyword)
	}

	value := reflect.New(c.model).Interface()
	if err := json.Unmarshal(raw, value); err != nil {
		return nil, fmt.Errorf("decode model %s: %w", k, err)
	}

	if c.xml != nil {
		decoder := json.NewDecoder(bytes.NewReader(raw))
		decoder.UseNumber()

		if err := checkRecordJSON(decoder, c.xml); err != nil {
			return nil, fmt.Errorf("%w: %w", ErrUnsupportedValue, err)
		}

		return c.encode(value)
	}

	s := validationSource{data: raw}
	findings := s.walkJSON("", check.strict(), nil)

	if len(findings) > 0 {
		return nil, fmt.Errorf("%w: %s", ErrUnsupportedValue, findings[0].Message)
	}

	// Native JSON can retain explicit zeroes even for omitempty fields.
	var out bytes.Buffer

	if err := json.Indent(&out, bytes.TrimSpace(raw), "", "    "); err != nil {
		return nil, fmt.Errorf("indent %s: %w", k, err)
	}

	out.WriteByte('\n')

	return out.Bytes(), nil
}

// validJSONValue rejects malformed Unicode before encoding/json can replace it.
func validJSONValue(raw []byte) bool {
	return utf8.Valid(raw) && json.Valid(raw) && validRecordSurrogates(raw)
}

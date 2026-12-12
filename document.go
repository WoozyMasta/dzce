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
	"unicode/utf8"

	"github.com/woozymasta/lintkit/lint"
)

// strictXMLCodes selects findings emitted only by the strict scan.
var strictXMLCodes = map[string]bool{
	lint.ApplyCodePrefix("DZCE", CodeValidateUnknownXMLElement):   true,
	lint.ApplyCodePrefix("DZCE", CodeValidateUnknownXMLAttribute): true,
	lint.ApplyCodePrefix("DZCE", CodeValidateDuplicateXMLElement): true,
	lint.ApplyCodePrefix("DZCE", CodeValidateEmptyXMLNumber):      true,
	lint.ApplyCodePrefix("DZCE", CodeValidateUnexpectedXMLText):   true,
}

// Document owns an immutable XML or JSON revision.
//
// Construct it with [ParseDocument]. Its methods can run concurrently.
// Applying edits creates bytes for a new revision.
type Document struct {
	format   *codec            // format fixes the interpretation even for ambiguous roots.
	path     string            // path labels diagnostics and need not exist on disk.
	findings []lint.Diagnostic // findings retain structural XML checks from indexing.
	source   validationSource  // source owns the input and its index.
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

	d := &Document{
		format: c,
		path:   path,
		source: validationSource{data: bytes.Clone(data), strictXML: true},
	}
	s := &d.source

	var err error

	if c.xml != nil {
		d.findings, err = s.checkXMLDocument(path, c.xml)
		if err == nil && string(s.xmlRoot().local(s.xmlRoot().name())) != c.XMLRoot {
			return nil, fmt.Errorf("%w: expected <%s> for %s", ErrUnsupportedValue, c.XMLRoot, kind)
		}
	} else {
		s.json, err = indexJSON(s.data)
		if err == nil && (!utf8.Valid(s.data) || !validRecordSurrogates(s.data)) {
			return nil, fmt.Errorf("%w: invalid JSON Unicode", ErrUnsupportedValue)
		}
	}

	if err != nil {
		return nil, fmt.Errorf("index %s: %w", kind, err)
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
	value, err := d.format.decode(d.source.data)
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
	s := &d.source
	if node := s.json; node != nil {
		if pointer != "" {
			target, err := node.resolve(pointer, false, nil)
			if err != nil {
				return Span{}, false
			}

			node = target.parent.children[target.index]
		}

		return Span{Start: node.span.start, End: node.span.end}, true
	}

	row := s.xmlRoot()

	if pointer != "" {
		lists := make(xmlLists)

		target, err := lists.resolve(row, pointer)
		if err != nil {
			return Span{}, false
		}

		name := target.field.name
		switch {
		case target.field.attr:
			attr, duplicate := target.parent.attributeSpan(name)
			if duplicate || attr.name.start == 0 {
				return Span{}, false
			}

			return Span{Start: attr.value.start, End: attr.value.end}, true

		case target.index != "":
			row, err = lists.item(target.parent, name, target.index)

		default:
			row, err = target.parent.onlyChild(name)
		}

		if err != nil {
			return Span{}, false
		}
	}

	return Span{Start: row.node().open.start, End: row.node().end}, true
}

// Validate checks this revision without rebuilding its source index.
func (d *Document) Validate(options ValidationOptions) AnalysisResult {
	// Keep lazy line offsets and the sorted result private to this call.
	s := d.source

	var findings []lint.Diagnostic

	for i := range d.findings {
		f := &d.findings[i]
		if !options.StrictXML && strictXMLCodes[f.Code] {
			continue
		}

		findings = append(findings, *f)
	}

	return s.validateModel(d.format, d.path, options.StrictJSON, findings)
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
	findings := s.walkJSON("", check.strict(), func([]byte, sourceSpan) {})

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

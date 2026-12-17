// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package editor

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/woozymasta/dzce"
	"github.com/woozymasta/dzce/diagnostic"
	"github.com/woozymasta/dzce/internal/revision"
	"github.com/woozymasta/dzce/internal/source"
	"github.com/woozymasta/dzce/internal/xmlindex"
)

// Document owns an immutable XML or JSON revision.
//
// Construct it with [Parse]. Its methods can run concurrently.
// Applying edits creates bytes for a new revision.
type Document revision.Snapshot

// Span addresses [Start, End) in original UTF-8 bytes.
type Span struct {
	// Start is the first included byte.
	Start int `json:"start"`

	// End is the first byte after the region.
	End int `json:"end"`
}

// ParseError retains diagnostics and completed XML symbols from malformed input.
type ParseError struct {
	cause    error                // cause preserves the original decoder error.
	findings []diagnostic.Finding // findings records structural problems before the error.
	symbols  []Symbol             // symbols includes completed declarations and references.
	location source.Location      // location marks the failing token.
}

// Parse indexes well-formed text without requiring valid typed values.
// Pass [dzce.KindUnknown] for detection. An explicit kind takes precedence over path.
func Parse(kind dzce.Kind, path string, data []byte) (*Document, error) {
	path = strings.TrimSpace(path)
	if kind == dzce.KindUnknown {
		kind = dzce.DetectContent(path, data)
	}

	c, ok := kind.Format()
	if !ok || c.Schema == "" {
		return nil, fmt.Errorf("%w: %q", dzce.ErrUnsupportedKind, kind)
	}

	state, err := revision.Parse(c, path, bytes.Clone(data), kind.Decode)
	doc := (*Document)(state)

	if err != nil {
		failure := &ParseError{
			cause:    err,
			findings: state.Findings(true),
			location: state.Failure(err, true),
		}
		if c.Encoding == "xml" && state.XML().Matches(c.XMLRoot) {
			failure.symbols = doc.Symbols()
		}

		return nil, failure
	}

	return doc, nil
}

// Kind identifies the model selected when indexing this revision.
func (d *Document) Kind() dzce.Kind {
	return (*revision.Snapshot)(d).Kind()
}

// Bytes returns an independent copy of the exact source.
func (d *Document) Bytes() []byte {
	return bytes.Clone((*revision.Snapshot)(d).Buffer().Data)
}

// JSON projects the decoded model for a schema-driven editor.
//
// Omission and default values follow Go model tags.
// Use [Document.Span] for source presence.
func (d *Document) JSON() ([]byte, error) {
	value, err := (*revision.Snapshot)(d).Decoded()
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

// Error reports the indexing failure.
func (e *ParseError) Error() string {
	return e.cause.Error()
}

// Unwrap returns the underlying scanner error.
func (e *ParseError) Unwrap() error {
	return e.cause
}

// Path returns the source label supplied to Parse.
func (d *Document) Path() string {
	return (*revision.Snapshot)(d).Path()
}

// Size reports the byte length of the revision.
func (d *Document) Size() int {
	return len((*revision.Snapshot)(d).Buffer().Data)
}

// Decode creates an independent native model for callers that need to mutate it.
func (d *Document) Decode() (any, error) {
	return d.Kind().Decode((*revision.Snapshot)(d).Buffer().Data)
}

// Position reports the byte position for a source offset.
func (d *Document) Position(offset int) diagnostic.Position {
	buf := (*revision.Snapshot)(d).Buffer()

	return buf.Position(d.Path(), offset)
}

// Findings returns structural findings recorded before the syntax error.
func (e *ParseError) Findings(strict bool) []diagnostic.Finding {
	return xmlindex.Findings(e.findings, strict)
}

// Symbols returns independent copies of identifiers recognized before the failure.
func (e *ParseError) Symbols() []Symbol {
	return slices.Clone(e.symbols)
}

// Diagnostic attaches a rule and message at the failing token.
func (e *ParseError) Diagnostic(code diagnostic.Code, message string) diagnostic.Finding {
	return e.location.Diagnostic(code, message)
}

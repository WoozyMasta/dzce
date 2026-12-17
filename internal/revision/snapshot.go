// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

// Package revision shares immutable document state between editing and validation.
package revision

import (
	"fmt"
	"sync"

	"github.com/woozymasta/dzce"
	"github.com/woozymasta/dzce/diagnostic"
	"github.com/woozymasta/dzce/internal/jsonindex"
	"github.com/woozymasta/dzce/internal/source"
	"github.com/woozymasta/dzce/internal/xmlindex"
	"github.com/woozymasta/dzce/model"
)

// Snapshot owns one immutable revision.
//
// Its fields stay private even when the public Document
// uses this representation as its underlying type.
type Snapshot struct {
	decoded  func() (any, error)  // decoded is shared only by read-only operations.
	xml      *xmlindex.Index      // xml is present only for XML.
	json     jsonindex.Index      // json holds the native JSON tree, when present.
	kind     dzce.Kind            // kind records the selected format.
	path     string               // path labels diagnostics and navigation targets.
	findings []diagnostic.Finding // findings retains structural XML issues.
}

// Parse indexes owned bytes and keeps the partial index on failure.
// The decoder is deferred until projection or validation needs a model.
func Parse(
	format dzce.Format,
	path string,
	data []byte,
	decode func([]byte) (any, error),
) (*Snapshot, error) {
	s := &Snapshot{
		kind:    format.Kind,
		path:    path,
		decoded: sync.OnceValues(func() (any, error) { return decode(data) }),
	}
	buf := source.New(data)

	var err error

	if format.Encoding == "xml" {
		shape := xmlindex.Describe(format.Model)
		s.xml, s.findings, err = xmlindex.Parse(buf, path, shape, true, true)

		if err == nil && !s.xml.Matches(format.XMLRoot) {
			return s, fmt.Errorf(
				"%w: expected <%s> for %s",
				model.ErrUnsupportedValue, format.XMLRoot, format.Kind,
			)
		}
	} else {
		s.json, err = jsonindex.Parse(buf, jsonindex.Describe(format.Model))
	}

	if err != nil {
		return s, fmt.Errorf("index %s: %w", format.Kind, err)
	}

	return s, nil
}

// Kind identifies the registered model.
func (s *Snapshot) Kind() dzce.Kind {
	return s.kind
}

// Path returns the original source label.
func (s *Snapshot) Path() string {
	return s.path
}

// Buffer borrows this revision's immutable input.
func (s *Snapshot) Buffer() source.Buffer {
	if s.xml != nil {
		return s.xml.Buffer
	}

	return s.json.Buffer
}

// Decoded returns the shared model. It must not be modified or exposed.
func (s *Snapshot) Decoded() (any, error) {
	return s.decoded()
}

// XML returns the XML index, or nil for native JSON.
func (s *Snapshot) XML() *xmlindex.Index {
	return s.xml
}

// Root returns the XML root or an empty reference for JSON.
func (s *Snapshot) Root() xmlindex.Element {
	if s.xml == nil {
		return xmlindex.Element{}
	}

	return s.xml.Root()
}

// JSON returns a local view of the immutable JSON index.
func (s *Snapshot) JSON() jsonindex.Index {
	return s.json
}

// Findings selects XML findings without sharing the cached slice.
func (s *Snapshot) Findings(strict bool) []diagnostic.Finding {
	return xmlindex.Findings(s.findings, strict)
}

// Failure locates a conversion or indexing error in this revision.
func (s *Snapshot) Failure(err error, syntax bool) source.Location {
	list := []diagnostic.Finding{{Path: s.path}}
	switch {
	case s.xml == nil:
		s.json.LocateError(s.path, list, err, nil)

	case syntax:
		s.xml.LocateToken(list)

	default:
		s.xml.LocateError(list, err)
	}

	return source.Location{
		Path:    s.path,
		Pointer: list[0].Pointer,
		Start:   list[0].Start,
		End:     list[0].End,
	}
}

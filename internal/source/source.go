// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

// Package source shares byte ranges, edits and pointer syntax between the native indexes.
package source

import (
	"sort"
	"sync"

	"github.com/woozymasta/dzce/diagnostic"
)

// Span addresses [Start, End) in original UTF-8 bytes.
type Span struct {
	// Start is the first included byte.
	Start int `json:"start"`

	// End is the first byte after the region.
	End int `json:"end"`
}

// Location survives a merge without keeping the input or its index alive.
type Location struct {
	Pointer string              // Pointer identifies the originating field before merging.
	Path    string              // Path identifies the declaring document even when indexing failed.
	Start   diagnostic.Position // Start includes the first byte of the field.
	End     diagnostic.Position // End points just past the field.
}

// Buffer shares immutable source bytes and lazy line offsets across readers.
type Buffer struct {
	lines func() []int // lines resolves the first byte of each line on demand.
	Data  []byte       // Data includes the original whitespace and encoding marks.
}

// Diagnostic restores a saved source range on a tree finding.
func (loc Location) Diagnostic(code diagnostic.Code, message string) diagnostic.Finding {
	d := diagnostic.New(code, loc.Path, message)
	d.Start, d.End, d.Pointer = loc.Start, loc.End, loc.Pointer

	return d
}

// New defers scanning for line breaks until the first position lookup.
func New(data []byte) Buffer {
	return Buffer{
		Data: data,
		lines: sync.OnceValue(func() []int {
			starts := []int{0}

			for i, b := range data {
				if b == '\n' {
					starts = append(starts, i+1)
				}
			}

			return starts
		}),
	}
}

// Position uses byte columns, matching encoding/xml's InputPos.
func (s *Buffer) Position(path string, offset int) diagnostic.Position {
	if offset < 0 || offset > len(s.Data) {
		return diagnostic.Position{}
	}

	lines := s.lines()
	line := sort.SearchInts(lines, offset+1)

	return diagnostic.Position{
		File:   path,
		Line:   line,
		Column: offset - lines[line-1] + 1,
		Offset: offset,
	}
}

// Locate assigns a half-open range to findings for the same source token.
func (s *Buffer) Locate(findings []diagnostic.Finding, span Span) {
	if len(findings) == 0 ||
		span.Start < 0 ||
		span.End < span.Start ||
		span.End > len(s.Data) {
		return
	}

	start := s.Position(findings[0].Path, span.Start)
	end := s.Position(findings[0].Path, span.End)

	for i := range findings {
		findings[i].Start = start
		findings[i].End = end
	}
}

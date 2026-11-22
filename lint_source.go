// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"cmp"
	"errors"
	"iter"
	"slices"
	"sort"

	"github.com/woozymasta/lintkit/lint"
)

// sourceSpan covers bytes [start, end) in the original input.
type sourceSpan struct {
	start int // start is the first byte of the token.
	end   int // end is the first byte following the token.
}

// validationSource tracks locations for one validation call.
type validationSource struct {
	rows  map[string][]sourceSpan // rows indexes XML opening tags by model collection.
	data  []byte                  // data is the unmodified input, including line endings.
	lines []int                   // lines holds line starts, built only for files with findings.
	root  sourceSpan              // root identifies the XML document element.
	token sourceSpan              // token tracks the last XML token, including failures.
}

// position uses byte columns, matching encoding/xml's InputPos.
func (s *validationSource) position(path string, offset int) lint.Position {
	if s.lines == nil {
		s.lines = []int{0}

		for i, b := range s.data {
			if b == '\n' {
				s.lines = append(s.lines, i+1)
			}
		}
	}

	line := sort.SearchInts(s.lines, offset+1)

	return lint.Position{
		File:   path,
		Line:   line,
		Column: offset - s.lines[line-1] + 1,
		Offset: offset,
	}
}

// locate assigns a half-open range to findings for the same source token.
func (s *validationSource) locate(findings []lint.Diagnostic, span sourceSpan) {
	if len(findings) == 0 {
		return
	}

	start := s.position(findings[0].Path, span.start)
	end := s.position(findings[0].Path, span.end)

	for i := range findings {
		findings[i].Start = start
		findings[i].End = end
	}
}

// records binds all findings emitted during each iteration to that XML record.
// Matching by index keeps repeated names and unnamed entries distinct.
func (s *validationSource) records(name string, count int, findings *[]lint.Diagnostic) iter.Seq[int] {
	return func(yield func(int) bool) {
		rows := s.rows[name]

		for i := range count {
			before := len(*findings)
			more := yield(i)

			if i < len(rows) {
				s.locate((*findings)[before:], rows[i])
			}

			if !more {
				return
			}
		}
	}
}

// sortSourceFindings orders findings by source offset, preserving rule order at the same token.
func sortSourceFindings(findings []lint.Diagnostic) {
	slices.SortStableFunc(findings, func(a, b lint.Diagnostic) int {
		if a.Start.Line == 0 || b.Start.Line == 0 {
			return cmp.Compare(b.Start.Line, a.Start.Line)
		}

		return cmp.Compare(a.Start.Offset, b.Start.Offset)
	})
}

// locateXMLError points to the decoder cursor when a well-formed value fails typed decoding.
func (s *validationSource) locateXMLError(failure []lint.Diagnostic, err error) {
	if decode, ok := errors.AsType[*xmlDecodeError](err); ok {
		s.locate(failure, sourceSpan{start: decode.offset, end: decode.offset})
	}
}

// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"cmp"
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
	markup    []sourceSpan        // markup excludes comments, CDATA and directives from tag completion.
	decoded   func() (any, error) // decoded is shared only by immutable documents.
	json      *jsonNode           // json holds the indexed root when validating a document revision.
	nodes     []xmlNode           // nodes indexes XML elements in preorder.
	data      []byte              // data is the unmodified input, including line endings.
	lines     []int               // lines holds line starts, built only for files with findings.
	token     sourceSpan          // token tracks the last XML token, including failures.
	strictXML bool                // strictXML enables checks for content ignored by the XML model.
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
func (s *validationSource) locate(findings []Finding, span sourceSpan) {
	if len(findings) == 0 {
		return
	}

	start := s.position(findings[0].Path, span.start)
	end := s.position(findings[0].Path, span.end)

	var pointer string

	if len(s.nodes) > 0 {
		pointer = s.xmlPointer(span)
	}

	for i := range findings {
		if pointer != "" {
			findings[i].Pointer = pointer
		}

		findings[i].Start = start
		findings[i].End = end
	}
}

// sortSourceFindings orders findings by source offset, preserving rule order at the same token.
func sortSourceFindings(findings []Finding) {
	slices.SortStableFunc(findings, func(a, b Finding) int {
		if a.Start.Line == 0 || b.Start.Line == 0 {
			return cmp.Compare(b.Start.Line, a.Start.Line)
		}

		return cmp.Compare(a.Start.Offset, b.Start.Offset)
	})
}

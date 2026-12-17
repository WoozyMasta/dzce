// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package xmlindex

import (
	"slices"

	"github.com/woozymasta/dzce/diagnostic"
	"github.com/woozymasta/dzce/internal/source"
)

// Index retains the source positions of one XML revision.
type Index struct {
	source.Buffer               // Buffer owns the bytes and line index.
	nodes         []node        // nodes stores elements in preorder.
	markup        []source.Span // markup excludes comments and directives from completion.
	token         source.Span   // token is the last scanned token, including failures.
	strictXML     bool          // strictXML enables checks for content ignored by the decoder.
	keepMarkup    bool          // keepMarkup retains markup only for editor queries.
}

// Parse indexes the XML and retains completed tokens on syntax failure.
func Parse(
	buf source.Buffer,
	path string,
	shape *Shape,
	strict, editor bool,
) (*Index, []diagnostic.Finding, error) {
	s := &Index{Buffer: buf, strictXML: strict, keepMarkup: editor}
	ds, err := s.scan(path, shape)

	return s, ds, err
}

// Matches reports whether the opening element has the expected local name.
func (s *Index) Matches(root string) bool {
	r := s.Root()

	return r.source != nil && string(r.local(r.name())) == root
}

// LocateToken anchors a parse failure to the token where scanning stopped.
func (s *Index) LocateToken(findings []diagnostic.Finding) {
	s.locate(findings, s.token)
}

// Findings selects the structural results for the requested XML policy.
func Findings(all []diagnostic.Finding, strict bool) []diagnostic.Finding {
	if strict || len(all) == 0 {
		return slices.Clone(all)
	}

	out := make([]diagnostic.Finding, 0, len(all))
	for i := range all {
		switch all[i].Code {
		case diagnostic.ValidateEmptyXMLNumber,
			diagnostic.ValidateUnexpectedXMLText,
			diagnostic.ValidateUnknownXMLAttribute,
			diagnostic.ValidateUnknownXMLElement,
			diagnostic.ValidateDuplicateXMLElement:
			continue
		}

		out = append(out, all[i])
	}

	if len(out) == 0 {
		return nil
	}

	return out
}

// locate associates a diagnostic with both the bytes and the model pointer.
func (s *Index) locate(ds []diagnostic.Finding, span source.Span) {
	s.Locate(ds, span)

	if len(s.nodes) == 0 || len(ds) == 0 {
		return
	}

	if ptr := s.xmlPointer(span); ptr != "" {
		for i := range ds {
			ds[i].Pointer = ptr
		}
	}
}

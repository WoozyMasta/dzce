// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package diagnostic

import (
	"cmp"
	"slices"
	"strings"
)

// Finding identifies a CE problem independently of its rendered message.
// Start and End form a half-open byte range when Start.Line is nonzero.
type Finding struct {
	// RelatedLocations lists other sources contributing to this finding.
	RelatedLocations []RelatedLocation `json:"relatedLocations,omitempty"`

	// Path identifies the source even when no byte range is available.
	Path string `json:"path"`

	// Pointer is the JSON Pointer of the affected field when known.
	Pointer string `json:"pointer,omitempty"`

	// Message describes the problem for display.
	Message string `json:"message"`

	// Severity is the default level from the CE catalog.
	Severity Severity `json:"severity"`

	// Start is the first affected byte with a one-based line and byte column.
	Start Position `json:"start,omitzero"`

	// End is the position immediately after the affected bytes.
	End Position `json:"end,omitzero"`

	// Code selects the rule in [Lookup].
	Code Code `json:"code"`
}

// RelatedLocation points to a contributing field in a separate source revision.
type RelatedLocation struct {
	// Path identifies the referenced document.
	Path string `json:"path"`

	// Pointer addresses the original model field, when known.
	Pointer string `json:"pointer,omitempty"`

	// Message explains the relationship.
	Message string `json:"message"`

	// Start is the inclusive source position.
	Start Position `json:"start,omitzero"`

	// End is the exclusive source position.
	End Position `json:"end,omitzero"`
}

// Position uses one-based lines and byte columns with a zero-based byte offset.
type Position struct {
	// File is the source label supplied by the caller.
	File string `json:"file,omitempty"`

	// Line starts at one. Zero indicates an unknown position.
	Line int `json:"line,omitempty"`

	// Column counts bytes from the start of the line, beginning at one.
	Column int `json:"column,omitempty"`

	// Offset counts bytes from the beginning of the file.
	Offset int `json:"offset,omitempty"`
}

// Sort orders findings by source offset, preserving rule order at the same token.
func Sort(findings []Finding) {
	slices.SortStableFunc(findings, func(a, b Finding) int {
		if a.Start.Line == 0 || b.Start.Line == 0 {
			return cmp.Compare(b.Start.Line, a.Start.Line)
		}

		return cmp.Compare(a.Start.Offset, b.Start.Offset)
	})
}

// New creates a native finding with its catalog severity.
func New(code Code, path string, message string) Finding {
	diagnostic := Finding{
		Code:    code,
		Path:    path,
		Message: strings.TrimSpace(message),
	}
	if spec, ok := Lookup(code); ok {
		diagnostic.Severity = spec.Severity
	}

	return diagnostic
}

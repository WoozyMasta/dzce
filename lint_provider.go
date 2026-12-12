// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"fmt"

	"github.com/woozymasta/lintkit/lint"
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
	Severity lint.Severity `json:"severity"`

	// Start is the first affected byte with a one-based line and byte column.
	Start lint.Position `json:"start,omitzero"`

	// End is the position immediately after the affected bytes.
	End lint.Position `json:"end,omitzero"`

	// Code selects the rule in [DiagnosticByCode].
	Code lint.Code `json:"code"`

	strict bool // strict marks findings exclusive to a strict scan.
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
	Start lint.Position `json:"start,omitzero"`

	// End is the exclusive source position.
	End lint.Position `json:"end,omitzero"`
}

// NewLintProvider exposes the CE catalog and converts native findings to lintkit.
func NewLintProvider() (*lint.DiagnosticProvider[Finding], error) {
	provider, err := lint.NewDiagnosticProvider(
		diagnosticCodeCatalogConfig, diagnosticCatalog, Finding.diagnostic,
	)
	if err != nil {
		return nil, fmt.Errorf("create dzce diagnostic provider: %w", err)
	}

	return provider, nil
}

// diagnostic leaves public code and rule ID generation to lintkit.
//
//nolint:gocritic // DiagnosticProvider[Finding] requires a by-value conversion callback.
func (f Finding) diagnostic() (lint.Code, lint.Diagnostic) {
	d := lint.Diagnostic{
		Message:  f.Message,
		Path:     f.Path,
		Start:    f.Start,
		End:      f.End,
		Severity: f.Severity,
	}
	for i := range f.RelatedLocations {
		r := &f.RelatedLocations[i]
		d.RelatedLocations = append(
			d.RelatedLocations,
			lint.RelatedLocation{
				Path:    r.Path,
				Message: r.Message,
				Start:   r.Start,
				End:     r.End,
			},
		)
	}

	return f.Code, d
}

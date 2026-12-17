// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package lint

import (
	"fmt"

	"github.com/woozymasta/dzce/diagnostic"
	"github.com/woozymasta/lintkit/lint"
)

// NewLintProvider exposes the CE catalog and converts native findings to lintkit.
func NewLintProvider() (*lint.DiagnosticProvider[diagnostic.Finding], error) {
	provider, err := lint.NewDiagnosticProvider(
		catalogConfig, providerSpecs(), convert,
	)
	if err != nil {
		return nil, fmt.Errorf("create dzce diagnostic provider: %w", err)
	}

	return provider, nil
}

// convert leaves public code and rule ID generation to lintkit.
//
//nolint:gocritic // DiagnosticProvider[Finding] requires a by-value conversion callback.
func convert(f diagnostic.Finding) (lint.Code, lint.Diagnostic) {
	d := lint.Diagnostic{
		Message:  f.Message,
		Path:     f.Path,
		Start:    lint.Position(f.Start),
		End:      lint.Position(f.End),
		Severity: lint.Severity(f.Severity),
	}
	for i := range f.RelatedLocations {
		r := &f.RelatedLocations[i]
		d.RelatedLocations = append(
			d.RelatedLocations,
			lint.RelatedLocation{
				Path:    r.Path,
				Message: r.Message,
				Start:   lint.Position(r.Start),
				End:     lint.Position(r.End),
			},
		)
	}

	return lint.Code(f.Code), d
}

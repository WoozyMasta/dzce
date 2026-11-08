// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"context"
	"fmt"

	"github.com/woozymasta/lintkit/lint"
)

// Provider maps native DZCE findings to the shared lint contract.
type Provider struct {
	// diagnostics owns stable rule metadata and validates converted findings.
	diagnostics *lint.DiagnosticProvider[diagnosticFinding]
}

// diagnosticFinding pairs a native code with its shared diagnostic payload.
type diagnosticFinding struct {
	// diagnostic points to the original input during conversion.
	diagnostic *lint.Diagnostic

	// code selects the catalog entry for the diagnostic.
	code lint.Code
}

// NewProvider creates a converter for DZCE findings.
func NewProvider() (*Provider, error) {
	diagnostics, err := lint.NewDiagnosticProvider(
		diagnosticCodeCatalogConfig,
		diagnosticCatalog,
		convertDiagnosticFinding,
	)
	if err != nil {
		return nil, fmt.Errorf("create dzce diagnostic provider: %w", err)
	}

	return &Provider{diagnostics: diagnostics}, nil
}

// NewLintProvider is the discovery factory for DZCE diagnostic metadata.
func NewLintProvider() (lint.Provider, error) {
	return NewProvider()
}

// Register contributes DZCE metadata to a lint registrar.
func (provider *Provider) Register(registrar lint.Registrar) error {
	if provider == nil || provider.diagnostics == nil {
		return fmt.Errorf("register dzce diagnostics: %w", lint.ErrInvalidDiagnosticProvider)
	}

	return provider.diagnostics.Register(registrar)
}

// Convert validates and canonicalizes native DZCE diagnostics.
func (provider *Provider) Convert(
	ctx context.Context,
	diagnostics []lint.Diagnostic,
) ([]lint.Diagnostic, error) {
	if provider == nil || provider.diagnostics == nil {
		return nil, fmt.Errorf("convert dzce diagnostics: %w", lint.ErrInvalidDiagnosticProvider)
	}

	findings := make([]diagnosticFinding, len(diagnostics))
	for index := range diagnostics {
		if ctx == nil {
			return nil, fmt.Errorf("convert dzce diagnostics: %w", lint.ErrInvalidDiagnosticProvider)
		}

		if err := ctx.Err(); err != nil {
			return nil, err
		}

		code, ok := lint.ParsePublicCode(diagnostics[index].Code)
		if !ok {
			return nil, fmt.Errorf(
				"convert dzce diagnostic[%d]: invalid public code %q",
				index,
				diagnostics[index].Code,
			)
		}

		publicCode, err := provider.diagnostics.Catalog().PublicCode(code)
		if err != nil {
			return nil, fmt.Errorf("convert dzce diagnostic[%d]: %w", index, err)
		}

		if diagnostics[index].Code != publicCode {
			return nil, fmt.Errorf(
				"convert dzce diagnostic[%d]: code %q does not match %q",
				index,
				diagnostics[index].Code,
				publicCode,
			)
		}

		findings[index] = diagnosticFinding{
			diagnostic: &diagnostics[index],
			code:       code,
		}
	}

	return provider.diagnostics.Convert(ctx, findings)
}

// convertDiagnosticFinding returns the validated catalog code and payload.
func convertDiagnosticFinding(item diagnosticFinding) (lint.Code, lint.Diagnostic) {
	return item.code, *item.diagnostic
}

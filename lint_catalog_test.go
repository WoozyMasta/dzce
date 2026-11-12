// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"reflect"
	"testing"

	"github.com/woozymasta/lintkit/lint"
	"github.com/woozymasta/lintkit/linttest"
)

// TestLintRuleSpecsMatchCatalog checks the lintkit contract for the diagnostic catalog.
func TestLintRuleSpecsMatchCatalog(t *testing.T) {
	t.Parallel()

	catalog, err := lint.NewCodeCatalog(diagnosticCodeCatalogConfig, diagnosticCatalog)
	if err != nil {
		t.Fatalf("NewCodeCatalog() error: %v", err)
	}

	linttest.AssertCodeCatalogContract(t, catalog)
}

// TestLintRuleIDMatchesCodeCatalog checks that public rule IDs agree with the catalog mapping.
func TestLintRuleIDMatchesCodeCatalog(t *testing.T) {
	t.Parallel()

	catalog, err := lint.NewCodeCatalog(diagnosticCodeCatalogConfig, diagnosticCatalog)
	if err != nil {
		t.Fatalf("NewCodeCatalog() error: %v", err)
	}

	for _, spec := range DiagnosticCatalog() {
		expected, err := catalog.RuleID(spec.Code)
		if err != nil {
			t.Fatalf("catalog.RuleID(%d) error: %v", spec.Code, err)
		}

		got := LintRuleID(spec.Code)
		if got != expected {
			t.Fatalf("LintRuleID(%d)=%q, want %q", spec.Code, got, expected)
		}
	}
}

// TestDiagnosticCatalogIntegrity checks diagnostic codes for uniqueness and required metadata.
func TestDiagnosticCatalogIntegrity(t *testing.T) {
	t.Parallel()

	catalog := DiagnosticCatalog()
	if len(catalog) == 0 {
		t.Fatal("expected non-empty diagnostics catalog")
	}

	seen := make(map[lint.Code]struct{}, len(catalog))
	for _, spec := range catalog {
		if spec.Code == 0 {
			t.Fatal("diagnostic catalog contains empty code")
		}

		if spec.Scope == "" {
			t.Fatalf("diagnostic %d has empty scope", spec.Code)
		}

		if spec.Severity == "" {
			t.Fatalf("diagnostic %d has empty severity", spec.Code)
		}

		if spec.Message == "" {
			t.Fatalf("diagnostic %d has empty message", spec.Code)
		}

		if _, ok := seen[spec.Code]; ok {
			t.Fatalf("diagnostic catalog has duplicate code %d", spec.Code)
		}

		seen[spec.Code] = struct{}{}

		lookup, ok := DiagnosticByCode(spec.Code)
		if !ok {
			t.Fatalf("DiagnosticByCode(%d) returned not found", spec.Code)
		}

		if !reflect.DeepEqual(lookup, spec) {
			t.Fatalf("DiagnosticByCode(%d) returned different spec", spec.Code)
		}
	}
}

// TestDiagnosticByCodeUnknown checks that the reserved zero code has no catalog entry.
func TestDiagnosticByCodeUnknown(t *testing.T) {
	t.Parallel()

	if _, ok := DiagnosticByCode(0); ok {
		t.Fatal("expected unknown diagnostic code lookup to fail")
	}
}

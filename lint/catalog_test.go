// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package lint

import (
	"testing"

	"github.com/woozymasta/dzce/diagnostic"
	"github.com/woozymasta/lintkit/lint"
	"github.com/woozymasta/lintkit/linttest"
)

// TestLintRuleSpecsMatchCatalog checks the lintkit contract for the diagnostic catalog.
func TestLintRuleSpecsMatchCatalog(t *testing.T) {
	t.Parallel()

	provider, err := NewLintProvider()
	if err != nil {
		t.Fatal(err)
	}

	linttest.AssertCodeCatalogContract(t, provider.Catalog())
}

// TestLintRuleIDMatchesCodeCatalog checks conversion of all native rule identifiers.
func TestLintRuleIDMatchesCodeCatalog(t *testing.T) {
	t.Parallel()

	provider, err := NewLintProvider()
	if err != nil {
		t.Fatal(err)
	}

	catalog := provider.Catalog()
	for _, spec := range diagnostic.Catalog() {
		got, err := catalog.RuleID(lint.Code(spec.Code))
		want := "dzce." + spec.Scope + "." + spec.Name

		if err != nil || got != want {
			t.Fatalf("RuleID(%d) = %q, %v, want %q", spec.Code, got, err, want)
		}
	}
}

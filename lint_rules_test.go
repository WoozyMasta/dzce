// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"context"
	"testing"

	"github.com/woozymasta/lintkit/lint"
	"github.com/woozymasta/lintkit/linting"
)

// TestNewLintProviderRegistersCatalog checks that the provider installs rules in the lint engine.
func TestNewLintProviderRegistersCatalog(t *testing.T) {
	t.Parallel()

	provider, err := NewLintProvider()
	if err != nil {
		t.Fatalf("NewLintProvider() error: %v", err)
	}

	engine, err := linting.NewEngine(provider)
	if err != nil {
		t.Fatalf("linting.NewEngine() error: %v", err)
	}

	if len(engine.Rules()) == 0 {
		t.Fatal("len(engine.Rules())=0, want >0")
	}
}

// TestProviderConvertsFindings checks the rule ID derived from a prefixed finding code.
func TestProviderConvertsFindings(t *testing.T) {
	t.Parallel()

	provider, err := NewProvider()
	if err != nil {
		t.Fatalf("NewProvider() error: %v", err)
	}

	got, err := provider.Convert(context.Background(), []lint.Diagnostic{
		{
			Code:    lint.ApplyCodePrefix("DZCE", CodeGlobalsInvalidTypeTag),
			Message: "bad type",
		},
	})
	if err != nil {
		t.Fatalf("Provider.Convert() error: %v", err)
	}

	if len(got) != 1 {
		t.Fatalf("len(got)=%d, want 1", len(got))
	}

	if got[0].RuleID != LintRuleID(CodeGlobalsInvalidTypeTag) {
		t.Fatalf("RuleID=%q, want %q", got[0].RuleID, LintRuleID(CodeGlobalsInvalidTypeTag))
	}
}

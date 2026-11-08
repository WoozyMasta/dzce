// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import "github.com/woozymasta/lintkit/lint"

var (
	// diagnosticCodeCatalogConfig describes stable dzce diagnostic identifiers.
	diagnosticCodeCatalogConfig = lint.CodeCatalogConfig{
		Module:            LintModule,
		CodePrefix:        "DZCE",
		ModuleName:        "DayZ CE",
		ModuleDescription: "Lint rules for DayZ central economy configuration files.",
		ScopeDescriptions: map[string]string{
			ScopeParse:    "Parse diagnostics for CE input payloads.",
			ScopeValidate: "Validation diagnostics for CE configuration shapes and values.",
			ScopeSemantic: "Semantic validation diagnostics for decoded CE models.",
			ScopeCrossref: "Cross-file reference diagnostics for merged CE trees.",
			ScopeMerge:    "Include graph and merge diagnostics for economycore trees.",
		},
	}
	// diagnosticCodeCatalog provides validated lookup and rule metadata.
	diagnosticCodeCatalog, diagnosticCodeCatalogErr = lint.NewCodeCatalog(
		diagnosticCodeCatalogConfig,
		diagnosticCatalog,
	)
)

// DiagnosticRuleSpec converts one diagnostic spec into lint rule metadata.
//
//nolint:gocritic // Preserve the public by-value CodeSpec signature.
func DiagnosticRuleSpec(spec lint.CodeSpec) (lint.RuleSpec, error) {
	if diagnosticCodeCatalogErr != nil {
		return lint.RuleSpec{}, diagnosticCodeCatalogErr
	}

	catalog, err := lint.NewCodeCatalog(diagnosticCodeCatalogConfig, []lint.CodeSpec{spec})
	if err != nil {
		return lint.RuleSpec{}, err
	}

	rules := catalog.RuleSpecs()

	return rules[0], nil
}

// LintRuleID returns lint rule ID mapped from stable dzce diagnostic code.
func LintRuleID(code lint.Code) string {
	ruleID, err := diagnosticCodeCatalog.RuleID(code)
	if err != nil {
		return LintModule + ".unknown"
	}

	return ruleID
}

// DiagnosticCatalog returns stable diagnostics metadata list.
func DiagnosticCatalog() []lint.CodeSpec {
	return diagnosticCodeCatalog.CodeSpecs()
}

// DiagnosticByCode returns diagnostic metadata for one code token.
func DiagnosticByCode(code lint.Code) (lint.CodeSpec, bool) {
	return diagnosticCodeCatalog.ByCode(code)
}

// LintRuleSpecs returns deterministic lint rule specs from diagnostics catalog.
func LintRuleSpecs() []lint.RuleSpec {
	return diagnosticCodeCatalog.RuleSpecs()
}

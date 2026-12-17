// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package lint

import (
	"github.com/woozymasta/dzce/diagnostic"
	"github.com/woozymasta/lintkit/lint"
)

// catalogConfig defines lintkit identifiers and group descriptions.
var catalogConfig = lint.CodeCatalogConfig{
	Module:            "dzce",
	CodePrefix:        "DZCE",
	ModuleName:        "DayZ CE",
	ModuleDescription: "Lint rules for DayZ central economy configuration files.",
	ScopeDescriptions: map[string]string{
		diagnostic.ScopeParse:    "Parse diagnostics for CE input payloads.",
		diagnostic.ScopeValidate: "Validation diagnostics for CE configuration shapes and values.",
		diagnostic.ScopeSemantic: "Semantic validation diagnostics for decoded CE models.",
		diagnostic.ScopeCrossref: "Cross-file reference diagnostics for merged CE trees.",
		diagnostic.ScopeMerge:    "Include graph and merge diagnostics for economycore trees.",
	},
}

// providerSpecs maps each CE rule to its lintkit representation.
func providerSpecs() []lint.CodeSpec {
	catalog := diagnostic.Catalog()
	out := make([]lint.CodeSpec, len(catalog))

	for i := range catalog {
		rule := &catalog[i]
		out[i] = lint.CodeSpec{
			Code:        lint.Code(rule.Code),
			Severity:    lint.Severity(rule.Severity),
			Scope:       rule.Scope,
			Name:        rule.Name,
			Message:     rule.Message,
			Description: rule.Description,
		}
	}

	return out
}

// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package lint_test

import (
	"context"
	"fmt"

	"github.com/woozymasta/dzce"
	"github.com/woozymasta/dzce/lint"
	"github.com/woozymasta/dzce/validate"
)

// ExampleNewLintProvider converts validation results to lintkit diagnostics.
func ExampleNewLintProvider() {
	provider, err := lint.NewLintProvider()
	if err != nil {
		panic(err)
	}

	result := validate.Default.Bytes(dzce.KindGameplay, "cfggameplay.json", []byte(`{"version":}`))

	issues, err := provider.Convert(context.Background(), result.Diagnostics)
	if err != nil {
		panic(err)
	}

	for i := range issues {
		fmt.Println(issues[i].Path, issues[i].RuleID)
	}

	// Output: cfggameplay.json dzce.parse.invalid-json
}

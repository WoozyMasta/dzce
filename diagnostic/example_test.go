// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package diagnostic_test

import (
	"fmt"

	"github.com/woozymasta/dzce/diagnostic"
)

// ExampleLookup adds a stable rule name to a file-specific message.
func ExampleLookup() {
	finding := diagnostic.New(
		diagnostic.CrossRefMissingType,
		"events.xml",
		"Unknown child type Apple",
	)

	if rule, ok := diagnostic.Lookup(finding.Code); ok {
		fmt.Printf("%s: %s [%s] %s\n", finding.Path, finding.Severity, rule.Name, finding.Message)
	}

	// Output: events.xml: error [missing-type] Unknown child type Apple
}

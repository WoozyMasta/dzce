// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

// Package testutil shares fixture and diagnostic checks across CE tests.
package testutil

import (
	"github.com/woozymasta/dzce/diagnostic"
)

// HasCode checks whether diagnostic list contains one numeric code.
func HasCode(diagnostics []diagnostic.Finding, code diagnostic.Code) bool {
	needle := code
	for index := range diagnostics {
		if diagnostics[index].Code == needle {
			return true
		}
	}

	return false
}

// CountCode returns the number of diagnostics with one public code token.
func CountCode(diagnostics []diagnostic.Finding, code diagnostic.Code) int {
	needle := code
	count := 0

	for index := range diagnostics {
		if diagnostics[index].Code == needle {
			count++
		}
	}

	return count
}

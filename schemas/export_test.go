// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package schemas

// NestedFieldsForTest exposes the independent catalog traversal to external contract tests.
func NestedFieldsForTest(name string) ([]Field, error) {
	return fieldsForSchema(name, true)
}

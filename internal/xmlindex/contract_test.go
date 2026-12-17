// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package xmlindex_test

import (
	"testing"

	"github.com/woozymasta/dzce"
	"github.com/woozymasta/dzce/internal/xmlindex"
	"github.com/woozymasta/dzce/schemas"
	"github.com/woozymasta/schemadoc/constraints"
)

// TestRequiredAttributes compares each indexed XML model against its schema.
func TestRequiredAttributes(t *testing.T) {
	t.Parallel()

	for _, format := range dzce.Formats() {
		if format.Encoding != "xml" {
			continue
		}

		raw, err := schemas.Read(format.Schema)
		if err != nil {
			t.Fatal(err)
		}

		validator, err := constraints.Compile(raw)
		if err != nil {
			t.Fatal(err)
		}

		xmlindex.CheckRequired(t, xmlindex.Describe(format.Model), "$", validator.Index(nil))
	}
}

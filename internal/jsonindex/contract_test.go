// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package jsonindex_test

import (
	"testing"

	"github.com/woozymasta/dzce"
	"github.com/woozymasta/dzce/internal/jsonindex"
	"github.com/woozymasta/dzce/schemas"
	"github.com/woozymasta/schemadoc/constraints"
)

// TestModelPaths checks both constrained fields and the entire native JSON model.
func TestModelPaths(t *testing.T) {
	t.Parallel()

	for _, format := range dzce.Formats() {
		if format.Encoding != "json" {
			continue
		}

		raw, err := schemas.Read(format.Schema)
		if err != nil {
			t.Fatal(err)
		}

		v, err := constraints.Compile(raw)
		if err != nil {
			t.Fatal(err)
		}

		fields := v.Index(constraints.Only(
			constraints.Minimum,
			constraints.Maximum,
			constraints.Enum,
			constraints.MinLength,
			constraints.MaxLength,
			constraints.MinItems,
			constraints.MaxItems,
		))
		selected := jsonindex.Bind(
			format.Model, "$", func(path string) bool {
				_, ok := fields[path]

				return ok
			},
		).Paths()

		for path := range fields {
			if !selected[path] {
				t.Errorf("%s: no model binding for %s", format.Kind, path)
			}
		}

		all := jsonindex.Describe(format.Model).Paths()
		for f := range v.Fields() {
			if !all[f.Path] {
				t.Errorf("%s: no strict binding for %s", format.Kind, f.Path)
			}
		}
	}
}

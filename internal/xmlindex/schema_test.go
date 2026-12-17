// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package xmlindex

import (
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/woozymasta/schemadoc/constraints"
)

// CheckRequired compares model presence rules up to each recursive reference.
func CheckRequired(t *testing.T, shape *Shape, path string, fields map[string]constraints.Field) {
	t.Helper()

	if shape == nil || fields[path].Recursive {
		return
	}

	for key, prop := range shape.properties {
		child := path + "." + key
		field, ok := fields[child]

		if !ok {
			// Punctuated keys such as territory-type-list use bracket notation.
			child = fmt.Sprintf("%s[%q]", path, key)
			field, ok = fields[child]
		}

		if !ok {
			t.Errorf("missing schema property %s", child)

			continue
		}

		required := prop.attr && slices.Contains(shape.required, prop.name)
		// An omitted folder resolves relative to the including core.
		// A weather overlay can inherit the previous document's switches.
		switch child {
		case "$.ce[].folder", "$.enable", "$.reset":
			if !field.Required || required {
				t.Errorf("unexpected optional XML contract at %s", child)
			}

		default:
			if field.Required != required {
				t.Errorf(
					"%s: schema required=%v, XML required=%v",
					child, field.Required, required,
				)
			}
		}

		if prop.typ.Kind() == reflect.Slice {
			child += "[]"
		}

		if !prop.attr {
			CheckRequired(t, shape.children[prop.name], child, fields)
		}
	}
}

// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package validate

import (
	"strings"
	"testing"

	"github.com/woozymasta/dzce"
)

// BenchmarkJSONConstraints measures warm validation of repeated nested vectors.
func BenchmarkJSONConstraints(b *testing.B) {
	const trigger = `{
	"Position":[1,2,3],
	"EyeAccommodation":0.5,
	"Breadcrumbs":[{
		"Position":[4,5,6],
		"UseRaycast":1
	}]
}`

	data := []byte(`{"Triggers":[` + strings.Repeat(trigger+",", 255) + trigger + `]}`)

	const name = "cfgundergroundtriggers.json"

	if result := Default.Bytes(
		dzce.KindUnknown,
		name, data,
	); result.Status != OK || len(result.Diagnostics) != 0 {
		b.Fatalf("invalid benchmark fixture: %+v", result)
	}

	b.ReportAllocs()
	b.SetBytes(int64(len(data)))

	for b.Loop() {
		Default.Bytes(dzce.KindUnknown, name, data)
	}
}

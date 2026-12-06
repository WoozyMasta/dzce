// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"sync"
	"testing"
)

// TestJSONBinding checks concurrent first use and coverage of every selected field.
func TestJSONBinding(t *testing.T) {
	t.Parallel()

	codec := newJSONFormat[ObjectSpawnerFile](KindObjectSpawner, "object-spawner")

	var (
		checks [8]*jsonCheck
		strict [8]*jsonProjection
		group  sync.WaitGroup
	)

	for i := range checks {
		group.Go(func() {
			checks[i] = codec.jsonConstraints()
			strict[i] = checks[i].strict()
		})
	}

	group.Wait()

	for i, check := range checks {
		if check == nil || check != checks[0] || strict[i] == nil || strict[i] != strict[0] {
			t.Fatal("expected a shared binding")
		}
	}

	for kind, format := range defaultRegistry.formats {
		model, ok := format.(jsonModel)
		if !ok {
			continue
		}

		check := model.jsonConstraints()
		seen := make(map[string]bool)

		var visit func(*jsonProjection, string)

		visit = func(node *jsonProjection, path string) {
			seen[path] = true

			if node == nil {
				return
			}

			if node.item != nil {
				visit(node.item, path+"[]")
			}

			for _, prop := range node.fields {
				visit(prop.child, path+"."+prop.name)
			}
		}

		visit(check.projection, "$")

		for path := range check.fields {
			if !seen[path] {
				t.Errorf("%s: no model binding for %s", kind, path)
			}
		}

		clear(seen)
		visit(check.strict(), "$")

		for field := range check.validator.Fields() {
			if !seen[field.Path] {
				t.Errorf("%s: no strict binding for %s", kind, field.Path)
			}
		}
	}
}

// TestJSONProjection checks decoder semantics that differ from strict validation of raw JSON.
func TestJSONProjection(t *testing.T) {
	t.Parallel()

	tests := []struct {
		kind Kind
		data string
		want []string
	}{
		{
			kind: KindObjectSpawner,
			data: `{"Objects":[{"pos":null,"ypr":[]},{"pos":[]},{"pos":[0],"POS":[0,0,0]}],"unknown":1e999}`,
			want: []string{"$.Objects[1].pos: has 0 values, want exactly 3"},
		},
		{
			kind: KindPlayerRestrictedArea,
			data: `{"safePositions2D":[null],"PRABoxes":[null],"PRAPolygons":[null]}`,
			want: []string{
				"$.safePositions2D[0]: has 0 coordinates, want 2",
				"$.PRABoxes[0]: requires size, rotation and position",
				"$.PRAPolygons[0]: requires at least three points",
			},
		},
		{
			kind: KindBunkerBroadcast,
			data: `{"bunkerSettings":{"lockCodeLength":0},"BunkerSettings":{"numberOfActive":0}}`,
			want: []string{
				"$.bunkerSettings.lockCodeLength: 0 is outside allowed range 3..6",
				"$.bunkerSettings.numberOfActive: 0 is outside allowed range 1..30",
			},
		},
		{
			kind: KindBunkerBroadcast,
			data: `{"playbackSettings":{"dotDuration":1e8},"schedulerSettings":{"periods":[{"startTime":"","endTime":"2460"}]}}`,
			want: []string{
				"$.playbackSettings.dotDuration: 1e+08 is outside allowed range 0.1..5",
				"$.schedulerSettings.periods[0].startTime: has 0 characters, want 4",
				`$.schedulerSettings.periods[0].endTime: "2460" is not a valid HHMM time`,
			},
		},
	}

	for _, test := range tests {
		result := ValidateContentAs(test.kind, "mission.json", []byte(test.data))
		if result.Status != AnalysisStatusOK || len(result.Diagnostics) != len(test.want) {
			t.Errorf("%s: unexpected result %+v", test.data, result)

			continue
		}

		for i, want := range test.want {
			finding := &result.Diagnostics[i]
			if finding.Message != want || finding.End.Offset <= finding.Start.Offset {
				t.Errorf("%s: want %q at source, got %+v", test.kind, want, finding)
			}
		}
	}
}

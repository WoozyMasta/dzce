// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package validate

import (
	"testing"

	"github.com/woozymasta/dzce"
)

// TestJSONProjection checks decoder semantics that differ from strict validation of raw JSON.
func TestJSONProjection(t *testing.T) {
	t.Parallel()

	tests := []struct {
		kind dzce.Kind
		data string
		want []string
	}{
		{
			kind: dzce.KindObjectSpawner,
			data: `{"Objects":[{"pos":null,"ypr":[]},{"pos":[]},{"pos":[0],"POS":[0,0,0]}],"unknown":1e999}`,
			want: []string{"$.Objects[1].pos: has 0 values, want exactly 3"},
		},
		{
			kind: dzce.KindPlayerRestrictedArea,
			data: `{"safePositions2D":[null],"PRABoxes":[null],"PRAPolygons":[null]}`,
			want: []string{
				"$.safePositions2D[0]: has 0 coordinates, want 2",
				"$.PRABoxes[0]: requires size, rotation and position",
				"$.PRAPolygons[0]: requires at least three points",
			},
		},
		{
			kind: dzce.KindBunkerBroadcast,
			data: `{"bunkerSettings":{"lockCodeLength":0},"BunkerSettings":{"numberOfActive":0}}`,
			want: []string{
				"$.bunkerSettings.lockCodeLength: 0 is outside allowed range 3..6",
				"$.bunkerSettings.numberOfActive: 0 is outside allowed range 1..30",
			},
		},
		{
			kind: dzce.KindBunkerBroadcast,
			data: `{"playbackSettings":{"dotDuration":1e8},"schedulerSettings":{"periods":[{"startTime":"","endTime":"2460"}]}}`,
			want: []string{
				"$.playbackSettings.dotDuration: 1e+08 is outside allowed range 0.1..5",
				"$.schedulerSettings.periods[0].startTime: has 0 characters, want 4",
				`$.schedulerSettings.periods[0].endTime: "2460" is not a valid HHMM time`,
			},
		},
	}

	for _, test := range tests {
		result := Default.Bytes(test.kind, "mission.json", []byte(test.data))
		if result.Status != OK || len(result.Diagnostics) != len(test.want) {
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

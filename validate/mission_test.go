// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package validate

import (
	"testing"

	"github.com/woozymasta/dzce"
)

// TestMissionConstraints exercises real JSON entry points and explicit boundary values.
func TestMissionConstraints(t *testing.T) {
	for _, test := range []struct {
		path string
		data string
		want int
	}{
		{
			path: "cfggameplay.json",
			data: `{"SandstormData":{"sandstormFrequency":0.5}}`,
			want: 0,
		},
		{
			path: "cfggameplay.json",
			data: `{"SandstormData":{"sandstormFrequency":3.5}}`,
			want: 0,
		},
		{
			path: "cfgeffectarea.json",
			data: `{"SafePositions":[[1,2],[1,2,3],null]}`,
			want: 2,
		},
		{
			path: "cfgbunkerbroadcast.json",
			data: `{
	"playbackSettings": {
		"dotDuration": 0.1,
		"dashDuration": 5,
		"symbolGapDuration": 5,
		"wordGapDuration": 0.1,
		"pauseBetweenBunkers": 10,
		"messageRepetitions": 5,
		"bunkerRepetitions": 3
	}
}`,
			want: 0,
		},
		{
			path: "cfgbunkerbroadcast.json",
			data: `{
	"playbackSettings": {
		"dotDuration": 0.09,
		"dashDuration": 5.1,
		"symbolGapDuration": 0,
		"wordGapDuration": 6,
		"pauseBetweenBunkers": 0.4,
		"messageRepetitions": 6,
		"bunkerRepetitions": 4
	}
}`,
			want: 7,
		},
		{
			path: "pra/zone.json",
			data: `{
	"PRABoxes": [
		[
			[1, 2, 3],
			[0, 0, 0],
			[4, 5, 6]
		]
	],
	"PRAPolygons": [
		[
			[0, 0],
			[0, 1],
			[1, 1]
		]
	],
	"safePositions2D": [[1, 2]],
	"safePositions3D": [[1, 2, 3]]
}`,
			want: 0,
		},
		{
			path: "pra/zone.json",
			data: `{
	"PRABoxes": [[[1],[2, 3, 4]]],
	"PRAPolygons": [[[0],[1, 2]]],
	"safePositions2D": [[1]],
	"safePositions3D": [[1, 2]]
}`,
			want: 6,
		},
	} {
		result := Default.Bytes(dzce.KindUnknown, test.path, []byte(test.data))
		if result.Status == Unsupported ||
			len(result.Diagnostics) != test.want {
			t.Errorf(
				"%s: got %+v, want %d diagnostics for %s",
				test.path, result, test.want, test.data,
			)
		}
	}
}

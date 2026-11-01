// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"encoding/json"
	"reflect"
	"testing"
)

// TestXMLRootMetadata keeps XML root enforcement out of the public JSON payload.
func TestXMLRootMetadata(t *testing.T) {
	file, err := DecodeTypes([]byte(`<types/>`))
	if err != nil {
		t.Fatal(err)
	}

	data, err := json.Marshal(file)
	if err != nil || string(data) != "{}" {
		t.Fatalf("marshal empty catalog = %s, %v", data, err)
	}

	if _, err := DecodeTypes([]byte(`<events/>`)); err == nil {
		t.Fatal("accepted a different XML root")
	}
}

// TestEffectAreaSettings preserves explicit false and zero through the JSON codec.
func TestEffectAreaSettings(t *testing.T) {
	data := []byte(`{
	"Areas": [{
		"Data": {
			"InnerRingCount": 2,
			"InnerPartDist": 40,
			"OuterRingToggle": false,
			"OuterPartDist": 10,
			"OuterOffset": -5,
			"VerticalLayers": 0,
			"VerticalOffset": 10,
			"EffectModifier": true,
			"EffectInterval": 600,
			"EffectDuration": 30
		}
	}]
}`)

	file, err := DecodeEffectArea(data)
	if err != nil {
		t.Fatal(err)
	}

	encoded, err := EncodeEffectArea(file)
	if err != nil {
		t.Fatal(err)
	}

	var want, got any

	if err := json.Unmarshal(data, &want); err != nil {
		t.Fatal(err)
	}

	if err := json.Unmarshal(encoded, &got); err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("area settings changed: %s", encoded)
	}
}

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
		result := ValidateContent(test.path, []byte(test.data))
		if result.Status == AnalysisStatusUnsupported ||
			len(result.Diagnostics) != test.want {
			t.Errorf(
				"%s: got %+v, want %d diagnostics for %s",
				test.path, result, test.want, test.data,
			)
		}
	}
}

// TestRestoreTerritoryAttributes matches repeated names by geometry and rejects ambiguous tuples.
func TestRestoreTerritoryAttributes(t *testing.T) {
	config, err := DecodeCEProjectConfig([]byte(`<zg-config><territory-type-list>
		<territory-type name="herd">
			<territory name="North" visible="1" color="1">
				<zone name="Graze" x="1" d="25"/><zone name="Graze" x="2" d="94"/>
			</territory>
			<territory name="South" visible="0" color="1"><zone name="Graze" x="3" d="48"/></territory>
		</territory-type>
	</territory-type-list></zg-config>`))
	if err != nil {
		t.Fatal(err)
	}

	files := ExtractTerritoryFilesFromCEProjectConfig(config)
	zones := files["herd"].Territories[0].Zones
	zones[0], zones[1] = zones[1], zones[0]

	ApplyTerritoryFilesToCEProjectConfig(config, files)

	got := config.TerritoryTypeList.Types[0].Territories[0]
	if got.Name != "North" ||
		got.Visible != "1" ||
		got.Zones[0].D != "94" ||
		got.Zones[1].D != "25" {
		t.Fatalf("reordered territory = %+v", got)
	}

	zones[1] = zones[0]

	ApplyTerritoryFilesToCEProjectConfig(config, files)

	for _, zone := range config.TerritoryTypeList.Types[0].Territories[0].Zones {
		if zone.D != "" {
			t.Fatalf("copied D to ambiguous zone: %+v", zone)
		}
	}
}

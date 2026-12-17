// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package validate

import (
	"reflect"
	"strings"
	"testing"

	"github.com/woozymasta/dzce"
	"github.com/woozymasta/dzce/diagnostic"
)

// TestStrictJSONKeys checks Quoted source spans, folded aliases and per-object duplicate tracking.
func TestStrictJSONKeys(t *testing.T) {
	t.Parallel()

	const input = `{
		"objects": [
			{"name":"A", "n\u0061me":"B", "pos":[0,1,2], "POS":[1]},
			{"name":"C", "extra.key":{"deep":null}, "Scale":null}
		],
		"other":1e999
	}`

	data := []byte(input)
	normal := Default.Bytes(dzce.KindObjectSpawner, "custom.json", data)

	if normal.Status != OK || len(normal.Diagnostics) != 1 {
		t.Fatalf("unexpected default result: %+v", normal)
	}

	options := StrictJSON
	result := options.Bytes(dzce.KindObjectSpawner, "custom.json", data)
	want := []struct {
		code diagnostic.Code
		raw  string
		path string
	}{
		{code: diagnostic.ValidateJSONKeyCase, raw: `"objects"`, path: "$.objects"},
		{code: diagnostic.ValidateDuplicateJSONKey, raw: `"n\u0061me"`, path: "$.objects[0].name"},
		{code: diagnostic.ValidateDuplicateJSONKey, raw: `"POS"`, path: "$.objects[0].POS"},
		{code: diagnostic.ValidateInvalidLength, raw: "[1]", path: "$.Objects[0].pos"},
		{code: diagnostic.ValidateUnknownJSONKey, raw: `"extra.key"`, path: `$.objects[1]["extra.key"]`},
		{code: diagnostic.ValidateJSONKeyCase, raw: `"Scale"`, path: "$.objects[1].Scale"},
		{code: diagnostic.ValidateJSONNull, raw: "null", path: "$.objects[1].Scale"},
		{code: diagnostic.ValidateUnknownJSONKey, raw: `"other"`, path: "$.other"},
	}

	if result.Status != Invalid || result.ErrorCount != 7 || len(result.Diagnostics) != len(want) {
		t.Fatalf("unexpected strict result: %+v", result)
	}

	for i, expected := range want {
		d := &result.Diagnostics[i]
		if d.Code != expected.code || d.Start.File != "custom.json" ||
			input[d.Start.Offset:d.End.Offset] != expected.raw ||
			!strings.HasPrefix(d.Message, expected.path+": ") {
			t.Errorf("want %v, got %+v", expected, d)
		}
	}
}

// TestStrictJSONArrays checks root arrays, nested arrays and opaque payloads.
func TestStrictJSONArrays(t *testing.T) {
	t.Parallel()

	options := StrictJSON
	for _, tc := range []struct {
		kind dzce.Kind
		data string
		code diagnostic.Code
		path string
	}{
		{
			kind: dzce.KindGameplayGearPresets,
			data: `[{"name":"A"},{"name":"B","typo":1}]`,
			code: diagnostic.ValidateUnknownJSONKey,
			path: "$[1].typo",
		},
		{
			kind: dzce.KindGameplayGearPresets,
			data: `[null]`,
			code: diagnostic.ValidateJSONNull,
			path: "$[0]",
		},
		{
			kind: dzce.KindObjectSpawner,
			data: `{"Objects":[{"pos":[0,null,0]}]}`,
			code: diagnostic.ValidateJSONNull,
			path: "$.Objects[0].pos[1]",
		},
		{
			kind: dzce.KindGameplay,
			data: `{"version":123,"version":456}`,
			code: diagnostic.ValidateDuplicateJSONKey,
			path: "$.version",
		},
		{
			kind: dzce.KindGameplay,
			data: `{"":true}`,
			code: diagnostic.ValidateUnknownJSONKey,
			path: `$[""]`,
		},
	} {
		result := options.Bytes(tc.kind, "custom.json", []byte(tc.data))
		if len(result.Diagnostics) != 1 ||
			result.Diagnostics[0].Code != tc.code ||
			!strings.HasPrefix(result.Diagnostics[0].Message, tc.path+": ") {
			t.Errorf("%s: %+v", tc.data, result)
		}
	}

	const triggers = `{"Triggers":[{"CustomSpawn":{"mod":[null,{"free":true}]}},{"CustomSpawn":null}]}`

	result := options.Bytes(
		dzce.KindUndergroundTriggers, "custom.json", []byte(triggers),
	)
	if result.Status != OK || len(result.Diagnostics) != 0 {
		t.Fatalf("opaque data should be accepted: %+v", result)
	}
}

// TestStrictJSONDecodeErrors preserves type and syntax failures without partial syntax scans.
func TestStrictJSONDecodeErrors(t *testing.T) {
	t.Parallel()

	options := StrictJSON
	data := []byte(`{"version":"invalid","typo":1}`)

	result := options.Bytes(dzce.KindUnknown, "cfggameplay.json", data)
	if result.ErrorCount != 2 ||
		result.Diagnostics[0].Code != diagnostic.ParseInvalidJSON ||
		result.Diagnostics[1].Code != diagnostic.ValidateUnknownJSONKey {
		t.Fatalf("unexpected type failure: %+v", result)
	}

	for _, input := range []string{`{"unknown":true,}`, "null"} {
		data := []byte(input)
		got := options.Bytes(dzce.KindUnknown, "cfggameplay.json", data)
		want := Default.Bytes(dzce.KindUnknown, "cfggameplay.json", data)

		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %+v, want %+v", input, got, want)
		}
	}
}

// TestBroadcastRepeatedPeriods checks presence against the effective schedule.
func TestBroadcastRepeatedPeriods(t *testing.T) {
	t.Parallel()

	const input = `{"schedulerSettings":{"periods":[{"startTime":"","endTime":"9999"}],"Periods":[{}]}}`

	result := Default.Bytes(dzce.KindBunkerBroadcast, "x.json", []byte(input))

	if len(result.Diagnostics) != 0 {
		t.Fatal(result.Diagnostics)
	}

	opt := StrictJSON
	strict := opt.Bytes(dzce.KindBunkerBroadcast, "x.json", []byte(input))

	if len(strict.Diagnostics) != 1 ||
		strict.Diagnostics[0].Code != diagnostic.ValidateDuplicateJSONKey {
		t.Fatal(strict.Diagnostics)
	}

	const latest = `{"schedulerSettings":{"periods":[{"startTime":"9999"}],"periods":[{"startTime":"9999"}]}}`

	got := Default.Bytes(dzce.KindBunkerBroadcast, "x.json", []byte(latest))

	if len(got.Diagnostics) != 1 ||
		got.Diagnostics[0].Code != diagnostic.ValidateBroadcastTime ||
		got.Diagnostics[0].Start.Offset != strings.LastIndex(latest, `"9999"`) {
		t.Fatal(got.Diagnostics)
	}
}

// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"reflect"
	"strings"
	"testing"

	"github.com/woozymasta/lintkit/lint"
)

// TestStrictJSONKeys checks quoted source spans, folded aliases and per-object duplicate tracking.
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
	normal := ValidateContentAs(KindObjectSpawner, "custom.json", data)

	if normal.Status != AnalysisStatusOK || len(normal.Diagnostics) != 1 {
		t.Fatalf("unexpected default result: %+v", normal)
	}

	options := ValidationOptions{StrictJSON: true}
	result := options.ValidateContentAs(KindObjectSpawner, "custom.json", data)
	want := []struct {
		code lint.Code
		raw  string
		path string
	}{
		{code: CodeValidateJSONKeyCase, raw: `"objects"`, path: "$.objects"},
		{code: CodeValidateDuplicateJSONKey, raw: `"n\u0061me"`, path: "$.objects[0].name"},
		{code: CodeValidateDuplicateJSONKey, raw: `"POS"`, path: "$.objects[0].POS"},
		{code: CodeValidateInvalidLength, raw: "[1]", path: "$.Objects[0].pos"},
		{code: CodeValidateUnknownJSONKey, raw: `"extra.key"`, path: `$.objects[1]["extra.key"]`},
		{code: CodeValidateJSONKeyCase, raw: `"Scale"`, path: "$.objects[1].Scale"},
		{code: CodeValidateJSONNull, raw: "null", path: "$.objects[1].Scale"},
		{code: CodeValidateUnknownJSONKey, raw: `"other"`, path: "$.other"},
	}

	if result.Status != AnalysisStatusInvalid || result.ErrorCount != 7 || len(result.Diagnostics) != len(want) {
		t.Fatalf("unexpected strict result: %+v", result)
	}

	for i, expected := range want {
		d := &result.Diagnostics[i]
		if d.Code != codeToken(expected.code) || d.Start.File != "custom.json" ||
			input[d.Start.Offset:d.End.Offset] != expected.raw ||
			!strings.HasPrefix(d.Message, expected.path+": ") {
			t.Errorf("want %v, got %+v", expected, d)
		}
	}
}

// TestStrictJSONArrays checks root arrays, nested arrays and opaque payloads.
func TestStrictJSONArrays(t *testing.T) {
	t.Parallel()

	options := ValidationOptions{StrictJSON: true}
	for _, tc := range []struct {
		kind Kind
		data string
		code lint.Code
		path string
	}{
		{
			kind: KindGameplayGearPresets,
			data: `[{"name":"A"},{"name":"B","typo":1}]`,
			code: CodeValidateUnknownJSONKey,
			path: "$[1].typo",
		},
		{
			kind: KindGameplayGearPresets,
			data: `[null]`,
			code: CodeValidateJSONNull,
			path: "$[0]",
		},
		{
			kind: KindObjectSpawner,
			data: `{"Objects":[{"pos":[0,null,0]}]}`,
			code: CodeValidateJSONNull,
			path: "$.Objects[0].pos[1]",
		},
		{
			kind: KindGameplay,
			data: `{"version":123,"version":456}`,
			code: CodeValidateDuplicateJSONKey,
			path: "$.version",
		},
		{
			kind: KindGameplay,
			data: `{"":true}`,
			code: CodeValidateUnknownJSONKey,
			path: `$[""]`,
		},
	} {
		result := options.ValidateContentAs(tc.kind, "custom.json", []byte(tc.data))
		if len(result.Diagnostics) != 1 ||
			result.Diagnostics[0].Code != codeToken(tc.code) ||
			!strings.HasPrefix(result.Diagnostics[0].Message, tc.path+": ") {
			t.Errorf("%s: %+v", tc.data, result)
		}
	}

	const triggers = `{"Triggers":[{"CustomSpawn":{"mod":[null,{"free":true}]}},{"CustomSpawn":null}]}`

	result := options.ValidateContentAs(
		KindUndergroundTriggers, "custom.json", []byte(triggers),
	)
	if result.Status != AnalysisStatusOK || len(result.Diagnostics) != 0 {
		t.Fatalf("opaque data should be accepted: %+v", result)
	}
}

// TestStrictJSONDecodeErrors preserves type and syntax failures without partial syntax scans.
func TestStrictJSONDecodeErrors(t *testing.T) {
	t.Parallel()

	options := ValidationOptions{StrictJSON: true}
	data := []byte(`{"version":"invalid","typo":1}`)

	result := options.ValidateContent("cfggameplay.json", data)
	if result.ErrorCount != 2 ||
		result.Diagnostics[0].Code != codeToken(CodeParseInvalidJSON) ||
		result.Diagnostics[1].Code != codeToken(CodeValidateUnknownJSONKey) {
		t.Fatalf("unexpected type failure: %+v", result)
	}

	for _, input := range []string{`{"unknown":true,}`, "null"} {
		data := []byte(input)
		got := options.ValidateContent("cfggameplay.json", data)
		want := ValidateContent("cfggameplay.json", data)

		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %+v, want %+v", input, got, want)
		}
	}
}

// TestBroadcastRepeatedPeriods checks presence against the effective schedule.
func TestBroadcastRepeatedPeriods(t *testing.T) {
	t.Parallel()

	const input = `{"schedulerSettings":{"periods":[{"startTime":"","endTime":"9999"}],"Periods":[{}]}}`

	result := ValidateContentAs(KindBunkerBroadcast, "x.json", []byte(input))

	if len(result.Diagnostics) != 0 {
		t.Fatal(result.Diagnostics)
	}

	opt := ValidationOptions{StrictJSON: true}
	strict := opt.ValidateContentAs(KindBunkerBroadcast, "x.json", []byte(input))

	if len(strict.Diagnostics) != 1 ||
		strict.Diagnostics[0].Code != codeToken(CodeValidateDuplicateJSONKey) {
		t.Fatal(strict.Diagnostics)
	}

	const latest = `{"schedulerSettings":{"periods":[{"startTime":"9999"}],"periods":[{"startTime":"9999"}]}}`

	got := ValidateContentAs(KindBunkerBroadcast, "x.json", []byte(latest))

	if len(got.Diagnostics) != 1 ||
		got.Diagnostics[0].Code != codeToken(CodeValidateBroadcastTime) ||
		got.Diagnostics[0].Start.Offset != strings.LastIndex(latest, `"9999"`) {
		t.Fatal(got.Diagnostics)
	}
}

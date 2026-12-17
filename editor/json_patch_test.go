// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package editor

import (
	"bytes"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/woozymasta/dzce"
)

// TestDocumentPlan applies both formats' edit lists to the original buffer.
func TestDocumentPlan(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct{ path, input, batch, want string }{
		{
			path:  "types.xml",
			input: `<types><!-- Ä --><type name='A'><min>bad</min></type></types>`,
			batch: `[{"path":"/type/0/min","value":2},{"path":"/type/0/name","value":"B & C"}]`,
			want:  `<types><!-- Ä --><type name='B &amp; C'><min>2</min></type></types>`,
		},
		{
			path: "cfggameplay.json",
			input: `{
	"extension":1.20e+03,
	"version" : "bad",
	"WorldsData":{"objectSpawnersArr":["a", "b", "c", "d"]}
}`,
			batch: `[
 {"op":"remove","path":"/WorldsData/objectSpawnersArr/1"},
 {"op":"add","path":"/WorldsData/objectSpawnersArr/-","value":"x"},
 {"op":"remove","path":"/WorldsData/objectSpawnersArr/2"},
 {"op":"add","path":"/WorldsData/objectSpawnersArr/-","value":"y"},
 {"path":"/WorldsData/objectSpawnersArr/3","value":"D"},
 {"op":"add","path":"/WorldsData/lightingConfig","value":2},
 {"path":"/version","value":123}
 ]`,
			want: `{
	"extension":1.20e+03,
	"version" : 123,
	"WorldsData":{"objectSpawnersArr":["a", "D", "x", "y"],"lightingConfig":2}
}`,
		},
		{
			path:  "cfgundergroundtriggers.json",
			input: `{"Triggers":[{"CustomSpawn":{"a/b~c":[0,1,2],"keep":null}}]}`,
			batch: `[
 {"op":"add","path":"/Triggers/0/CustomSpawn/a~1b~0c/1","value":5},
 {"op":"remove","path":"/Triggers/0/CustomSpawn/a~1b~0c/2"},
 {"op":"remove","path":"/Triggers/0/CustomSpawn/a~1b~0c/0"}
 ]`,
			want: `{"Triggers":[{"CustomSpawn":{"a/b~c":[5,1],"keep":null}}]}`,
		},
	} {
		var edits []Edit

		if err := json.Unmarshal([]byte(tc.batch), &edits); err != nil {
			t.Fatal(err)
		}

		doc, err := Parse(dzce.KindUnknown, tc.path, []byte(tc.input))
		if err != nil {
			t.Fatal(err)
		}

		changes, err := doc.Plan(edits...)
		if err != nil {
			t.Fatal(err)
		}

		got := tc.input
		for _, e := range slices.Backward(changes) {
			got = got[:e.Span.Start] + e.Text + got[e.Span.End:]
		}

		raw, err := doc.Patch(edits...)
		if err != nil ||
			string(raw) != tc.want ||
			got != tc.want ||
			string(doc.Bytes()) != tc.input {
			t.Errorf("%s: want %q, plan %q, patch %q, source %q, error %v",
				tc.path, tc.want, got, raw, doc.Bytes(), err)
		}
	}
}

// TestJSONPatchLayout covers adjacent deletions, empty containers and original indices.
func TestJSONPatchLayout(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct{ input, batch, want string }{
		{
			input: `{"Triggers":[]}`,
			batch: `[{"op":"add","path":"/Triggers/0","value":{"Comment":"hi"}}]`,
			want:  `{"Triggers":[{"Comment":"hi"}]}`,
		},
		{
			input: `{"Triggers":[{},{}]}`,
			batch: `[{"op":"remove","path":"/Triggers/0"},{"op":"remove","path":"/Triggers/1"}]`,
			want:  `{"Triggers":[]}`,
		},
		{
			input: `{"Triggers":[{}]}`,
			batch: `[{"op":"remove","path":"/Triggers/0"},{"op":"add","path":"/Triggers/-","value":{}}]`,
			want:  `{"Triggers":[{}]}`,
		},

		{
			input: strings.ReplaceAll(`{
  "Triggers": [
    {}
  ]
}`, "\n", "\r\n"),
			batch: `[{"op":"add","path":"/Triggers/-","value":{}}]`,
			want: strings.ReplaceAll(`{
  "Triggers": [
    {},
    {}
  ]
}`, "\n", "\r\n"),
		},
	} {
		var edits []Edit

		if err := json.Unmarshal([]byte(tc.batch), &edits); err != nil {
			t.Fatal(err)
		}

		raw, err := patchDocument(dzce.KindUndergroundTriggers, []byte(tc.input), edits...)
		if err != nil || string(raw) != tc.want {
			t.Errorf("%s: %s %v", tc.input, raw, err)
		}
	}
}

// TestJSONPatchObjectDash keeps literal object keys distinct from array appends.
func TestJSONPatchObjectDash(t *testing.T) {
	t.Parallel()

	const (
		input = `{"Triggers":[{"CustomSpawn":{}}]}`
		path  = "/Triggers/0/CustomSpawn/"
	)

	first := Edit{Op: Add, Path: path + "first", Value: quoted("1")}
	dash := Edit{Op: Add, Path: path + "-", Value: quoted("2")}
	out, err := patchDocument(dzce.KindUndergroundTriggers, []byte(input), first, dash)

	if err != nil || string(out) != `{"Triggers":[{"CustomSpawn":{"first":"1","-":"2"}}]}` {
		t.Fatalf("%s: %v", out, err)
	}

	if _, err := patchDocument(
		dzce.KindUndergroundTriggers, []byte(input), dash, dash,
	); !errors.Is(err, ErrPatchConflict) {
		t.Fatal(err)
	}
}

// TestJSONPatchRejected rejects ambiguous source paths and incompatible JSON values atomically.
func TestJSONPatchRejected(t *testing.T) {
	t.Parallel()

	const input = `{"Triggers":[{"Comment":"first"}]}`

	for _, tc := range []struct {
		source, batch string
		want          error
	}{
		{
			source: input,
			batch:  `[{"op":"remove","path":"/Triggers/0"},{"path":"/Triggers/0/Comment","value":"new"}]`,
			want:   ErrPatchConflict,
		},
		{
			source: input,
			batch:  `[{"op":"add","path":"/Triggers/0/Comment","value":"new"}]`,
			want:   ErrPatchConflict,
		},
		{
			source: input,
			batch:  `[{"op":"add","path":"/Triggers/0/Typo","value":"new"}]`,
			want:   ErrPatchPath,
		},
		{
			source: input,
			batch:  `[{"path":"/Triggers/01","value":{}}]`,
			want:   ErrPatchPath,
		},
		{
			source: input,
			batch:  `[{"path":"/Triggers/0/Comment","value":123}]`,
			want:   ErrPatchValue,
		},
		{
			source: input,
			batch:  `[{"path":"/Triggers/0/Comment","value":null}]`,
			want:   ErrPatchValue,
		},
		{
			source: input,
			batch:  `[{"op":"add","path":"/Triggers/-","value":{"comment":1}}]`,
			want:   ErrPatchValue,
		},
		{
			source: `{"Triggers":[],"triggers":[]}`,
			batch:  `[{"op":"add","path":"/Triggers/-","value":{}}]`,
			want:   ErrPatchConflict,
		},
		{
			source: `{"Triggers":[],"Trigg\u0065rs":[]}`,
			batch:  `[{"op":"remove","path":"/Triggers"}]`,
			want:   ErrPatchConflict,
		},
	} {
		var edits []Edit

		if err := json.Unmarshal([]byte(tc.batch), &edits); err != nil {
			t.Fatal(err)
		}

		doc, err := Parse(dzce.KindUndergroundTriggers, "", []byte(tc.source))
		if err != nil {
			t.Fatal(err)
		}

		got, err := doc.Plan(edits...)
		if got != nil ||
			!errors.Is(err, tc.want) ||
			!bytes.Equal(doc.Bytes(), []byte(tc.source)) {
			t.Errorf("%s: %v, %v", tc.batch, got, err)
		}
	}
}

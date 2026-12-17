// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package editor

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/woozymasta/dzce"
)

// TestXMLRecordBatch addresses original indices across mixed insertions, edits and removals.
func TestXMLRecordBatch(t *testing.T) {
	t.Parallel()

	data := []byte(strings.ReplaceAll(`<types>
  <!-- first -->
  <type name='A'><nominal>1</nominal></type>
  <type name='B'/>
  <type name='C'><flags crafted="0"/><usage name="Town"/></type>
  <!-- trailing -->
</types>`, "\n", "\r\n"))
	want := strings.ReplaceAll(`<types>
  <!-- first -->
  <type name="X &amp; Y">
    <nominal>0</nominal>
    <flags crafted="0"></flags>
    <usage name="Town"></usage>
  </type>
  <type name='A'><nominal>9</nominal></type>
  <type name='B'/>
  <!-- trailing -->
  <type name="D"></type>
  <type name="E"></type>
</types>`, "\n", "\r\n")

	original := bytes.Clone(data)
	record := json.RawMessage(
		`{"name":"X & Y","nominal":0,"flags":{"crafted":0},"usage":[{"name":"Town"}]}`,
	)
	got, err := patchDocument(dzce.KindTypes, data,
		Edit{Op: Remove, Path: "/type/2"},
		Edit{Op: Add, Path: "/type/0", Value: record},
		Edit{Path: "/type/0/nominal", Value: quoted("9")},
		Edit{Op: Add, Path: "/type/-", Value: json.RawMessage(`{"name":"D"}`)},
		Edit{Op: Add, Path: "/type/-", Value: json.RawMessage(`{"name":"E"}`)},
	)

	if err != nil || string(got) != want || !bytes.Equal(data, original) {
		t.Fatalf("batch: %v\n%s", err, got)
	}
}

// TestXMLNestedRecord checks JSON input, original-length insertion and shared self-closing parents.
func TestXMLNestedRecord(t *testing.T) {
	t.Parallel()

	const (
		input = `<types>
  <type name="A"/>
  <type name="B"><usage name="X"/></type>
</types>`
		edits = `[
			{"op":"add","path":"/type/0/usage/-","value":{"name":"Town"}},
			{"op":"add","path":"/type/0/tag/0","value":{"name":"Food"}},
			{"op":"add","path":"/type/0/min","value":"1"},
			{"op":"add","path":"/type/1/usage/1","value":{"name":"A\u003cB"}},
			{"op":"remove","path":"/type/1/usage/0"}
		]`
		want = `<types>
  <type name="A"><usage name="Town"></usage><tag name="Food"></tag><min>1</min></type>
  <type name="B"><usage name="A&lt;B"></usage></type>
</types>`
	)

	var batch []Edit

	if err := json.Unmarshal([]byte(edits), &batch); err != nil {
		t.Fatal(err)
	}

	got, err := patchDocument(dzce.KindTypes, []byte(input), batch...)
	if err != nil || string(got) != want {
		t.Fatalf("got %s, %v", got, err)
	}
}

// TestXMLRecordValues rejects data that would otherwise be discarded or changed during conversion.
func TestXMLRecordValues(t *testing.T) {
	t.Parallel()

	for _, raw := range []string{
		`null`,
		`[]`,
		`{"name":`,
		`{} {}`,
		`{"Name":"A"}`,
		`{"name":"A","name":"B"}`,
		`{"nominal":"3"}`,
		`{"nominal":null}`,
		`{"name":"\u0000"}`,
		`{"name":"\ud800"}`,
		`{"name":"\uDC00"}`,
		`{"name":"\uD800\uD800"}`,
		`{"usage":[{"name":"\udfff"}]}`,
		`{"usage":[null]}`,
		`{"flags":{"unknown":1}}`,
		`{"usage":[{"name":"X","extension":"Y"}]}`,
	} {
		got, err := patchDocument(dzce.KindTypes, []byte("<types/>"),
			Edit{Op: Add, Path: "/type/-", Value: json.RawMessage(raw)})
		if got != nil || !errors.Is(err, ErrPatchValue) {
			t.Errorf("%s: got %s, %v", raw, got, err)
		}
	}
}

// TestXMLRecordConflicts protects unmodeled content and rejects edits inside deleted records.
func TestXMLRecordConflicts(t *testing.T) {
	t.Parallel()

	for _, row := range []string{
		`<type mod="1"/>`, `<type>extra</type>`, `<type><!-- keep --></type>`, `<type><?keep x?></type>`,
		`<type><extension/></type>`, `<type><flags other="1"/></type>`, `<type><min><!--keep-->1</min></type>`,
		`<type><usage name="A"><ext/></usage></type>`, `<type><x:min>2</x:min></type>`,
	} {
		input := "<types>" + row + "</types>"
		got, err := patchDocument(
			dzce.KindTypes, []byte(input), Edit{Op: Remove, Path: "/type/0"},
		)

		if got != nil || !errors.Is(err, ErrPatchConflict) {
			t.Errorf("%s: got %s, %v", row, got, err)
		}
	}

	const input = `<types><type name="A"/></types>`

	remove := Edit{Op: Remove, Path: "/type/0"}

	for _, other := range []Edit{
		{Path: "/type/0/name", Value: quoted("B")},
		{Op: Add, Path: "/type/0/cost", Value: quoted("1")},
		{Op: Add, Path: "/type/0/usage/-", Value: json.RawMessage(`{"name":"Town"}`)},
	} {
		got, err := patchDocument(dzce.KindTypes, []byte(input), other, remove)
		if got != nil || !errors.Is(err, ErrPatchConflict) ||
			!strings.Contains(err.Error(), other.Path) || !strings.Contains(err.Error(), `"/type/0"`) {
			t.Errorf("%s: got %s, %v", other.Path, got, err)
		}
	}
}

// TestXMLRecordPaths rejects invalid indices, whole-record replacements and incompatible values.
func TestXMLRecordPaths(t *testing.T) {
	t.Parallel()

	record := json.RawMessage(`{"name":"X"}`)
	for _, edit := range []Edit{
		{Op: Add, Path: "/type/2", Value: record},
		{Op: Add, Path: "/type/01", Value: record},
		{Op: Remove, Path: "/type/-"},
		{Op: Remove, Path: "/type/1"},
		{Op: Remove, Path: "/type/0", Value: record},
		{Op: Replace, Path: "/type/0", Value: record},
		{Op: Add, Path: "/type/-", Value: quoted("X")},
		{Op: Add, Path: "/type/0/min", Value: record},
	} {
		got, err := patchDocument(
			dzce.KindTypes, []byte(`<types><type name="A"/></types>`), edit,
		)
		if got != nil || err == nil {
			t.Errorf("%+v: got %s, %v", edit, got, err)
		}
	}
}

// TestXMLRecordMixedParent protects stray text between records while permitting nested edits.
func TestXMLRecordMixedParent(t *testing.T) {
	t.Parallel()

	const input = `<types>
  <type name="A"><min>2</min></type>¨
  <type name="B"/>
</types>`

	data := []byte(input)
	add := Edit{Op: Add, Path: "/type/-", Value: json.RawMessage(`{"name":"C"}`)}

	if got, err := patchDocument(
		dzce.KindTypes, data, add,
	); !errors.Is(err, ErrPatchConflict) || got != nil {
		t.Fatalf("mixed content: got %s, %v", got, err)
	}

	add.Path = "/type/0/usage/-"

	got, err := patchDocument(dzce.KindTypes, data, add)
	if err != nil {
		t.Fatal(err)
	}

	restored, err := patchDocument(
		dzce.KindTypes, got, Edit{Op: Remove, Path: "/type/0/usage/0"},
	)
	if err != nil || string(restored) != input {
		t.Fatalf("nested round trip: got %s, %v", restored, err)
	}
}

// TestXMLRecordEmptyParent keeps multiline formatting even without a sibling.
func TestXMLRecordEmptyParent(t *testing.T) {
	t.Parallel()

	want := strings.ReplaceAll(`<types>
	<type name="A">
		<min>1</min>
	</type>
</types>`, "\n", "\r\n")

	add := Edit{
		Op:    Add,
		Path:  "/type/-",
		Value: json.RawMessage(`{"name":"A","min":1}`),
	}

	got, err := patchDocument(dzce.KindTypes, []byte("<types>\r\n</types>"), add)
	if err != nil || string(got) != want {
		t.Fatalf("got %q, %v", got, err)
	}
}

// TestXMLRecordUnicode preserves valid pairs, literal escapes and explicit replacement characters.
func TestXMLRecordUnicode(t *testing.T) {
	t.Parallel()

	raw := json.RawMessage(`{"name":"\uD83C\udf0d \\ud800 \ufffd"}`)
	got, err := patchDocument(dzce.KindTypes, []byte("<types/>"), Edit{
		Op:    Add,
		Path:  "/type/-",
		Value: raw,
	})

	if err != nil || !bytes.Contains(got, []byte(`🌍 \ud800 �`)) {
		t.Fatalf("got %s, %v", got, err)
	}
}

// TestXMLObjectField edits a singular object through its own pointer.
func TestXMLObjectField(t *testing.T) {
	t.Parallel()

	const (
		input = `<types><type name="A"><!-- keep --></type></types>`
		match = `<types><type name="A"><!-- keep --><flags crafted="0" deloot="1"></flags></type></types>`
	)

	add := Edit{
		Op:    Add,
		Path:  "/type/0/flags",
		Value: json.RawMessage(`{"crafted":0,"deloot":1}`),
	}
	remove := Edit{
		Op:   Remove,
		Path: add.Path,
	}
	got, err := patchDocument(dzce.KindTypes, []byte(input), add)

	if err != nil || string(got) != match {
		t.Fatalf("got %s, %v", got, err)
	}

	if _, err := patchDocument(
		dzce.KindTypes, got, add,
	); !errors.Is(err, ErrPatchConflict) {
		t.Fatal(err)
	}

	restored, err := patchDocument(dzce.KindTypes, got, remove)
	if err != nil || string(restored) != input {
		t.Fatalf("got %s, %v", restored, err)
	}

	for _, body := range []string{
		`<flags mod="1"/>`, `<flags><!-- keep --></flags>`, `<flags/><flags/>`,
	} {
		data := []byte("<types><type>" + body + "</type></types>")
		if _, err := patchDocument(
			dzce.KindTypes, data, remove,
		); !errors.Is(err, ErrPatchConflict) {
			t.Errorf("%s: %v", body, err)
		}
	}
}

// TestXMLObjectTree checks nested records, expansion and protection of existing parents.
func TestXMLObjectTree(t *testing.T) {
	t.Parallel()

	const (
		input = `<economycore/>`
		match = `<economycore><defaults><default name="dyn_radius" value="30"></default></defaults></economycore>`
	)

	add := Edit{
		Op:    Add,
		Path:  "/defaults",
		Value: json.RawMessage(`{"default":[{"name":"dyn_radius","value":"30"}]}`),
	}
	got, err := patchDocument(dzce.KindEconomyCore, []byte(input), add)

	if err != nil || string(got) != match {
		t.Fatalf("got %s, %v", got, err)
	}

	for _, raw := range []string{
		`{"default":[{"bad":1}]}`, `null`, `[]`, `{"default":null}`,
	} {
		add.Value = json.RawMessage(raw)
		if out, err := patchDocument(
			dzce.KindEconomyCore, []byte(input), add,
		); out != nil || !errors.Is(err, ErrPatchValue) {
			t.Errorf("accepted %s: %s, %v", raw, out, err)
		}
	}
}

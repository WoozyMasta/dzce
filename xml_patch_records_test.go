// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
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
	got, err := PatchXML(KindTypes, data,
		XMLEdit{Op: XMLRemove, Path: "/type/2"},
		XMLEdit{Op: XMLAdd, Path: "/type/0", Record: record},
		XMLEdit{Path: "/type/0/nominal", Value: "9"},
		XMLEdit{Op: XMLAdd, Path: "/type/-", Record: json.RawMessage(`{"name":"D"}`)},
		XMLEdit{Op: XMLAdd, Path: "/type/-", Record: json.RawMessage(`{"name":"E"}`)},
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
			{"op":"add","path":"/type/0/usage/-","record":{"name":"Town"}},
			{"op":"add","path":"/type/0/tag/0","record":{"name":"Food"}},
			{"op":"add","path":"/type/0/min","value":"1"},
			{"op":"add","path":"/type/1/usage/1","record":{"name":"A\u003cB"}},
			{"op":"remove","path":"/type/1/usage/0"}
		]`
		want = `<types>
  <type name="A"><usage name="Town"></usage><tag name="Food"></tag><min>1</min></type>
  <type name="B"><usage name="A&lt;B"></usage></type>
</types>`
	)

	var batch []XMLEdit

	if err := json.Unmarshal([]byte(edits), &batch); err != nil {
		t.Fatal(err)
	}

	got, err := PatchXML(KindTypes, []byte(input), batch...)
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
		got, err := PatchXML(KindTypes, []byte("<types/>"),
			XMLEdit{Op: XMLAdd, Path: "/type/-", Record: json.RawMessage(raw)})
		if got != nil || !errors.Is(err, ErrXMLPatchValue) {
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
		got, err := PatchXML(
			KindTypes, []byte(input), XMLEdit{Op: XMLRemove, Path: "/type/0"},
		)

		if got != nil || !errors.Is(err, ErrXMLPatchConflict) {
			t.Errorf("%s: got %s, %v", row, got, err)
		}
	}

	const input = `<types><type name="A"/></types>`

	remove := XMLEdit{Op: XMLRemove, Path: "/type/0"}

	for _, other := range []XMLEdit{
		{Path: "/type/0/name", Value: "B"},
		{Op: XMLAdd, Path: "/type/0/cost", Value: "1"},
		{Op: XMLAdd, Path: "/type/0/usage/-", Record: json.RawMessage(`{"name":"Town"}`)},
	} {
		got, err := PatchXML(KindTypes, []byte(input), other, remove)
		if got != nil || !errors.Is(err, ErrXMLPatchConflict) ||
			!strings.Contains(err.Error(), other.Path) || !strings.Contains(err.Error(), `"/type/0"`) {
			t.Errorf("%s: got %s, %v", other.Path, got, err)
		}
	}
}

// TestXMLRecordPaths rejects invalid indices, whole-record replacements and mixed payloads.
func TestXMLRecordPaths(t *testing.T) {
	t.Parallel()

	record := json.RawMessage(`{"name":"X"}`)
	for _, edit := range []XMLEdit{
		{Op: XMLAdd, Path: "/type/2", Record: record},
		{Op: XMLAdd, Path: "/type/01", Record: record},
		{Op: XMLRemove, Path: "/type/-"},
		{Op: XMLRemove, Path: "/type/1"},
		{Op: XMLRemove, Path: "/type/0", Record: record},
		{Op: XMLReplace, Path: "/type/0", Record: record},
		{Op: XMLAdd, Path: "/type/-", Value: "X", Record: record},
		{Op: XMLAdd, Path: "/type/0/min", Record: record},
	} {
		got, err := PatchXML(
			KindTypes, []byte(`<types><type name="A"/></types>`), edit,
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
	add := XMLEdit{Op: XMLAdd, Path: "/type/-", Record: json.RawMessage(`{"name":"C"}`)}

	if got, err := PatchXML(
		KindTypes, data, add,
	); !errors.Is(err, ErrXMLPatchConflict) || got != nil {
		t.Fatalf("mixed content: got %s, %v", got, err)
	}

	add.Path = "/type/0/usage/-"

	got, err := PatchXML(KindTypes, data, add)
	if err != nil {
		t.Fatal(err)
	}

	restored, err := PatchXML(
		KindTypes, got, XMLEdit{Op: XMLRemove, Path: "/type/0/usage/0"},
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

	add := XMLEdit{
		Op:     XMLAdd,
		Path:   "/type/-",
		Record: json.RawMessage(`{"name":"A","min":1}`),
	}

	got, err := PatchXML(KindTypes, []byte("<types>\r\n</types>"), add)
	if err != nil || string(got) != want {
		t.Fatalf("got %q, %v", got, err)
	}
}

// TestXMLRecordUnicode preserves valid pairs, literal escapes and explicit replacement characters.
func TestXMLRecordUnicode(t *testing.T) {
	t.Parallel()

	raw := json.RawMessage(`{"name":"\uD83C\udf0d \\ud800 \ufffd"}`)
	got, err := PatchXML(KindTypes, []byte("<types/>"), XMLEdit{
		Op:     XMLAdd,
		Path:   "/type/-",
		Record: raw,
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

	add := XMLEdit{
		Op:     XMLAdd,
		Path:   "/type/0/flags",
		Record: json.RawMessage(`{"crafted":0,"deloot":1}`),
	}
	remove := XMLEdit{
		Op:   XMLRemove,
		Path: add.Path,
	}
	got, err := PatchXML(KindTypes, []byte(input), add)

	if err != nil || string(got) != match {
		t.Fatalf("got %s, %v", got, err)
	}

	if _, err := PatchXML(
		KindTypes, got, add,
	); !errors.Is(err, ErrXMLPatchConflict) {
		t.Fatal(err)
	}

	restored, err := PatchXML(KindTypes, got, remove)
	if err != nil || string(restored) != input {
		t.Fatalf("got %s, %v", restored, err)
	}

	for _, body := range []string{
		`<flags mod="1"/>`, `<flags><!-- keep --></flags>`, `<flags/><flags/>`,
	} {
		data := []byte("<types><type>" + body + "</type></types>")
		if _, err := PatchXML(
			KindTypes, data, remove,
		); !errors.Is(err, ErrXMLPatchConflict) {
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

	add := XMLEdit{
		Op:     XMLAdd,
		Path:   "/defaults",
		Record: json.RawMessage(`{"default":[{"name":"dyn_radius","value":"30"}]}`),
	}
	got, err := PatchXML(KindEconomyCore, []byte(input), add)

	if err != nil || string(got) != match {
		t.Fatalf("got %s, %v", got, err)
	}

	for _, raw := range []string{
		`{"default":[{"bad":1}]}`, `null`, `[]`, `{"default":null}`,
	} {
		add.Record = json.RawMessage(raw)
		if out, err := PatchXML(
			KindEconomyCore, []byte(input), add,
		); out != nil || !errors.Is(err, ErrXMLPatchValue) {
			t.Errorf("accepted %s: %s, %v", raw, out, err)
		}
	}
}

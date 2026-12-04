// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"errors"
	"strings"
	"testing"
)

// TestXMLFieldBatch mixes operations while keeping original array indices and layout.
func TestXMLFieldBatch(t *testing.T) {
	t.Parallel()

	const (
		input = `<types>
  <type name="A">
    <!-- keep -->
    <nominal>12</nominal>
    <flags crafted='1' deloot='0' />
    <extension/>
    <min>3</min>
  </type>
  <type name="B"/>
</types>`
		want = `<types>
  <type name="A">
    <!-- keep -->
    <nominal>20</nominal>
    <flags deloot='0' count_in_map='1' count_in_cargo='0' />
    <extension/>
    <restock>40</restock>
    <cost>50</cost>
  </type>
  <type name="B"><nominal>4</nominal><min>1</min></type>
</types>`
	)

	data := []byte(strings.ReplaceAll(input, "\n", "\r\n"))
	got, err := PatchXML(KindTypes, data,
		XMLEdit{Op: XMLAdd, Path: "/type/1/nominal", Value: "4"},
		XMLEdit{Op: XMLRemove, Path: "/type/0/flags/crafted"},
		XMLEdit{Op: XMLAdd, Path: "/type/0/restock", Value: "40"},
		XMLEdit{Op: XMLAdd, Path: "/type/0/flags/count_in_map", Value: "1"},
		XMLEdit{Op: XMLReplace, Path: "/type/0/nominal", Value: "20"},
		XMLEdit{Op: XMLAdd, Path: "/type/0/cost", Value: "50"},
		XMLEdit{Op: XMLAdd, Path: "/type/0/flags/count_in_cargo", Value: "0"},
		XMLEdit{Op: XMLRemove, Path: "/type/0/min"},
		XMLEdit{Op: XMLAdd, Path: "/type/1/min", Value: "1"},
	)

	if err != nil || string(got) != strings.ReplaceAll(want, "\n", "\r\n") {
		t.Fatalf("batch: %v\n%s", err, got)
	}
}

// TestXMLFieldLayout checks empty tags, escaping, indentation and preservation of adjacent comments.
func TestXMLFieldLayout(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		input string
		want  string
		edits []XMLEdit
	}{
		{
			input: `<type />`,
			want:  `<type name="A &amp; B"><nominal>1</nominal></type>`,
			edits: []XMLEdit{
				{Op: XMLAdd, Path: "/type/0/name", Value: "A & B"},
				{Op: XMLAdd, Path: "/type/0/nominal", Value: "1"},
			},
		},
		{
			input: `<type name="X"><min/><nominal><![CDATA[3]]></nominal><!--keep--></type>`,
			want:  `<type><!--keep--></type>`,
			edits: []XMLEdit{
				{Op: XMLRemove, Path: "/type/0/min"},
				{Op: XMLRemove, Path: "/type/0/nominal"},
				{Op: XMLRemove, Path: "/type/0/name"},
			},
		},
		{
			input: "<type><flags\n\tcrafted = '1'\n/></type>",
			want:  "<type><flags\n\tdeloot = '0'\n/></type>",
			edits: []XMLEdit{
				{Op: XMLRemove, Path: "/type/0/flags/crafted"},
				{Op: XMLAdd, Path: "/type/0/flags/deloot", Value: "0"},
			},
		},
		{
			input: "<type>\n</type>",
			want:  "<type>\n\t<min>2</min>\n</type>",
			edits: []XMLEdit{{Op: XMLAdd, Path: "/type/0/min", Value: "2"}},
		},
	} {
		got, err := PatchXML(KindTypes, []byte("<types>"+tc.input+"</types>"), tc.edits...)
		if err != nil || string(got) != "<types>"+tc.want+"</types>" {
			t.Errorf("patch %q: got %q, %v", tc.input, got, err)
		}
	}

	got, err := PatchXML(KindMessages, []byte("<messages><message/></messages>"),
		XMLEdit{Op: XMLAdd, Path: "/message/0/text", Value: "A < B & C"})
	if err != nil || string(got) != "<messages><message><text>A &lt; B &amp; C</text></message></messages>" {
		t.Errorf("message: %s, %v", got, err)
	}
}

// TestXMLFieldConflicts rejects destructive or ambiguous edits without partial output.
func TestXMLFieldConflicts(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		body  string
		op    XMLPatchOp
		field string
		value string
		want  error
	}{
		{body: "<min>2</min>", op: XMLAdd, field: "min", value: "5", want: ErrXMLPatchConflict},
		{body: "", op: XMLAdd, field: "name", value: "X", want: ErrXMLPatchConflict},
		{body: "", op: XMLRemove, field: "min", value: "", want: ErrXMLPatchPath},
		{body: "<flags/>", op: XMLRemove, field: "flags/crafted", value: "", want: ErrXMLPatchPath},
		{body: "", op: XMLAdd, field: "flags/crafted", value: "1", want: ErrXMLPatchPath},
		{body: "", op: XMLAdd, field: "flags", value: "1", want: ErrXMLPatchPath},
		{body: "", op: XMLAdd, field: "usage/0", value: "X", want: ErrXMLPatchPath},
		{body: "<min>1<!--save--></min>", op: XMLRemove, field: "min", value: "", want: ErrXMLPatchConflict},
		{body: "<min><?keep x?></min>", op: XMLRemove, field: "min", value: "", want: ErrXMLPatchConflict},
		{body: `<min ext="X">1</min>`, op: XMLRemove, field: "min", value: "", want: ErrXMLPatchConflict},
		{body: "<min><x/></min>", op: XMLRemove, field: "min", value: "", want: ErrXMLPatchConflict},
		{body: "<min>1</min><min>2</min>", op: XMLRemove, field: "min", value: "", want: ErrXMLPatchConflict},
		{body: "mixed", op: XMLAdd, field: "min", value: "1", want: ErrXMLPatchConflict},
		{body: "", op: XMLAdd, field: "min", value: "bad", want: ErrXMLPatchValue},
		{body: "", op: XMLAdd, field: "min", value: "", want: ErrXMLPatchValue},
		{body: "", op: XMLRemove, field: "name", value: "extra", want: ErrXMLPatchValue},
		{body: "", op: "unknown", field: "name", value: "", want: ErrXMLPatchValue},
		{body: "", op: XMLRemove, field: "cost", value: "", want: ErrXMLPatchConflict},
	} {
		input := `<types><type name="A">` + tc.body + "</type></types>"
		data := []byte(input)
		got, err := PatchXML(KindTypes, data,
			XMLEdit{Op: XMLAdd, Path: "/type/0/cost", Value: "10"},
			XMLEdit{Op: tc.op, Path: "/type/0/" + tc.field, Value: tc.value},
		)

		if got != nil || !errors.Is(err, tc.want) || string(data) != input {
			t.Errorf(
				"%s %q on %q: got %q, %v, want %v",
				tc.op, tc.field, input, got, err, tc.want,
			)
		}
	}
}

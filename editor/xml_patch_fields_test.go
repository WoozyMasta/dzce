// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package editor

import (
	"errors"
	"strings"
	"testing"

	"github.com/woozymasta/dzce"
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
	got, err := patchDocument(dzce.KindTypes, data,
		Edit{Op: Add, Path: "/type/1/nominal", Value: quoted("4")},
		Edit{Op: Remove, Path: "/type/0/flags/crafted"},
		Edit{Op: Add, Path: "/type/0/restock", Value: quoted("40")},
		Edit{Op: Add, Path: "/type/0/flags/count_in_map", Value: quoted("1")},
		Edit{Op: Replace, Path: "/type/0/nominal", Value: quoted("20")},
		Edit{Op: Add, Path: "/type/0/cost", Value: quoted("50")},
		Edit{Op: Add, Path: "/type/0/flags/count_in_cargo", Value: quoted("0")},
		Edit{Op: Remove, Path: "/type/0/min"},
		Edit{Op: Add, Path: "/type/1/min", Value: quoted("1")},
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
		edits []Edit
	}{
		{
			input: `<type />`,
			want:  `<type name="A &amp; B"><nominal>1</nominal></type>`,
			edits: []Edit{
				{Op: Add, Path: "/type/0/name", Value: quoted("A & B")},
				{Op: Add, Path: "/type/0/nominal", Value: quoted("1")},
			},
		},
		{
			input: `<type name="X"><min/><nominal><![CDATA[3]]></nominal><!--keep--></type>`,
			want:  `<type><!--keep--></type>`,
			edits: []Edit{
				{Op: Remove, Path: "/type/0/min"},
				{Op: Remove, Path: "/type/0/nominal"},
				{Op: Remove, Path: "/type/0/name"},
			},
		},
		{
			input: "<type><flags\n\tcrafted = '1'\n/></type>",
			want:  "<type><flags\n\tdeloot = '0'\n/></type>",
			edits: []Edit{
				{Op: Remove, Path: "/type/0/flags/crafted"},
				{Op: Add, Path: "/type/0/flags/deloot", Value: quoted("0")},
			},
		},
		{
			input: "<type>\n</type>",
			want:  "<type>\n\t<min>2</min>\n</type>",
			edits: []Edit{{Op: Add, Path: "/type/0/min", Value: quoted("2")}},
		},
	} {
		got, err := patchDocument(
			dzce.KindTypes, []byte("<types>"+tc.input+"</types>"), tc.edits...,
		)
		if err != nil || string(got) != "<types>"+tc.want+"</types>" {
			t.Errorf("patch %q: got %q, %v", tc.input, got, err)
		}
	}

	got, err := patchDocument(
		dzce.KindMessages,
		[]byte("<messages><message/></messages>"),
		Edit{
			Op:    Add,
			Path:  "/message/0/text",
			Value: quoted("A < B & C"),
		},
	)
	if err != nil || string(got) != "<messages><message><text>A &lt; B &amp; C</text></message></messages>" {
		t.Errorf("message: %s, %v", got, err)
	}
}

// TestXMLFieldConflicts rejects destructive or ambiguous edits without partial output.
func TestXMLFieldConflicts(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		body  string
		op    PatchOp
		field string
		value string
		want  error
	}{
		{body: "<min>2</min>", op: Add, field: "min", value: "5", want: ErrPatchConflict},
		{body: "", op: Add, field: "name", value: "X", want: ErrPatchConflict},
		{body: "", op: Remove, field: "min", value: "", want: ErrPatchPath},
		{body: "<flags/>", op: Remove, field: "flags/crafted", value: "", want: ErrPatchPath},
		{body: "", op: Add, field: "flags/crafted", value: "1", want: ErrPatchPath},
		{body: "", op: Add, field: "flags", value: "1", want: ErrPatchValue},
		{body: "", op: Add, field: "usage/0", value: "X", want: ErrPatchValue},
		{body: "<min>1<!--save--></min>", op: Remove, field: "min", value: "", want: ErrPatchConflict},
		{body: "<min><?keep x?></min>", op: Remove, field: "min", value: "", want: ErrPatchConflict},
		{body: `<min ext="X">1</min>`, op: Remove, field: "min", value: "", want: ErrPatchConflict},
		{body: "<min><x/></min>", op: Remove, field: "min", value: "", want: ErrPatchConflict},
		{body: "<min>1</min><min>2</min>", op: Remove, field: "min", value: "", want: ErrPatchConflict},
		{body: "mixed", op: Add, field: "min", value: "1", want: ErrPatchConflict},
		{body: "", op: Add, field: "min", value: "bad", want: ErrPatchValue},
		{body: "", op: Add, field: "min", value: "", want: ErrPatchValue},
		{body: "", op: Remove, field: "name", value: "extra", want: ErrPatchValue},
		{body: "", op: "unknown", field: "name", value: "", want: ErrPatchValue},
		{body: "", op: Remove, field: "cost", value: "", want: ErrPatchConflict},
	} {
		input := `<types><type name="A">` + tc.body + "</type></types>"
		data := []byte(input)
		edit := Edit{Op: tc.op, Path: "/type/0/" + tc.field}

		if tc.op != Remove || tc.value != "" {
			edit.Value = quoted(tc.value)
		}

		got, err := patchDocument(dzce.KindTypes, data,
			Edit{Op: Add, Path: "/type/0/cost", Value: quoted("10")}, edit,
		)

		if got != nil || !errors.Is(err, tc.want) || string(data) != input {
			t.Errorf(
				"%s %q on %q: got %q, %v, want %v",
				tc.op, tc.field, input, got, err, tc.want,
			)
		}
	}
}

// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package validate

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/woozymasta/dzce"
	"github.com/woozymasta/dzce/diagnostic"
)

// TestStrictXML checks source ranges and suppresses cascading errors inside unknown subtrees.
func TestStrictXML(t *testing.T) {
	t.Parallel()

	const input = `<types xmlns="urn:ce" xmlns:m="urn:mod">
  <type name="A" m:extra="1">
    <nominal units="items">2<other/></nominal>
    <extension ignored="1"><child/>text</extension>
    <!-- comment --> ¨ <![CDATA[ stray ]]>
  </type>
</types>`

	data := []byte(input)
	if result := Default.Bytes(
		dzce.KindUnknown,
		"types.xml", data,
	); result.Status != OK || len(result.Diagnostics) != 0 {
		t.Fatalf("default validation changed: %+v", result)
	}

	options := StrictXML
	result := options.Bytes(dzce.KindTypes, "custom.xml", data)
	want := []struct {
		code diagnostic.Code
		text string
	}{
		{diagnostic.ValidateUnknownXMLAttribute, "m:extra"},
		{diagnostic.ValidateUnknownXMLAttribute, "units"},
		{diagnostic.ValidateUnknownXMLElement, "other"},
		{diagnostic.ValidateUnknownXMLElement, "extension"},
		{diagnostic.ValidateUnexpectedXMLText, "¨"},
		{diagnostic.ValidateUnexpectedXMLText, "stray"},
	}

	if result.Status != Invalid ||
		result.ErrorCount != len(want) ||
		len(result.Diagnostics) != len(want) {
		t.Fatalf("unexpected result: %+v", result)
	}

	for i, expected := range want {
		d := &result.Diagnostics[i]
		if d.Code != expected.code || d.Start.File != "custom.xml" ||
			input[d.Start.Offset:d.End.Offset] != expected.text {
			t.Errorf("want %v, got %+v", expected, d)
		}
	}
}

// TestStrictXMLCompatibility keeps existing rules and other formats unchanged.
func TestStrictXMLCompatibility(t *testing.T) {
	t.Parallel()

	options := StrictXML

	for _, tc := range []struct {
		path string
		data string
	}{
		{"types.xml", `<types><Type/><type Name="A"><Nominal>1</Nominal></type></types>`},
		{"types.xml", `<types><type name="A"><nominal><![CDATA[2]]></nominal></type></types>`},
		{"types.xml", `<types><type name="A" name="B"/></types>`},
		{"custom.xml", `<unknown><child/></unknown>`},
		{"cfggameplay.json", `{"extra":true}`},
	} {
		data := []byte(tc.data)
		want := Default.Bytes(dzce.KindUnknown, tc.path, data)
		got := options.Bytes(dzce.KindUnknown, tc.path, data)

		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %+v, want %+v", tc.data, got, want)
		}
	}
}

// TestStrictXMLFiles checks both file entry points and read failures.
func TestStrictXMLFiles(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "types.xml")
	options := StrictXML

	if _, err := options.File(dzce.KindUnknown, path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing file: %v", err)
	}

	data := []byte(`<types><typo/></types>`)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}

	want := options.Bytes(dzce.KindUnknown, path, data)
	if want.ErrorCount != 1 {
		t.Fatalf("expected one unknown element: %+v", want)
	}

	if got, err := options.File(dzce.KindUnknown, path); err != nil ||
		!reflect.DeepEqual(got, want) {
		t.Fatalf("auto: %+v, %v", got, err)
	}

	if got, err := options.File(
		dzce.KindTypes, path,
	); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("explicit: %+v, %v", got, err)
	}
}

// TestStrictXMLNumbers leaves required and malformed values to existing diagnostics.
func TestStrictXMLNumbers(t *testing.T) {
	t.Parallel()

	opt := StrictXML
	for _, tc := range []struct {
		kind  dzce.Kind
		input string
		code  diagnostic.Code
	}{
		{
			kind:  dzce.KindTypes,
			input: `<types><type name="A"><min/></type></types>`,
			code:  diagnostic.ValidateEmptyXMLNumber,
		},
		{
			kind:  dzce.KindTypes,
			input: `<types><type name="A"><min> </min></type></types>`,
			code:  diagnostic.ParseInvalidXML,
		},
		{
			kind:  dzce.KindGlobals,
			input: `<variables><var name="X" type="" value="1"/></variables>`,
			code:  diagnostic.ValidateEmptyRequiredAttr,
		},
	} {
		got := opt.Bytes(tc.kind, "input.xml", []byte(tc.input))
		if len(got.Diagnostics) != 1 || got.Diagnostics[0].Code != tc.code {
			t.Errorf("%s: %+v", tc.input, got.Diagnostics)
		}
	}
}

// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/woozymasta/lintkit/lint"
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
	if result := ValidateContent(
		"types.xml", data,
	); result.Status != AnalysisStatusOK || len(result.Diagnostics) != 0 {
		t.Fatalf("default validation changed: %+v", result)
	}

	options := ValidationOptions{StrictXML: true}
	result := options.ValidateContentAs(KindTypes, "custom.xml", data)
	want := []struct {
		code lint.Code
		text string
	}{
		{CodeValidateUnknownXMLAttribute, "m:extra"},
		{CodeValidateUnknownXMLAttribute, "units"},
		{CodeValidateUnknownXMLElement, "other"},
		{CodeValidateUnknownXMLElement, "extension"},
		{CodeValidateUnexpectedXMLText, "¨"},
		{CodeValidateUnexpectedXMLText, "stray"},
	}

	if result.Status != AnalysisStatusInvalid ||
		result.ErrorCount != len(want) ||
		len(result.Diagnostics) != len(want) {
		t.Fatalf("unexpected result: %+v", result)
	}

	for i, expected := range want {
		d := &result.Diagnostics[i]
		if d.Code != codeToken(expected.code) || d.Start.File != "custom.xml" ||
			input[d.Start.Offset:d.End.Offset] != expected.text {
			t.Errorf("want %v, got %+v", expected, d)
		}
	}
}

// TestStrictXMLCompatibility keeps existing rules and other formats unchanged.
func TestStrictXMLCompatibility(t *testing.T) {
	t.Parallel()

	options := ValidationOptions{StrictXML: true}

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
		want := ValidateContent(tc.path, data)
		got := options.ValidateContent(tc.path, data)

		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %+v, want %+v", tc.data, got, want)
		}
	}
}

// TestStrictXMLFiles checks both file entry points and read failures.
func TestStrictXMLFiles(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "types.xml")
	options := ValidationOptions{StrictXML: true}

	if _, err := options.ValidateFile(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing file: %v", err)
	}

	data := []byte(`<types><typo/></types>`)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}

	want := options.ValidateContent(path, data)
	if want.ErrorCount != 1 {
		t.Fatalf("expected one unknown element: %+v", want)
	}

	if got, err := options.ValidateFile(path); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("auto: %+v, %v", got, err)
	}

	if got, err := options.ValidateFileAs(
		KindTypes, path,
	); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("explicit: %+v, %v", got, err)
	}
}

// TestStrictXMLCardinality checks scalar, container and attribute locations in included XML.
func TestStrictXMLCardinality(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	core := filepath.Join(dir, "core.xml")
	writeTestFile(t, core, `<economycore><ce><file name="a.xml" type="types"/></ce></economycore>`)

	const input = `<types><type name="A">
    <nominal>1</nominal><nominal><!-- missing --></nominal>
    <flags crafted=""/><flags crafted="0"/>
    <usage name="A"/><usage name="B"/>
</type><type name="B"><nominal>0</nominal></type></types>`

	writeTestFile(t, filepath.Join(dir, "a.xml"), input)

	options := ValidationOptions{StrictXML: true}
	ds := options.AnalyzeLintEconomyCoreTree(core)

	if len(ds) != 4 {
		t.Fatal(ds)
	}

	checkTreeRange(t, &ds[0], CodeValidateEmptyXMLNumber, "a.xml", "<nominal>")
	checkTreeRange(t, &ds[1], CodeValidateDuplicateXMLElement, "a.xml", "nominal")
	checkTreeRange(t, &ds[2], CodeValidateEmptyXMLNumber, "a.xml", "crafted")
	checkTreeRange(t, &ds[3], CodeValidateDuplicateXMLElement, "a.xml", "flags")

	if got := AnalyzeLintEconomyCoreTree(core); len(got) != 0 {
		t.Fatal(got)
	}
}

// TestStrictXMLNumbers leaves required and malformed values to existing diagnostics.
func TestStrictXMLNumbers(t *testing.T) {
	t.Parallel()

	opt := ValidationOptions{StrictXML: true}
	for _, tc := range []struct {
		kind  Kind
		input string
		code  lint.Code
	}{
		{
			kind:  KindTypes,
			input: `<types><type name="A"><min/></type></types>`,
			code:  CodeValidateEmptyXMLNumber,
		},
		{
			kind:  KindTypes,
			input: `<types><type name="A"><min> </min></type></types>`,
			code:  CodeParseInvalidXML,
		},
		{
			kind:  KindGlobals,
			input: `<variables><var name="X" type="" value="1"/></variables>`,
			code:  CodeValidateEmptyRequiredAttr,
		},
	} {
		got := opt.ValidateContentAs(tc.kind, "input.xml", []byte(tc.input))
		if len(got.Diagnostics) != 1 || got.Diagnostics[0].Code != codeToken(tc.code) {
			t.Errorf("%s: %+v", tc.input, got.Diagnostics)
		}
	}
}

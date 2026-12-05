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

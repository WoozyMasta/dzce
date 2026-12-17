// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package validate

import (
	"strings"
	"testing"

	"github.com/woozymasta/dzce"
	"github.com/woozymasta/dzce/diagnostic"
)

// TestJSONSourceOrder checks byte columns, nested arrays, repeated keys and case folding.
func TestJSONSourceOrder(t *testing.T) {
	t.Parallel()

	const data = "{\r\n" + `"Objects":[{},{"name":"ёлка","YPR":[5],"pos":[0,0,0],"p\u006fs":[1,2]}]}`

	result := Default.Bytes(dzce.KindObjectSpawner, "custom.json", []byte(data))

	if len(result.Diagnostics) != 2 {
		t.Fatalf("unexpected diagnostics: %+v", result.Diagnostics)
	}

	for i, value := range []string{"[5]", "[1,2]"} {
		d := &result.Diagnostics[i]
		start := strings.Index(data, value)
		field := []string{"ypr", "pos"}[i]

		if !strings.HasPrefix(d.Message, "$.Objects[1]."+field+": ") ||
			d.Start.File != "custom.json" || d.End.File != d.Start.File ||
			d.Start.Offset != start || d.End.Offset != start+len(value) ||
			d.Start.Line != 2 ||
			d.Start.Column != start-2 ||
			d.End.Line != 2 ||
			d.End.Column != d.Start.Column+len(value) {
			t.Errorf("unexpected location for %s: %+v", value, d)
		}
	}
}

// TestXMLSourceOrder checks that record findings interleave with structural diagnostics.
func TestXMLSourceOrder(t *testing.T) {
	t.Parallel()

	const (
		first  = `<type name="A">`
		second = `<type name="A"/>`
		third  = `<type/>`
		data   = "<types>\n" + first + "<nominal>-1</nominal></type>\n" + second + "\n" + third + "</types>"
	)

	codes := []diagnostic.Code{
		diagnostic.TypesNominalNegative,
		diagnostic.TypesDuplicateName,
		diagnostic.ValidateMissingRequiredAttr,
	}

	result := Default.Bytes(dzce.KindUnknown, "types.xml", []byte(data))

	if len(result.Diagnostics) != len(codes) {
		t.Fatalf("unexpected diagnostics: %+v", result.Diagnostics)
	}

	for i, tag := range []string{"-1", "A", third} {
		d := &result.Diagnostics[i]
		start := strings.LastIndex(data, tag)
		column := start - strings.LastIndexByte(data[:start], '\n')

		if d.Code != codes[i] ||
			d.Start.Line != i+2 ||
			d.Start.Column != column ||
			d.Start.Offset != start ||
			d.End.Offset != start+len(tag) {
			t.Errorf("unexpected diagnostic for %s: %+v", tag, d)
		}
	}
}

// TestXMLSourceTies preserves rule order for missing attributes on the same tag.
func TestXMLSourceTies(t *testing.T) {
	t.Parallel()

	const data = "<variables><var/></variables>"

	result := Default.Bytes(dzce.KindGlobals, "globals.xml", []byte(data))
	if len(result.Diagnostics) < 3 {
		t.Fatal(result.Diagnostics)
	}

	for i, field := range []string{"@name", "@type", "@value"} {
		d := &result.Diagnostics[i]
		if !strings.HasSuffix(d.Message, field) ||
			data[d.Start.Offset:d.End.Offset] != "<var/>" {
			t.Errorf("expected %s on <var/>, got %+v", field, d)
		}
	}
}

// TestXMLSourceChildren orders missing attributes before scalar children.
func TestXMLSourceChildren(t *testing.T) {
	t.Parallel()

	const data = "<types><type><nominal>-1</nominal><min>-2</min></type></types>"

	want := []diagnostic.Code{
		diagnostic.ValidateMissingRequiredAttr,
		diagnostic.TypesNominalNegative,
		diagnostic.ValidateInvalidIntRange,
	}
	result := Default.Bytes(dzce.KindUnknown, "types.xml", []byte(data))

	if len(result.Diagnostics) != len(want) {
		t.Fatalf("unexpected diagnostics: %+v", result.Diagnostics)
	}

	for i, code := range want {
		d := &result.Diagnostics[i]
		fragment := []string{"<type>", "-1", "-2"}[i]

		if d.Code != code || data[d.Start.Offset:d.End.Offset] != fragment {
			t.Errorf(
				"diagnostic %d: want %s on %q, got %+v",
				i, diagnostic.Token(code), fragment, d,
			)
		}
	}
}

// TestXMLDecodeValue checks typed conversion errors after a successful structure check.
func TestXMLDecodeValue(t *testing.T) {
	t.Parallel()

	const prefix = `<types><type name="A"><nominal>bad</nominal>`

	result := Default.Bytes(dzce.KindUnknown, "types.xml", []byte(prefix+"</type></types>"))

	if len(result.Diagnostics) != 1 ||
		result.Diagnostics[0].Start.Offset != strings.Index(prefix, "bad") ||
		result.Diagnostics[0].End.Offset != strings.Index(prefix, "</nominal>") {
		t.Fatalf("unexpected decoder value range: %+v", result.Diagnostics)
	}
}

// TestParseSourceRanges checks syntax errors, type mismatches and end-of-input cursors.
func TestParseSourceRanges(t *testing.T) {
	t.Parallel()

	tests := []struct {
		path     string
		data     string
		fragment string
	}{
		{path: "types.xml", data: "<types>\n</wrong>", fragment: "</wrong>"},
		{path: "types.xml", data: "<types>\n", fragment: ""},
		{path: "types.xml", data: `<types><type name="a" name="b"/></types>`, fragment: "name"},
		{path: "other.xml", data: "\n<custom/>", fragment: "<custom/>"},
		{path: "cfggameplay.json", data: "{\n!", fragment: "!"},
		{path: "cfggameplay.json", data: " null ", fragment: "null"},
		{path: "cfggameplay.json", data: `{"version":"bad"}`, fragment: `"bad"`},
		{path: "cfggameplay.json", data: `{"version":{"foo":1}}`, fragment: `{"foo":1}`},
	}

	for _, test := range tests {
		result := Default.Bytes(dzce.KindUnknown, test.path, []byte(test.data))
		if len(result.Diagnostics) != 1 {
			t.Fatalf("%s: unexpected diagnostics: %+v", test.data, result.Diagnostics)
		}

		d := &result.Diagnostics[0]
		start := strings.LastIndex(test.data, test.fragment)

		if d.Start.Line == 0 ||
			d.Start.Offset != start ||
			d.End.Offset != start+len(test.fragment) {
			t.Errorf(
				"%s: want range for %q, got %+v",
				test.data, test.fragment, d,
			)
		}
	}
}

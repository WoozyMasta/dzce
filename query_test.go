// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// TestXMLCursor checks unfinished tokens without turning incomplete input into editable XML.
func TestXMLCursor(t *testing.T) {
	t.Parallel()

	const (
		nominal = `<types><type name="A"><nominal>1</nominal></type></types>`
		usage   = `<types><type name="A"><usage name="Town"/></type></types>`
		nested  = `<types><type/><type name="Б"><usage name='X'/><usage name='Тест'/></type></types>`
		flags   = `<types><type><flags crafted="0"/></type></types>`
		markup  = `<types><!-- <type/> --><?ignored x?><type name="A>B"><min>12</min></type></types>`
	)

	// Keep XML literals complete and pass only the bytes through the caret.
	through := func(input, token string) string {
		t.Helper()

		i := strings.Index(input, token)
		if i < 0 {
			t.Fatalf("missing caret token %q in %s", token, input)
		}

		return input[:i+len(token)]
	}

	for _, tc := range []struct{ input, part, pointer, text, choice string }{
		{"<typ", "element", "", "typ", "types"},
		{"<types><ty", "element", "", "ty", "type"},
		{through(nominal, "<nom"), "element", "/type/0", "nom", "nominal"},
		{through(usage, "usage na"), "attribute", "/type/0/usage/0", "na", "name"},
		{through(usage, "Tow"), "value", "/type/0/usage/0/name", "Tow", ""},
		{through(nested, "Т"), "value", "/type/1/usage/1/name", "Т", ""},
		{through(flags, `crafted="`), "value", "/type/0/flags/crafted", "", "1"},
		{through(markup, "12"), "value", "/type/0/min", "12", ""},
		{"<types><type><flags crafted='1' de", "attribute", "/type/0/flags", "de", "deloot"},
		{"<types><type><min>0</min><", "element", "/type/0", "", "nominal"},
	} {
		got, ok := KindTypes.XMLCursor([]byte(tc.input))
		if !ok ||
			got.Pointer != tc.pointer ||
			got.Part != tc.part ||
			tc.input[got.Span.Start:got.Span.End] != tc.text ||
			tc.choice != "" && !slices.Contains(got.Candidates, tc.choice) {
			t.Errorf("%s: %+v, %v", tc.input, got, ok)
		}

		if strings.Contains(tc.input, "</min>") && slices.Contains(got.Candidates, "min") {
			t.Error("suggested repeated singular field")
		}
	}

	for _, raw := range []string{
		"<types><!-- <ty", "<types><![CDATA[<ty", "<types><?test <ty",
		"<!DOCTYPE types [<ty", "<types></ty", "<types><x><ty", "<events><ty",
		"<types><type></wrong><ty", "<types/><ty", "<types><type name='X<ty",
	} {
		if got, ok := KindTypes.XMLCursor([]byte(raw)); ok {
			t.Errorf("%s: unexpected context %+v", raw, got)
		}
	}
}

// TestJSONCursor uses caret positions in complete snippets to exercise unfinished tokens.
func TestJSONCursor(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct{ input, part, pointer, text, choice string }{
		{
			input:   `{"Wor|ldsData":{}}`,
			part:    "key",
			pointer: "",
			text:    "Wor",
			choice:  "WorldsData",
		},
		{
			input:   `{"version":123, |}`,
			part:    "key",
			pointer: "",
			text:    "",
			choice:  "WorldsData",
		},
		{
			input:   `{"version":12|3}`,
			part:    "value",
			pointer: "/version",
			text:    "12",
			choice:  "",
		},
		{
			input:   `{"WorldsData":{"objectSpawnersArr":["a","Б|в"]}}`,
			part:    "value",
			pointer: "/WorldsData/objectSpawnersArr/1",
			text:    "Б",
			choice:  "",
		},
		{
			input:   `{"WorldsData":{"objectSpawnersArr":["a", |]}}`,
			part:    "value",
			pointer: "/WorldsData/objectSpawnersArr/1",
			text:    "",
			choice:  "",
		},
		{
			input:   `{"GeneralData":{"disableBaseDamage": |false}}`,
			part:    "value",
			pointer: "/GeneralData/disableBaseDamage",
			text:    "",
			choice:  "true",
		},
		{
			input:   `{"generaldata":{"disableBaseDamage":fa|lse}}`,
			part:    "value",
			pointer: "/GeneralData/disableBaseDamage",
			text:    "fa",
			choice:  "false",
		},
		{
			input:   `{"WorldsData":{"objectSpawnersArr":[],"light|ingConfig":1}}`,
			part:    "key",
			pointer: "/WorldsData",
			text:    "light",
			choice:  "lightingConfig",
		},
		{
			input:   `{"extra":[{"k":"\\"}],"W\u006fr|ldsData":{}}`,
			part:    "key",
			pointer: "",
			text:    `W\u006fr`,
			choice:  "WorldsData"},
	} {
		prefix, _, _ := strings.Cut(tc.input, "|")
		got, ok := KindGameplay.JSONCursor([]byte(prefix))

		if !ok || got.Pointer != tc.pointer || got.Part != tc.part ||
			prefix[got.Span.Start:got.Span.End] != tc.text ||
			tc.choice != "" && !slices.Contains(got.Candidates, tc.choice) ||
			slices.Contains(got.Candidates, "version") {
			t.Errorf("%s: %+v, %v", prefix, got, ok)
		}
	}

	for _, raw := range []string{"", "{}", `{"version"`, `{"version":1,,`, `{"unknown":{`, `{"a":1 "b"`} {
		if got, ok := KindGameplay.JSONCursor([]byte(raw)); ok {
			t.Errorf("%s: unexpected context %+v", raw, got)
		}
	}
}

// TestFieldBindings verifies the authored property behind every CE namespace entry.
func TestFieldBindings(t *testing.T) {
	t.Parallel()

	for k, fields := range bindings {
		for path, binding := range fields {
			pointer := strings.ReplaceAll(strings.ReplaceAll(path[1:], ".", "/"), "[]", "/0")
			field, ok := k.Field(pointer)

			if !ok || field.Binding != binding || field.Path != path {
				t.Errorf("%s %s: %+v", k, pointer, field)
			}
		}
	}

	const nested = "/type/0/cargo/1/item/0/cargo/0/item/2/name"

	f, ok := KindSpawnableTypes.Field(nested)

	if !ok ||
		f.Binding.Domain != "type" ||
		!f.Attribute ||
		f.XMLName != "name" ||
		f.Description == "" {
		t.Fatal(f)
	}

	for _, pointer := range []string{"", "type", "/type/01", "/type/-/name", "/type/0/wrong", "/type/0/~2"} {
		if _, ok := KindTypes.Field(pointer); ok {
			t.Error(pointer)
		}
	}
}

// TestDocumentQueries checks byte offsets, source spelling, duplicates and schema ownership.
func TestDocumentQueries(t *testing.T) {
	t.Parallel()

	const input = `<types><!-- <type > --><type name="Я &amp; B">
 <min>1</min><min>2</min><usage name='Town'/><flags crafted="0"/>
 </type></types>`

	raw := strings.ReplaceAll(input, "\n", "\r\n")

	doc, err := ParseDocument(KindTypes, "types.xml", []byte(raw))
	if err != nil {
		t.Fatal(err)
	}

	if _, ok := doc.Cursor(strings.Index(raw, "<type >") + 5); ok {
		t.Fatal("cursor inside comment")
	}

	if _, ok := doc.Span("/type/0/min"); ok {
		t.Fatal("duplicate field was unique")
	}

	if spans := doc.Spans("/type/0/min"); len(spans) != 2 ||
		raw[spans[1].Start:spans[1].End] != "<min>2</min>" {
		t.Fatal(spans)
	}

	for needle, pointer := range map[string]string{
		"Я":       "/type/0/name",
		"Town":    "/type/0/usage/0/name",
		"crafted": "/type/0/flags/crafted",
		"2":       "/type/0/min",
	} {
		got, ok := doc.Cursor(strings.Index(raw, needle))
		if !ok || got.Pointer != pointer {
			t.Errorf("%s: %+v", needle, got)
		}
	}

	closing, ok := doc.Cursor(strings.Index(raw, "</min>") + 2)
	if !ok || closing.Pointer != "/type/0/min" || raw[closing.Span.Start:closing.Span.End] != "min" {
		t.Fatal(closing)
	}

	symbols := doc.Symbols()
	if len(symbols) != 2 ||
		symbols[0].Name != "Я & B" ||
		!symbols[0].Binding.Definition ||
		symbols[1].Binding.Domain != "usage" ||
		symbols[1].Binding.Definition {
		t.Fatal(symbols)
	}

	cursor, ok := doc.Cursor(strings.Index(raw, `"0"`) + 1)
	if !ok || !slices.Equal(cursor.Candidates, []string{"0", "1"}) {
		t.Fatal(cursor)
	}

	field, ok := doc.Kind().Field(cursor.Pointer)
	if !ok || len(field.Enum) != 2 {
		t.Fatal(field)
	}

	field.Enum[0] = "wrong"
	if again, _ := doc.Kind().Field(cursor.Pointer); again.Enum[0] == "wrong" {
		t.Fatal("shared schema mutated")
	}
}

// TestSymbolContext excludes extensions and namespace declarations with familiar names.
func TestSymbolContext(t *testing.T) {
	t.Parallel()

	const input = `<events><event xmlns:name="urn:test" name="A">
  <secondary>B</secondary>
  <extension><secondary>C</secondary></extension>
</event></events>`

	doc, err := ParseDocument(KindEvents, "", []byte(input))
	if err != nil {
		t.Fatal(err)
	}

	got := doc.Symbols()
	if len(got) != 2 || got[0].Name != "A" || got[1].Name != "B" || got[1].Pointer != "/event/0/secondary" {
		t.Fatal(got)
	}

	if _, ok := doc.Cursor(strings.Index(input, "urn:test")); ok {
		t.Fatal("namespace declaration identified as a field")
	}
}

// TestJSONQueries retains raw key positions and duplicate occurrences.
func TestJSONQueries(t *testing.T) {
	t.Parallel()

	const data = `{
  "version": 123,
  "version": 456,
  "WorldsData": {
    "objectSpawnersArr": ["a.json"]
  },
  "GeneralData": {
    "disableBaseDamage": false
  }
}`

	doc, err := ParseDocument(KindGameplay, "", []byte(data))
	if err != nil {
		t.Fatal(err)
	}

	if len(doc.Spans("/version")) != 2 {
		t.Fatal(doc.Spans("/version"))
	}

	cursor, ok := doc.Cursor(strings.Index(data, "false"))
	if !ok ||
		cursor.Pointer != "/GeneralData/disableBaseDamage" ||
		!slices.Contains(cursor.Candidates, "true") {
		t.Fatal(cursor)
	}

	cursor, ok = doc.Cursor(strings.Index(data, "objectSpawnersArr"))
	if !ok ||
		cursor.Part != "key" ||
		cursor.Pointer != "/WorldsData/objectSpawnersArr" {
		t.Fatal(cursor)
	}

	symbols := doc.Symbols()
	if len(symbols) != 1 ||
		symbols[0].Name != "a.json" ||
		symbols[0].Pointer != "/WorldsData/objectSpawnersArr/0" {
		t.Fatal(symbols)
	}
}

// TestFindingPointers verifies field identity independently of message formatting.
func TestFindingPointers(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		kind           Kind
		input, pointer string
	}{
		{
			kind:    KindTypes,
			input:   `<types><type/></types>`,
			pointer: "/type/0/name",
		},
		{
			kind: KindTypes,
			input: `<types><type name="A">
  <flags crafted="3" count_in_map="0" count_in_cargo="0"
         count_in_hoarder="0" count_in_player="0" deloot="0"/>
</type></types>`,
			pointer: "/type/0/flags/crafted",
		},
		{
			kind:    KindGameplay,
			input:   `{"WorldsData":{"environmentMinTemps":[1]}}`,
			pointer: "/WorldsData/environmentMinTemps",
		},
		{
			kind:    KindGameplay,
			input:   `{"a/b~":1}`,
			pointer: "/a~1b~0",
		},
		{
			kind:    KindGameplay,
			input:   `{"version":"bad"}`,
			pointer: "/version",
		},
		{
			kind:    KindBunkerBroadcast,
			input:   `{"schedulerSettings":{"periods":[{"startTime":"2460"}]}}`,
			pointer: "/schedulerSettings/periods/0/startTime",
		},
	} {
		result := Strict.Validate(tc.kind, "example", []byte(tc.input))
		if len(result.Diagnostics) != 1 || result.Diagnostics[0].Pointer != tc.pointer {
			t.Errorf("%s: %+v", tc.input, result)
		}
	}
}

// FuzzCursorPrefix checks the replacement bounds returned for unfinished tokens.
func FuzzCursorPrefix(f *testing.F) {
	f.Fuzz(func(t *testing.T, data []byte) {
		for _, query := range []func([]byte) (Cursor, bool){KindTypes.XMLCursor, KindGameplay.JSONCursor} {
			if c, ok := query(data); ok && (c.Span.Start < 0 || c.Span.Start > c.Span.End || c.Span.End != len(data)) {
				t.Fatalf("invalid cursor %+v for %d bytes", c, len(data))
			}
		}
	})
}

// BenchmarkXMLCursor measures completion at the end of a large catalog.
func BenchmarkXMLCursor(b *testing.B) {
	record := `<type name="A"><nominal>1</nominal><usage name="Town"/></type>`
	prefix := []byte("<types>" + strings.Repeat(record, 16384) + "<type><us")

	b.ReportAllocs()
	b.SetBytes(int64(len(prefix)))

	for b.Loop() {
		if c, ok := KindTypes.XMLCursor(prefix); !ok || c.Pointer != "/type/16384" {
			b.Fatal(c)
		}
	}
}

// BenchmarkDocumentCursor isolates repeated byte queries from parsing and validation.
func BenchmarkDocumentCursor(b *testing.B) {
	data := []byte("<types>")
	for i := range 2048 {
		data = fmt.Appendf(data, `<type name="item%d"><nominal>1</nominal></type>`, i)
	}

	offset := len(data) - len("1</nominal></type>")
	data = append(data, "</types>"...)

	doc, err := ParseDocument(KindTypes, "", data)
	if err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()

	for b.Loop() {
		if _, ok := doc.Cursor(offset); !ok {
			b.Fatal("missing cursor")
		}
	}
}

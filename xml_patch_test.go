// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"bytes"
	"errors"
	"reflect"
	"strings"
	"testing"
)

// TestPatchXML preserves all bytes outside the selected values in an unordered batch.
func TestPatchXML(t *testing.T) {
	t.Parallel()

	const (
		head = "\uFEFF<?xml version='1.0'?>\r\n<types>\r\n" +
			`  <type name="A"><nominal>9</nominal></type><!-- keep &#65; -->` + "\r\n" +
			`  <extension><type name="A"/></extension>` + "\r\n"
		tail  = "\r\n</types>\r\n"
		input = head + `  <type name = 'A' mod="&#65;"><nominal>  10  </nominal>` +
			`<flags crafted='0' count_in_map = "1" /></type>` + tail
		want = head + `  <type name = 'B &amp; C' mod="&#65;"><nominal>  7  </nominal>` +
			`<flags crafted='0' count_in_map = "0" /></type>` + tail
	)

	data := []byte(input)
	got, err := patchDocument(KindTypes, data,
		Edit{Path: "/type/1/flags/count_in_map", Value: quoted("0")},
		Edit{Path: "/type/1/name", Value: quoted("B & C")},
		Edit{Path: "/type/1/nominal", Value: quoted("7")},
	)

	if err != nil || string(got) != want {
		t.Fatalf("patch: %v\ngot  %q\nwant %q", err, got, want)
	}

	got[0] = 0

	if string(data) != input {
		t.Fatal("patch mutated or aliased the original input")
	}
}

// TestPatchXMLContexts checks escaping, recursion and typed repairs.
func TestPatchXMLContexts(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		kind  Kind
		input string
		path  string
		value string
		want  string
	}{
		{
			kind:  KindMessages,
			input: `<messages><message><text><!--info--><![CDATA[old]]></text></message></messages>`,
			path:  "/message/0/text",
			value: "<текст> & more",
			want:  `<messages><message><text><!--info--><![CDATA[<текст> & more]]></text></message></messages>`,
		},
		{
			kind:  KindMessages,
			input: `<messages><message><text>old</text></message></messages>`,
			path:  "/message/0/text",
			value: "<b> & &#65;",
			want:  `<messages><message><text>&lt;b&gt; &amp; &amp;#65;</text></message></messages>`,
		},
		{
			kind:  KindTypes,
			input: `<types><type name=''/></types>`,
			path:  "/type/0/name",
			value: `a'"<&`,
			want:  `<types><type name='a&#39;&#34;&lt;&amp;'/></types>`,
		},
		{
			kind:  KindSpawnableTypes,
			input: `<spawnabletypes><type><cargo><item><cargo><item/><item chance=".5"/></cargo></item></cargo></type></spawnabletypes>`,
			path:  "/type/0/cargo/0/item/0/cargo/0/item/1/chance",
			value: "0.75",
			want:  `<spawnabletypes><type><cargo><item><cargo><item/><item chance="0.75"/></cargo></item></cargo></type></spawnabletypes>`,
		},
		{
			kind:  KindWeather,
			input: `<weather enable="bad" reset="0"/>`,
			path:  "/enable",
			value: "yes",
			want:  `<weather enable="yes" reset="0"/>`,
		},
		{
			kind:  KindTypes,
			input: `<types><type name="X"><nominal>bad</nominal></type></types>`,
			path:  "/type/0/nominal",
			value: "-1",
			want:  `<types><type name="X"><nominal>-1</nominal></type></types>`,
		},
	} {
		got, err := patchDocument(tc.kind, []byte(tc.input), Edit{Path: tc.path, Value: quoted(tc.value)})
		if err != nil || string(got) != tc.want {
			t.Errorf("%s: got %s, %v, want %s", tc.path, got, err, tc.want)
		}
	}
}

// TestXMLPointerTags checks escaped JSON names independent of XML spelling.
func TestXMLPointerTags(t *testing.T) {
	t.Parallel()

	type record struct {
		Label string `json:"a/b~c" xml:"label,attr"`
	}

	src := validationSource{data: []byte(`<record label="old"/>`)}
	if _, err := src.checkXMLDocument(
		"",
		describeXML(reflect.TypeFor[record](), make(map[reflect.Type]*xmlElement)),
	); err != nil {
		t.Fatal(err)
	}

	changes, err := planXMLEdits(src.xmlRoot(), []Edit{{Path: "/a~1b~0c", Value: quoted("new")}})
	if err != nil ||
		len(changes) != 1 ||
		string(src.data[changes[0].span.start:changes[0].span.end]) != "old" {
		t.Fatalf("unexpected target: %+v, %v", changes, err)
	}
}

// TestPatchXMLPaths rejects malformed pointers and incomplete or absent targets.
func TestPatchXMLPaths(t *testing.T) {
	t.Parallel()

	data := []byte(`<types><type name="A"><nominal>1</nominal><extension>2</extension></type></types>`)
	for _, path := range []string{
		"", "/", "type/0/name", "/types/type/0/name", "/type", "/type/0", "/type/0/name/",
		"/type/0/nominal/0", "/type/0/@name", "/type/0/Name", "/type/0/extension", "/type/0/min",
		"/type/-/name", "/type/-1/name", "/type/+0/name", "/type/00/name", "/type//name",
		"/type/1/name", "/type/99999999999999999999999/name", "/type/0/~2", "/type/0/~1name",
	} {
		got, err := patchDocument(KindTypes, data, Edit{Path: path, Value: quoted("2")})
		if got != nil || !errors.Is(err, ErrPatchPath) {
			t.Errorf("%q: got %s, %v", path, got, err)
		}
	}
}

// TestPatchXMLAtomic rejects ambiguous targets and invalid values without partial output.
func TestPatchXMLAtomic(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		body  string
		path  string
		value string
		want  error
	}{
		{body: `<nominal>1</nominal><nominal>2</nominal>`, path: "nominal", value: "3", want: ErrPatchConflict},
		{body: `<flags crafted="0"/><flags crafted="1"/>`, path: "flags/crafted", value: "1", want: ErrPatchConflict},
		{body: `<flags crafted="0" x:crafted="1"/>`, path: "flags/crafted", value: "1", want: ErrPatchConflict},
		{body: `<nominal>1<!--split-->2</nominal>`, path: "nominal", value: "4", want: ErrPatchConflict},
		{body: `<nominal>1<unknown/></nominal>`, path: "nominal", value: "3", want: ErrPatchConflict},
		{body: `<nominal><!--keep--></nominal>`, path: "nominal", value: "3", want: ErrPatchConflict},
		{body: `<flags/>`, path: "flags/crafted", value: "1", want: ErrPatchPath},
		{body: `<nominal>1</nominal>`, path: "nominal", value: "abc", want: ErrPatchValue},
		{body: `<nominal>1</nominal>`, path: "nominal", value: "", want: ErrPatchValue},
		{body: `<nominal>1</nominal>`, path: "nominal", value: "2\x00", want: ErrPatchValue},
		{body: `<nominal>1</nominal>`, path: "nominal", value: "\xff", want: ErrPatchValue},
		{body: `<nominal><![CDATA[1]]></nominal>`, path: "nominal", value: "2]]>", want: ErrPatchValue},
		{body: `<nominal><![CDATA[1]]></nominal>`, path: "nominal", value: "2\r", want: ErrPatchValue},
		{body: "", path: "name", value: "duplicate", want: ErrPatchConflict},
	} {
		input := `<types><type name="">` + tc.body + `</type></types>`
		data := []byte(input)
		got, err := patchDocument(KindTypes, data,
			Edit{Path: "/type/0/name", Value: quoted("changed")},
			Edit{Path: "/type/0/" + tc.path, Value: quoted(tc.value)},
		)

		if got != nil || !errors.Is(err, tc.want) || string(data) != input {
			t.Errorf("%s (%q): got %q, %v, want %v", tc.body, tc.value, got, err, tc.want)
		}
	}
}

// TestPatchXMLDocument checks kind selection and full-document parsing even without edits.
func TestPatchXMLDocument(t *testing.T) {
	t.Parallel()

	for _, kind := range []Kind{KindUnknown, KindAreaFlagsMap} {
		if _, err := patchDocument(kind, []byte("<types/>")); !errors.Is(err, ErrUnsupportedKind) {
			t.Errorf("%s: %v", kind, err)
		}
	}

	for _, input := range []string{"", "<types>", "<events/>", "<types/><types/>", `<types x="1" x="2"/>`} {
		if got, err := patchDocument(KindTypes, []byte(input)); err == nil || got != nil {
			t.Errorf("%q: got %q, %v", input, got, err)
		}
	}

	data := []byte("<types/>")
	got, err := patchDocument(KindTypes, data)

	if err != nil || !bytes.Equal(data, got) || &data[0] == &got[0] {
		t.Fatalf("empty patch: %s, %v", got, err)
	}

	_, err = patchDocument(KindWeather, []byte(`<weather enable="1"/>`), Edit{Path: "/enable", Value: quoted("bad")})
	if !errors.Is(err, ErrPatchValue) || !strings.Contains(err.Error(), "bad") {
		t.Fatalf("expected invalid toggle, got %v", err)
	}
}

// TestPatchEmptyScalar fills empty leaves without replacing attributes or namespace prefixes.
func TestPatchEmptyScalar(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct{ input, want string }{
		{input: `<nominal/>`, want: `<nominal>3</nominal>`},
		{input: `<x:nominal note='x' />`, want: `<x:nominal note='x'>3</x:nominal>`},
		{input: `<nominal></nominal>`, want: `<nominal>3</nominal>`},
		{input: `<nominal>  </nominal>`, want: `<nominal>3</nominal>`},
		{input: `<nominal><![CDATA[]]></nominal>`, want: `<nominal><![CDATA[3]]></nominal>`},
	} {
		const (
			before = `<types xmlns:x="urn:x"><type name="A">`
			after  = `</type></types>`
		)

		got, err := patchDocument(
			KindTypes,
			[]byte(before+tc.input+after),
			Edit{Path: "/type/0/nominal", Value: quoted("3")},
		)

		if err != nil || string(got) != before+tc.want+after {
			t.Errorf("%s: got %s, %v", tc.input, got, err)
		}
	}
}

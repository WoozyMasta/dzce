// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"bytes"
	"slices"
	"strings"
	"testing"
)

// TestXMLValueLocations checks raw half-open spans including repeated fields,
// escaped names, UTF-8 byte columns and typed attribute conversions.
func TestXMLValueLocations(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		kind Kind
		data string
		want []string
	}{
		{
			kind: KindTypes,
			data: "\uFEFF<?xml version='1.0'?>\r\n" + `<types><type name='ёж'>` +
				`<nominal>1</nominal><nominal>  -12  </nominal></type></types>`,
			want: []string{"-12"},
		},
		{
			kind: KindTypes,
			data: `<types><type name="A"><nominal><!--note--><![CDATA[-3]]></nominal><min>&#45;2</min></type></types>`,
			want: []string{"-3", "&#45;2"},
		},
		{
			kind: KindTypes,
			data: `<types><type name="A"><nominal>-<!--note-->1</nominal></type></types>`,
			want: []string{"<nominal>"},
		},
		{
			kind: KindTypes,
			data: `<types><type name="A"><flags crafted='2'/><flags deloot="3"/></type></types>`,
			want: []string{"2", `<flags deloot="3"/>`, "3"},
		},
		{
			kind: KindTypes,
			data: `<types><extension><type name="A"/></extension><type name="A"/><type name='&#65;'/></types>`,
			want: []string{"&#65;"},
		},
		{
			kind: KindTypes,
			data: `<types><type name="x" Name = 'y'><Nominal>1</Nominal></type></types>`,
			want: []string{"Name", "Nominal"},
		},
		{
			kind: KindTypes,
			data: `<types><type name='   '/></types>`,
			want: []string{"   "},
		},
		{
			kind: KindMessages,
			data: `<messages><message><shutdown>2</shutdown><deadline>-4</deadline></message></messages>`,
			want: []string{"2", "-4"},
		},
		{
			kind: KindEvents,
			data: `<events><event name="A"><flags deletable='2'/><active>4</active></event></events>`,
			want: []string{"2", "4"},
		},
		{
			kind: KindGlobals,
			data: `<variables><var name='ёж' type="0" value = 'not &amp; int'/></variables>`,
			want: []string{"not &amp; int"},
		},
		{
			kind: KindGlobals,
			data: `<variables><var name="bad" value="bad" type = 'b&#97;d'/></variables>`,
			want: []string{"b&#97;d"},
		},
		{
			kind: KindWeather,
			data: `<weather reset='yes' enable = "invalid"/>`,
			want: []string{"invalid"},
		},
		{
			kind: KindEconomyCore,
			data: `<economycore><classes><rootclass name="a"/></classes>` +
				`<classes><rootclass name="b" act="oops"/></classes></economycore>`,
			want: []string{"oops"},
		},
		{
			kind: KindEconomyCore,
			data: `<economycore><defaults><default name="dyn_smin" value="22"/>` +
				`<default name="dyn_smax" value="11"/></defaults></economycore>`,
			want: []string{"22"},
		},
		{
			kind: KindSpawnableTypes,
			data: `<spawnabletypes><type name="A"><cargo><item name="B"><attachments chance="2">` +
				`<item name="C" chance="-1"><damage max="3"/></item></attachments></item></cargo></type></spawnabletypes>`,
			want: []string{"2", "-1", "3"},
		},
		{
			kind: KindRandomPresets,
			data: `<randompresets><cargo name="p"><item name="A">` +
				`<cargo><item name="B" chance="-3"/></cargo></item></cargo></randompresets>`,
			want: []string{"-3"},
		},
	} {
		result := ValidateContentAs(tc.kind, "fixture.xml", []byte(tc.data))
		if len(result.Diagnostics) != len(tc.want) {
			t.Errorf("%s: want %v, got %+v", tc.data, tc.want, result.Diagnostics)

			continue
		}

		for i, want := range tc.want {
			d := &result.Diagnostics[i]
			start, end := d.Start.Offset, d.End.Offset

			if start < 0 || end > len(tc.data) || end < start || tc.data[start:end] != want ||
				d.Start.File != "fixture.xml" || d.End.File != d.Start.File ||
				d.Start.Line != 1+strings.Count(tc.data[:start], "\n") ||
				d.Start.Column != start-strings.LastIndexByte(tc.data[:start], '\n') ||
				d.End.Column != end-strings.LastIndexByte(tc.data[:end], '\n') {
				t.Errorf("%s: want %q, got %+v", tc.data, want, d)
			}
		}
	}
}

// TestXMLIndex preserves source spelling and rejects ambiguous scalar targets.
func TestXMLIndex(t *testing.T) {
	t.Parallel()

	const input = `<r xmlns:m="urn:x"><m:x title = 'a > b &amp; c' m:empty=""/>` +
		`<x><![CDATA[ 1 < 2 ]]></x><x>1<!--split-->2</x><x>1<y/>2</x></r>`

	src := validationSource{data: []byte(input)}

	if _, err := src.checkXMLDocument("fixture.xml", nil); err != nil {
		t.Fatal(err)
	}

	nodes := slices.Collect(src.xmlRoot().children("x"))
	if len(nodes) != 4 {
		t.Fatal(len(nodes))
	}

	first := nodes[0]
	if first.node().end != first.node().open.end || input[first.name().start:first.name().end] != "m:x" {
		t.Fatal("incorrect self-closing element")
	}

	if value, ok := first.attribute("title"); !ok || input[value.start:value.end] != "a > b &amp; c" {
		t.Fatal(value)
	}

	if value, ok := first.attribute("empty"); !ok || value.start != value.end {
		t.Fatal(value)
	}

	if value, ok := nodes[1].scalar(); !ok || input[value.start:value.end] != " 1 < 2 " {
		t.Fatal(value)
	}

	for _, i := range []int{0, 2, 3} {
		if _, ok := nodes[i].scalar(); ok {
			t.Errorf("unexpected scalar at %d", i)
		}
	}

	if !bytes.Equal(src.data, []byte(input)) {
		t.Fatal("source mutated")
	}
}

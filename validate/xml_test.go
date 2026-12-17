// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package validate

import (
	"strings"
	"testing"

	"github.com/woozymasta/dzce"
)

// TestXMLValueLocations checks raw half-open spans including repeated fields,
// escaped names, UTF-8 byte columns and typed attribute conversions.
func TestXMLValueLocations(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		kind dzce.Kind
		data string
		want []string
	}{
		{
			kind: dzce.KindTypes,
			data: "\uFEFF<?xml version='1.0'?>\r\n" + `<types><type name='ёж'>` +
				`<nominal>1</nominal><nominal>  -12  </nominal></type></types>`,
			want: []string{"-12"},
		},
		{
			kind: dzce.KindTypes,
			data: `<types><type name="A"><nominal><!--note--><![CDATA[-3]]></nominal><min>&#45;2</min></type></types>`,
			want: []string{"-3", "&#45;2"},
		},
		{
			kind: dzce.KindTypes,
			data: `<types><type name="A"><nominal>-<!--note-->1</nominal></type></types>`,
			want: []string{"<nominal>"},
		},
		{
			kind: dzce.KindTypes,
			data: `<types><type name="A"><flags crafted='2'/><flags deloot="3"/></type></types>`,
			want: []string{"2", `<flags deloot="3"/>`, "3"},
		},
		{
			kind: dzce.KindTypes,
			data: `<types><extension><type name="A"/></extension><type name="A"/><type name='&#65;'/></types>`,
			want: []string{"&#65;"},
		},
		{
			kind: dzce.KindTypes,
			data: `<types><type name="x" Name = 'y'><Nominal>1</Nominal></type></types>`,
			want: []string{"Name", "Nominal"},
		},
		{
			kind: dzce.KindTypes,
			data: `<types><type name='   '/></types>`,
			want: []string{"   "},
		},
		{
			kind: dzce.KindMessages,
			data: `<messages><message><shutdown>2</shutdown><deadline>-4</deadline></message></messages>`,
			want: []string{"2", "-4"},
		},
		{
			kind: dzce.KindEvents,
			data: `<events><event name="A"><flags deletable='2'/><active>4</active></event></events>`,
			want: []string{"2", "4"},
		},
		{
			kind: dzce.KindGlobals,
			data: `<variables><var name='ёж' type="0" value = 'not &amp; int'/></variables>`,
			want: []string{"not &amp; int"},
		},
		{
			kind: dzce.KindGlobals,
			data: `<variables><var name="bad" value="bad" type = 'b&#97;d'/></variables>`,
			want: []string{"b&#97;d"},
		},
		{
			kind: dzce.KindWeather,
			data: `<weather reset='yes' enable = "invalid"/>`,
			want: []string{"invalid"},
		},
		{
			kind: dzce.KindEconomyCore,
			data: `<economycore><classes><rootclass name="a"/></classes>` +
				`<classes><rootclass name="b" act="oops"/></classes></economycore>`,
			want: []string{"oops"},
		},
		{
			kind: dzce.KindEconomyCore,
			data: `<economycore><defaults><default name="dyn_smin" value="22"/>` +
				`<default name="dyn_smax" value="11"/></defaults></economycore>`,
			want: []string{"22"},
		},
		{
			kind: dzce.KindSpawnableTypes,
			data: `<spawnabletypes><type name="A"><cargo><item name="B"><attachments chance="2">` +
				`<item name="C" chance="-1"><damage max="3"/></item></attachments></item></cargo></type></spawnabletypes>`,
			want: []string{"2", "-1", "3"},
		},
		{
			kind: dzce.KindRandomPresets,
			data: `<randompresets><cargo name="p"><item name="A">` +
				`<cargo><item name="B" chance="-3"/></cargo></item></cargo></randompresets>`,
			want: []string{"-3"},
		},
	} {
		result := Default.Bytes(tc.kind, "fixture.xml", []byte(tc.data))
		if len(result.Diagnostics) != len(tc.want) {
			t.Errorf("%s: want %v, got %+v", tc.data, tc.want, result.Diagnostics)

			continue
		}

		for i, want := range tc.want {
			d := &result.Diagnostics[i]
			start, end := d.Start.Offset, d.End.Offset

			if start < 0 ||
				end > len(tc.data) ||
				end < start ||
				tc.data[start:end] != want ||
				d.Start.File != "fixture.xml" ||
				d.End.File != d.Start.File ||
				d.Start.Line != 1+strings.Count(tc.data[:start], "\n") ||
				d.Start.Column != start-strings.LastIndexByte(tc.data[:start], '\n') ||
				d.End.Column != end-strings.LastIndexByte(tc.data[:end], '\n') {
				t.Errorf("%s: want %q, got %+v", tc.data, want, d)
			}
		}
	}
}

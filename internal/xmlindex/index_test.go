// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package xmlindex

import (
	"bytes"
	"encoding/json"
	"reflect"
	"slices"
	"testing"

	"github.com/woozymasta/dzce/internal/source"
)

// TestXMLIndex preserves source spelling and rejects ambiguous scalar targets.
func TestXMLIndex(t *testing.T) {
	t.Parallel()

	const input = `<r xmlns:m="urn:x"><m:x title = 'a > b &amp; c' m:empty=""/>` +
		`<x><![CDATA[ 1 < 2 ]]></x><x>1<!--split-->2</x><x>1<y/>2</x></r>`

	src := &Index{Buffer: source.New([]byte(input))}

	if _, err := src.scan("fixture.xml", nil); err != nil {
		t.Fatal(err)
	}

	nodes := slices.Collect(src.Root().Children("x"))
	if len(nodes) != 4 {
		t.Fatal(len(nodes))
	}

	first := nodes[0]
	if first.node().End != first.node().open.End ||
		input[first.name().Start:first.name().End] != "m:x" {
		t.Fatal("incorrect self-closing element")
	}

	if value, ok := first.attribute("title"); !ok ||
		input[value.Start:value.End] != "a > b &amp; c" {
		t.Fatal(value)
	}

	if value, ok := first.attribute("empty"); !ok ||
		value.Start != value.End {
		t.Fatal(value)
	}

	if value, ok := nodes[1].scalar(); !ok ||
		input[value.Start:value.End] != " 1 < 2 " {
		t.Fatal(value)
	}

	for _, i := range []int{0, 2, 3} {
		if _, ok := nodes[i].scalar(); ok {
			t.Errorf("unexpected scalar at %d", i)
		}
	}

	if !bytes.Equal(src.Data, []byte(input)) {
		t.Fatal("source mutated")
	}
}

// TestXMLPointerTags checks escaped JSON names independent of XML spelling.
func TestXMLPointerTags(t *testing.T) {
	t.Parallel()

	type record struct {
		Label string `json:"a/b~c" xml:"label,attr"`
	}

	src := &Index{Buffer: source.New([]byte(`<record label="old"/>`))}
	if _, err := src.scan(
		"",
		Describe(reflect.TypeFor[record]()),
	); err != nil {
		t.Fatal(err)
	}

	changes, err := Plan(
		src.Root(),
		[]source.Edit{{
			Path:  "/a~1b~0c",
			Value: json.RawMessage(`"new"`),
		}},
	)
	if err != nil ||
		len(changes) != 1 ||
		string(src.Data[changes[0].Span.Start:changes[0].Span.End]) != "old" {
		t.Fatalf("unexpected target: %+v, %v", changes, err)
	}
}

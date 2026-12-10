// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"bytes"
	"encoding/json"
	"testing"
)

// FuzzPatchXML checks that every successful splice preserves a complete, decodable document.
func FuzzPatchXML(f *testing.F) {
	f.Add([]byte(`<types><type name="A"><min/></type></types>`), "/type/0/min", "4", uint8(0))
	f.Add([]byte(`<types><type name="A"/></types>`), "/type/0/name", "A & B", uint8(0))
	f.Add([]byte(`<types><type name="A"/></types>`), "/type/0/min", "0", uint8(1))
	f.Add([]byte(`<types><type name="A"/></types>`), "/type/0", "", uint8(2))
	f.Add([]byte(`<types><type><nominal><![CDATA[1]]></nominal></type></types>`), "/type/0/nominal", "2", uint8(0))
	f.Fuzz(func(t *testing.T, data []byte, path, value string, choice uint8) {
		if len(data)+len(path)+len(value) > 1<<16 {
			return
		}

		ops := [...]XMLPatchOp{XMLReplace, XMLAdd, XMLRemove}
		edit := XMLEdit{
			Op:    ops[int(choice)%len(ops)],
			Path:  path,
			Value: value,
		}
		original := bytes.Clone(data)
		got, err := PatchXML(KindTypes, data, edit)

		if !bytes.Equal(data, original) {
			t.Fatal("mutated input")
		}

		if err != nil {
			if got != nil {
				t.Fatal("partial output on failure")
			}

			return
		}

		copyData, err := PatchXML(KindTypes, got)
		if err != nil || !bytes.Equal(copyData, got) {
			t.Fatalf("invalid result: %v", err)
		}
	})
}

// FuzzXMLRecord checks arbitrary JSON records without letting rejected edits change the source.
func FuzzXMLRecord(f *testing.F) {
	for _, seed := range []string{
		`{"name":"A","flags":{"crafted":0}}`,
		`{"name":"\uD83C\uDF0D"}`,
		`{"name":"\ud800"}`,
		`{"usage":[{"name":"Town"}]}`,
		`{"name":"A","name":"B"}`,
	} {
		f.Add([]byte(seed))
	}

	f.Fuzz(func(t *testing.T, raw []byte) {
		if len(raw) > 1<<16 {
			return
		}

		const input = `<types><!-- keep --><type name='A'/></types>`

		data := []byte(input)
		got, err := PatchXML(KindTypes, data, XMLEdit{
			Op:     XMLAdd,
			Path:   "/type/-",
			Record: json.RawMessage(raw),
		})

		if string(data) != input {
			t.Fatal("mutated input")
		}

		if err != nil {
			if got != nil {
				t.Fatal("partial output on failure")
			}

			return
		}

		restored, err := PatchXML(KindTypes, got, XMLEdit{
			Op:   XMLRemove,
			Path: "/type/1",
		})
		if err != nil || string(restored) != input {
			t.Fatalf("cannot undo insertion: %v", err)
		}
	})
}

// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package editor_test

import (
	"fmt"
	"testing"

	"github.com/woozymasta/dzce"
	"github.com/woozymasta/dzce/editor"
	"github.com/woozymasta/dzce/validate"
)

// BenchmarkXMLCatalog measures patching and validation on the same unique type names.
func BenchmarkXMLCatalog(b *testing.B) {
	data := []byte("<types>")
	for i := range 2048 {
		data = fmt.Appendf(data, `
    <type name="Example_%d">
        <nominal>12</nominal>
        <min>4</min>
        <quantmin>-1</quantmin>
        <quantmax>-1</quantmax>
        <usage name="Town"/>
    </type>`, i)
	}

	data = append(data, "\n</types>"...)

	b.Run("validate", func(b *testing.B) {
		b.SetBytes(int64(len(data)))
		b.ReportAllocs()

		for b.Loop() {
			if result := validate.Default.Bytes(
				dzce.KindTypes, "types.xml", data,
			); len(result.Diagnostics) != 0 {
				b.Fatal(result.Diagnostics)
			}
		}
	})
	b.Run("indexed", func(b *testing.B) {
		doc, err := editor.Parse(dzce.KindTypes, "types.xml", data)
		if err != nil {
			b.Fatal(err)
		}

		validate.Default.Document(doc)
		b.SetBytes(int64(len(data)))
		b.ReportAllocs()

		for b.Loop() {
			if result := validate.Default.Document(doc); len(result.Diagnostics) != 0 {
				b.Fatal(result.Diagnostics)
			}
		}
	})
	b.Run("patch", func(b *testing.B) {
		b.SetBytes(int64(len(data)))
		b.ReportAllocs()

		edit := editor.Edit{Path: "/type/1000/name", Value: []byte(`"ExampleWithLongerName"`)}

		for b.Loop() {
			doc, err := editor.Parse(dzce.KindTypes, "types.xml", data)
			if err != nil {
				b.Fatal(err)
			}

			if _, err := doc.Patch(edit); err != nil {
				b.Fatal(err)
			}
		}
	})
}

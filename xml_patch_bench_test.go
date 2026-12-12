// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"fmt"
	"testing"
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
			if result := ValidateContentAs(
				KindTypes, "types.xml", data,
			); len(result.Diagnostics) != 0 {
				b.Fatal(result.Diagnostics)
			}
		}
	})
	b.Run("patch", func(b *testing.B) {
		b.SetBytes(int64(len(data)))
		b.ReportAllocs()

		edit := Edit{Path: "/type/1000/name", Value: quoted("ExampleWithLongerName")}
		for b.Loop() {
			if _, err := patchDocument(KindTypes, data, edit); err != nil {
				b.Fatal(err)
			}
		}
	})
}

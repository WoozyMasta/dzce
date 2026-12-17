// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package areaflags_test

import (
	"fmt"

	"github.com/woozymasta/dzce/areaflags"
)

// ExampleMap_SetLayerFromMask activates one pixel and reads it back from the binary map.
func ExampleMap_SetLayerFromMask() {
	// With one usage bit per pixel, a 32-bit word stores 32 pixels.
	file := &areaflags.Map{
		Header: areaflags.Header{
			LayerWidth:  32,
			LayerHeight: 1,
			WorldWidth:  100,
			WorldHeight: 100,
			UsageBits:   1,
		},
		Layers: []areaflags.Layer{{Bits: make([]byte, 4)}},
	}

	mask, err := file.MaskFromLayer(0)
	if err != nil {
		panic(err)
	}

	if err := mask.Set(1, 0, 255); err != nil {
		panic(err)
	}

	if err := file.SetLayerFromMask(0, mask); err != nil {
		panic(err)
	}

	data, err := areaflags.Encode(file)
	if err != nil {
		panic(err)
	}

	decoded, err := areaflags.Decode(data)
	if err != nil {
		panic(err)
	}

	layer, err := decoded.MaskFromLayer(0)
	if err != nil {
		panic(err)
	}

	fmt.Println(layer.Pixels[0], layer.Pixels[1])

	// Output: 0 255
}

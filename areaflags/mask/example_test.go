// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package mask_test

import (
	"fmt"

	"github.com/woozymasta/dzce/areaflags"
	"github.com/woozymasta/dzce/areaflags/mask"
)

// ExampleRegister demonstrates automatic detection of a custom mask format.
func ExampleRegister() {
	const format = "example-mask"

	if err := mask.Register(format, mask.Codec{
		Decode: func([]byte) (*areaflags.Mask, error) {
			return &areaflags.Mask{
				Pixels: []byte{255},
				Width:  1,
				Height: 1,
			}, nil
		},
	}); err != nil {
		panic(err)
	}

	defer mask.Unregister(format)

	image, detectedFormat, err := mask.Decode([]byte("custom image data"))
	if err != nil {
		panic(err)
	}

	fmt.Println(detectedFormat, image.Width, image.Height)

	// Output: example-mask 1 1
}

// ExampleDecode reads a TGA mask without a filename or format hint.
func ExampleDecode() {
	layer := &areaflags.Mask{
		Width:  2,
		Height: 1,
		Pixels: []byte{0, 255},
	}

	data, err := mask.Encode(layer, mask.TGA)
	if err != nil {
		panic(err)
	}

	decoded, format, err := mask.Decode(data)
	if err != nil {
		panic(err)
	}

	fmt.Println(format, decoded.Width, decoded.Height)

	// Output: tga 2 1
}

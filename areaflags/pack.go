// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package areaflags

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

// areaFlagsWordLayout describes packed 32-bit slot layout used by CEProject map.
type areaFlagsWordLayout struct {
	bitsPerPixel    uint32 // bitsPerPixel is section element width in bits.
	slotsPerWord    uint32 // slotsPerWord is number of elements packed into one uint32 word.
	wordsPerRow     uint32 // wordsPerRow is packed word count per row.
	width           uint32 // width is raster width in pixels.
	height          uint32 // height is raster height in pixels.
	mask            uint32 // mask keeps low `bitsPerPixel` bits.
	sectionByteSize int    // sectionByteSize is encoded section size in bytes.
}

// newAreaFlagsWordLayout validates and prepares CEProject packed slot layout.
func newAreaFlagsWordLayout(
	width uint32,
	height uint32,
	bitsPerPixel uint32,
) (areaFlagsWordLayout, error) {
	layout := areaFlagsWordLayout{}
	if bitsPerPixel == 0 {
		// An empty dictionary has a marker but no packed words.
		return layout, nil
	}

	if bitsPerPixel > 32 {
		return layout, fmt.Errorf("unsupported packed bit count: %d", bitsPerPixel)
	}

	// CEProject stores section values in 32-bit words where pixel slots align by power-of-two bit widths.
	if bitsPerPixel&(bitsPerPixel-1) != 0 {
		return layout, fmt.Errorf("packed bit count must be power of two: %d", bitsPerPixel)
	}

	if 32%bitsPerPixel != 0 {
		return layout, fmt.Errorf("packed bit count must divide 32: %d", bitsPerPixel)
	}

	slotsPerWord := 32 / bitsPerPixel
	if slotsPerWord == 0 {
		return layout, fmt.Errorf("invalid slots per word for %d bits", bitsPerPixel)
	}

	if width%slotsPerWord != 0 {
		return layout, fmt.Errorf(
			"layer width %d must be divisible by slots per word %d",
			width, slotsPerWord,
		)
	}

	wordsPerRow := width / slotsPerWord
	wordCount := uint64(wordsPerRow) * uint64(height)
	maxInt := uint64(^uint(0) >> 1)

	if wordCount > maxInt/4 {
		return layout, errors.New("packed section size overflow")
	}

	byteSize64 := wordCount * 4
	if byteSize64 > maxInt {
		return layout, errors.New("packed section size overflow")
	}

	mask := ^uint32(0)
	if bitsPerPixel < 32 {
		mask = (uint32(1) << bitsPerPixel) - 1
	}

	layout.bitsPerPixel = bitsPerPixel
	layout.slotsPerWord = slotsPerWord
	layout.wordsPerRow = wordsPerRow
	layout.width = width
	layout.height = height
	layout.mask = mask
	layout.sectionByteSize = int(byteSize64)

	return layout, nil
}

// read reads packed section value for one pixel coordinate.
func (layout areaFlagsWordLayout) read(
	section []byte,
	x uint32,
	y uint32,
) (uint32, error) {
	if x >= layout.width || y >= layout.height {
		return 0, fmt.Errorf(
			"pixel coordinates out of bounds (%d,%d) in %dx%d",
			x, y, layout.width, layout.height,
		)
	}

	wordIndex := uint64(layout.wordsPerRow)*uint64(y) + uint64(x/layout.slotsPerWord)
	byteOffset := wordIndex * 4

	if byteOffset+4 > uint64(len(section)) {
		return 0, io.ErrUnexpectedEOF
	}

	word := binary.LittleEndian.Uint32(section[byteOffset : byteOffset+4])
	shift := ((layout.slotsPerWord - (x % layout.slotsPerWord) - 1) * layout.bitsPerPixel) & 0x1f

	return (word >> shift) & layout.mask, nil
}

// write writes packed section value for one pixel coordinate.
func (layout areaFlagsWordLayout) write(
	section []byte,
	x uint32,
	y uint32,
	value uint32,
) error {
	if x >= layout.width || y >= layout.height {
		return fmt.Errorf(
			"pixel coordinates out of bounds (%d,%d) in %dx%d",
			x, y, layout.width, layout.height,
		)
	}

	wordIndex := uint64(layout.wordsPerRow)*uint64(y) + uint64(x/layout.slotsPerWord)
	byteOffset := wordIndex * 4

	if byteOffset+4 > uint64(len(section)) {
		return io.ErrUnexpectedEOF
	}

	shift := ((layout.slotsPerWord - (x % layout.slotsPerWord) - 1) * layout.bitsPerPixel) & 0x1f
	word := binary.LittleEndian.Uint32(section[byteOffset : byteOffset+4])
	fieldMask := layout.mask << shift
	word = (word &^ fieldMask) | ((value & layout.mask) << shift)
	binary.LittleEndian.PutUint32(section[byteOffset:byteOffset+4], word)

	return nil
}

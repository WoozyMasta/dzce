// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package areaflags

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math/bits"
)

// sectionSize validates that rows fill whole words without padding.
func sectionSize(width, height, depth uint32) (int, error) {
	if depth == 0 {
		return 0, nil
	}

	if depth > 32 {
		return 0, fmt.Errorf("unsupported packed bit count: %d", depth)
	}

	if depth&(depth-1) != 0 {
		return 0, fmt.Errorf("packed bit count must be power of two: %d", depth)
	}

	slots := 32 / depth
	if width%slots != 0 {
		return 0, fmt.Errorf(
			"layer width %d must be divisible by slots per word %d",
			width, slots,
		)
	}

	words := uint64(width/slots) * uint64(height)
	if words > uint64(^uint(0)>>1)/4 {
		return 0, errors.New("packed section size overflow")
	}

	return int(words * 4), nil
}

// unpackSection scatters validated words into zeroed, LSB-first planes.
// Eight pixels occupy exactly len(layers) bytes.
// Use the scalar loop for sub-byte pixels and sections ending with an incomplete group.
func unpackSection(data []byte, layers []Layer) {
	if len(layers) >= 8 && len(data)%len(layers) == 0 {
		unpackBytes(data, layers)

		return
	}

	depth := len(layers)
	mask := (uint32(1) << depth) - 1

	var pixel uint64

	// Pixels occupy the most significant slots first in each little-endian word.
	for offset := 0; offset < len(data); offset += 4 {
		word := binary.LittleEndian.Uint32(data[offset:])

		for shift := 32 - depth; shift >= 0; shift -= depth {
			index := pixel / 8
			flag := byte(1 << (pixel % 8))

			for value := (word >> shift) & mask; value != 0; value &= value - 1 {
				bit := bits.TrailingZeros32(value)
				layers[bit].Bits[index] |= flag
			}

			pixel++
		}
	}
}

// packSection gathers validated planes into complete words in raster order.
func packSection(data []byte, layers []Layer) {
	if len(layers) >= 8 && len(data)%len(layers) == 0 {
		packBytes(data, layers)

		return
	}

	var pixel uint64

	for offset := 0; offset < len(data); offset += 4 {
		var word uint32

		for shift := 32 - len(layers); shift >= 0; shift -= len(layers) {
			index, pos := pixel/8, pixel%8

			var value uint32

			for bit := range layers {
				value |= uint32(layers[bit].Bits[index]>>pos&1) << bit
			}

			word |= value << shift
			pixel++
		}

		binary.LittleEndian.PutUint32(data[offset:], word)
	}
}

// unpackBytes converts eight whole-byte pixels at a time into plane bytes.
func unpackBytes(data []byte, layers []Layer) {
	stride := len(layers) / 8

	// Reverse pixel slots within each little-endian word,
	// keeping byte order inside each pixel.
	// A word holds four, two or one pixel.
	reverse := 4/stride - 1
	for index := range layers[0].Bits {
		for group := range stride {
			var block uint64

			for i := range 8 {
				block |= uint64(data[(i^reverse)*stride+group]) << (8 * i)
			}

			block = transpose8(block)
			for bit := range 8 {
				layers[group*8+bit].Bits[index] = byte((block >> (8 * bit)) & 0xff)
			}
		}

		data = data[len(layers):]
	}
}

// packBytes converts eight plane bytes at a time back into pixel bytes.
func packBytes(data []byte, layers []Layer) {
	stride := len(layers) / 8
	reverse := 4/stride - 1

	for index := range layers[0].Bits {
		for group := range stride {
			var block uint64

			for bit := range 8 {
				block |= uint64(layers[group*8+bit].Bits[index]) << (8 * bit)
			}

			block = transpose8(block)
			for i := range 8 {
				data[(i^reverse)*stride+group] = byte((block >> (8 * i)) & 0xff)
			}
		}

		data = data[len(layers):]
	}
}

// transpose8 swaps rows and columns in an 8×8 bit matrix.
// Each step exchanges off-diagonal blocks of size 1, 2 and 4 respectively.
func transpose8(x uint64) uint64 {
	t := (x ^ (x >> 7)) & 0x00aa00aa00aa00aa
	x ^= t ^ (t << 7)
	t = (x ^ (x >> 14)) & 0x0000cccc0000cccc
	x ^= t ^ (t << 14)
	t = (x ^ (x >> 28)) & 0x00000000f0f0f0f0

	return x ^ t ^ (t << 28)
}

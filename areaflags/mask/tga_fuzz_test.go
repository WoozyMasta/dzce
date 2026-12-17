// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package mask

import (
	"encoding/binary"
	"reflect"
	"testing"

	"github.com/woozymasta/dzce/areaflags"
)

// maxFuzzTGAPixels bounds image allocations requested by mutated headers.
const maxFuzzTGAPixels = 1 << 22

// FuzzDecodeTGAMask exercises the TGA decoder and mask conversion.
func FuzzDecodeTGAMask(f *testing.F) {
	mask, err := areaflags.NewMask(2, 2)
	if err != nil {
		f.Fatalf("create TGA fuzz seed: %v", err)
	}

	mask.Pixels = []byte{0, 64, 128, 255}

	seed, err := EncodeTGA(mask)
	if err != nil {
		f.Fatalf("encode TGA fuzz seed: %v", err)
	}

	f.Add(seed)
	f.Add([]byte{})
	f.Add(make([]byte, 18))

	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 1<<20 || tgaFuzzInputTooLarge(data) {
			return
		}

		decoded, err := DecodeTGA(data)
		if err != nil {
			return
		}

		if err := decoded.Validate(); err != nil {
			t.Fatalf("decoded TGA mask has invalid pixel buffer: %v", err)
		}

		reencoded, err := EncodeTGA(decoded)
		if err != nil {
			t.Fatalf("encode decoded TGA mask: %v", err)
		}

		roundTripped, err := DecodeTGA(reencoded)
		if err != nil {
			t.Fatalf("decode encoded TGA mask: %v", err)
		}

		if !reflect.DeepEqual(decoded, roundTripped) {
			t.Fatal("TGA mask changed after encode/decode round trip")
		}
	})
}

// tgaFuzzInputTooLarge skips headers that could request excessive allocation.
func tgaFuzzInputTooLarge(data []byte) bool {
	if len(data) < 18 {
		return false
	}

	width := uint64(binary.LittleEndian.Uint16(data[12:14]))
	height := uint64(binary.LittleEndian.Uint16(data[14:16]))

	return width*height > maxFuzzTGAPixels
}

// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package areaflags

import (
	"encoding/binary"
	"reflect"
	"testing"
)

// FuzzDecodeAreaFlagsMap exercises malformed headers and packed sections.
func FuzzDecodeAreaFlagsMap(f *testing.F) {
	seed := &Map{
		Header: Header{
			LayerWidth:  8,
			LayerHeight: 1,
			WorldWidth:  80,
			WorldHeight: 10,
			UsageBits:   16,
		},
		Layers: make([]Layer, 20),
	}
	for index := range seed.Layers {
		seed.Layers[index].Bits = make([]byte, 1)
	}

	seedData, err := Encode(seed)
	if err != nil {
		f.Fatalf("encode area flags fuzz seed: %v", err)
	}

	f.Add(seedData)
	f.Add([]byte{})
	f.Add(make([]byte, areaFlagsFixedHeaderSize+areaFlagsSectionBitsSize))
	f.Add(areaFlagsOverflowHeader())

	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 1<<20 {
			return
		}

		decoded, err := Decode(data)
		if err != nil {
			return
		}

		encoded, err := Encode(decoded)
		if err != nil {
			t.Fatalf("encode decoded area flags map: %v", err)
		}

		roundTripped, err := Decode(encoded)
		if err != nil {
			t.Fatalf("decode encoded area flags map: %v", err)
		}

		if !reflect.DeepEqual(decoded, roundTripped) {
			t.Fatal("area flags map changed after encode/decode round trip")
		}
	})
}

// TestDecodeAreaFlagsMapRejectsOverflowingSectionSize guards header arithmetic.
func TestDecodeAreaFlagsMapRejectsOverflowingSectionSize(t *testing.T) {
	if _, err := Decode(areaFlagsOverflowHeader()); err == nil {
		t.Fatal("DecodeAreaFlagsMap() error = nil, want packed section size error")
	}
}

// areaFlagsOverflowHeader creates a small payload
// with dimensions that overflow the packed-section byte-size calculation if multiplication is unchecked.
func areaFlagsOverflowHeader() []byte {
	data := make([]byte, areaFlagsFixedHeaderSize+2*areaFlagsSectionBitsSize)
	binary.LittleEndian.PutUint32(data[0:4], 1<<31)
	binary.LittleEndian.PutUint32(data[4:8], 1<<31)
	binary.LittleEndian.PutUint32(
		data[areaFlagsUsageBitsOffset:areaFlagsUsageBitsOffset+areaFlagsSectionBitsSize],
		32,
	)

	return data
}

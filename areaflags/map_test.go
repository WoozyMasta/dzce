// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package areaflags

import (
	"encoding/binary"
	"errors"
	"reflect"
	"testing"

	"github.com/woozymasta/dzce/internal/bitplane"
)

// TestMaskValidate rejects missing and truncated pixel buffers.
func TestMaskValidate(t *testing.T) {
	t.Parallel()

	var missing *Mask

	if err := missing.Validate(); !errors.Is(err, ErrNilMask) {
		t.Fatalf("nil mask returned %v", err)
	}

	mask := Mask{Width: 2, Height: 1, Pixels: []byte{255}}
	if err := mask.Validate(); err == nil {
		t.Fatal("accepted a truncated mask")
	}
}

// TestAreaFlagsEncodeDecodeRoundtrip checks that packing preserves the header and bit planes.
func TestAreaFlagsEncodeDecodeRoundtrip(t *testing.T) {
	file := &Map{
		Header: Header{
			LayerWidth:  8,
			LayerHeight: 8,
			WorldWidth:  80,
			WorldHeight: 80,
			UsageBits:   16,
			Reserved:    0,
		},
		Layers: make([]Layer, 20),
	}

	layerByteSize, err := file.Header.LayerByteSize()
	if err != nil {
		t.Fatalf("LayerByteSize() error: %v", err)
	}

	for index := range file.Layers {
		file.Layers[index].Bits = make([]byte, layerByteSize)
	}

	if err = bitplane.Set(file.Layers[3].Bits, 8, 2, 1); err != nil {
		t.Fatalf("setPackedBit() error: %v", err)
	}

	data, err := Encode(file)
	if err != nil {
		t.Fatalf("EncodeAreaFlagsMap() error: %v", err)
	}

	decoded, err := Decode(data)
	if err != nil {
		t.Fatalf("DecodeAreaFlagsMap() error: %v", err)
	}

	if !reflect.DeepEqual(file, decoded) {
		t.Fatal("decoded area flags payload mismatch")
	}
}

// TestAreaFlagsDecodeEncodeInterleavedLayout checks slot order against hand-packed bytes.
func TestAreaFlagsDecodeEncodeInterleavedLayout(t *testing.T) {
	payload := make([]byte, 16+4+16+4+4)
	binary.LittleEndian.PutUint32(payload[0:4], 8)
	binary.LittleEndian.PutUint32(payload[4:8], 1)
	binary.LittleEndian.PutUint32(payload[8:12], 80)
	binary.LittleEndian.PutUint32(payload[12:16], 10)
	binary.LittleEndian.PutUint32(payload[16:20], 16)
	binary.LittleEndian.PutUint32(payload[36:40], 4)

	// usage section (8 pixels x uint16 packed by 32-bit slots):
	// x0=1, x1=2, x2..x7=0 -> first word bytes: 02 00 01 00
	payload[20] = 0x02
	payload[21] = 0x00
	payload[22] = 0x01
	payload[23] = 0x00

	// value section (8 pixels x 4-bit packed in one word):
	// x0=3, x1=4, x2..x7=0 -> bytes: 00 00 00 34
	payload[40] = 0x00
	payload[41] = 0x00
	payload[42] = 0x00
	payload[43] = 0x34

	file, err := Decode(payload)
	if err != nil {
		t.Fatalf("DecodeAreaFlagsMap() error: %v", err)
	}

	if len(file.Layers) != 20 {
		t.Fatalf("layer count = %d, want 20", len(file.Layers))
	}

	u0, err := bitplane.Get(file.Layers[0].Bits, 8, 0, 0)
	if err != nil {
		t.Fatalf("getPackedBit() usage bit0 error: %v", err)
	}

	if !u0 {
		t.Fatal("expected usage bit0 at pixel0")
	}

	u1, err := bitplane.Get(file.Layers[1].Bits, 8, 1, 0)
	if err != nil {
		t.Fatalf("getPackedBit() usage bit1 error: %v", err)
	}

	if !u1 {
		t.Fatal("expected usage bit1 at pixel1")
	}

	v0Bit0, err := bitplane.Get(file.Layers[16].Bits, 8, 0, 0)
	if err != nil {
		t.Fatalf("getPackedBit() value bit0 error: %v", err)
	}

	v0Bit1, err := bitplane.Get(file.Layers[17].Bits, 8, 0, 0)
	if err != nil {
		t.Fatalf("getPackedBit() value bit1 error: %v", err)
	}

	if !v0Bit0 || !v0Bit1 {
		t.Fatal("expected value bits 0 and 1 at pixel0")
	}

	v1Bit2, err := bitplane.Get(file.Layers[18].Bits, 8, 1, 0)
	if err != nil {
		t.Fatalf("getPackedBit() value bit2 error: %v", err)
	}

	if !v1Bit2 {
		t.Fatal("expected value bit2 at pixel1")
	}

	encoded, err := Encode(file)
	if err != nil {
		t.Fatalf("EncodeAreaFlagsMap() error: %v", err)
	}

	if !reflect.DeepEqual(payload, encoded) {
		t.Fatal("interleaved payload roundtrip mismatch")
	}
}

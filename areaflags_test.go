// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/woozymasta/dzce/areaflags"
)

// TestAreaFlagsLoadFileByKind checks that LoadFile returns an Map for areaflags.map.
func TestAreaFlagsLoadFileByKind(t *testing.T) {
	mask, err := areaflags.NewMask(8, 8)
	if err != nil {
		t.Fatalf("NewMaskImage() error: %v", err)
	}

	if err = mask.Set(0, 0, 255); err != nil {
		t.Fatalf("mask.Set() error: %v", err)
	}

	file := &areaflags.Map{
		Header: areaflags.Header{
			LayerWidth:  8,
			LayerHeight: 8,
			WorldWidth:  80,
			WorldHeight: 80,
			UsageBits:   16,
		},
		Layers: make([]areaflags.Layer, 20),
	}

	layerByteSize, err := file.Header.LayerByteSize()
	if err != nil {
		t.Fatalf("LayerByteSize() error: %v", err)
	}

	for index := range file.Layers {
		file.Layers[index].Bits = make([]byte, layerByteSize)
	}

	if err = file.SetLayerFromMask(0, mask); err != nil {
		t.Fatalf("SetLayerFromMask() error: %v", err)
	}

	data, err := areaflags.Encode(file)
	if err != nil {
		t.Fatalf("EncodeAreaFlagsMap() error: %v", err)
	}

	path := filepath.Join(t.TempDir(), "areaflags.map")
	if err = os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("WriteFile(%s) error: %v", path, err)
	}

	kind, value, err := LoadFile(path)
	if err != nil {
		t.Fatalf("LoadFile(%s) error: %v", path, err)
	}

	if kind != KindAreaFlagsMap {
		t.Fatalf("kind = %q, want %q", kind, KindAreaFlagsMap)
	}

	if _, ok := value.(*areaflags.Map); !ok {
		t.Fatalf("value type = %T, want *AreaFlagsMapFile", value)
	}
}

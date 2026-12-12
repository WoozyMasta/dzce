//go:build integration

// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// TestRealMissionProjectRebuild compares a full XML and TGA round trip with the original map.
func TestRealMissionProjectRebuild(t *testing.T) {
	roots := missionRoots(t)

	for _, root := range roots {
		t.Run(filepath.Base(root), func(t *testing.T) {
			source := filepath.Join(root, "areaflags.map")
			limits := missionFile(root, "cfglimitsdefinition.xml")

			if !fileExists(source) {
				t.Skip("mission has no area flags")
			}

			if !fileExists(limits) {
				limits = ""
			}

			dir := t.TempDir()
			pipeline := CEPipeline{
				ConfigPath:       filepath.Join(dir, "project.xml"),
				LayersDir:        filepath.Join(dir, "layers"),
				AreaFlagsMapPath: source,
			}

			result, err := pipeline.Restore(CERestoreOptions{LimitsDefinitionPath: limits})
			if err != nil && filepath.Base(root) == "halloween.chernarusplus" &&
				legacyLimitsMismatch(t, source, limits) {
				t.Logf("incompatible legacy dictionary: %v", err)

				result, err = pipeline.Restore(CERestoreOptions{})
			}

			if err != nil {
				t.Fatal(err)
			}

			// Keep every write in the scratch project, including the rebuilt map.
			pipeline.AreaFlagsMapPath = filepath.Join(dir, "rebuilt.map")
			if _, err := pipeline.Forward(); err != nil {
				t.Fatal(err)
			}

			want, err := os.ReadFile(source)
			if err != nil {
				t.Fatal(err)
			}

			got, err := os.ReadFile(pipeline.AreaFlagsMapPath)
			if err != nil {
				t.Fatal(err)
			}

			if !bytes.Equal(got, want) {
				t.Fatalf("rebuilt map differs from %s (got %d bytes, want %d)", source, len(got), len(want))
			}

			t.Logf("%d active layers, %d identical bytes", result.LayerMaskCount, len(got))
		})
	}
}

// legacyLimitsMismatch verifies the historical 17-usage dictionary paired
// with a 16-bit map. Rebuild that map using its own bit planes.
func legacyLimitsMismatch(t *testing.T, source, limits string) bool {
	t.Helper()

	raw, err := os.ReadFile(limits)
	if err != nil {
		t.Fatal(err)
	}

	definition, err := Decode[LimitsDefinitionFile](raw)
	if err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}

	file, err := DecodeAreaFlagsMap(data)
	if err != nil {
		t.Fatal(err)
	}

	return file.Header.UsageBits == 16 &&
		definition.UsageFlags != nil &&
		len(definition.UsageFlags.Usages) == 17
}

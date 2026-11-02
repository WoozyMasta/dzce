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
	if len(roots) == 0 {
		t.Skip(missionDirEnv + " is not configured")
	}

	for _, root := range roots {
		t.Run(filepath.Base(root), func(t *testing.T) {
			dir := t.TempDir()
			source := filepath.Join(root, "areaflags.map")
			pipeline := CEPipeline{
				ConfigPath:       filepath.Join(dir, "project.xml"),
				LayersDir:        filepath.Join(dir, "layers"),
				AreaFlagsMapPath: source,
			}

			result, err := pipeline.Restore(CERestoreOptions{
				LimitsDefinitionPath: filepath.Join(root, "cfglimitsdefinition.xml"),
			})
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

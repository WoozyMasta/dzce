// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package testutil

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/woozymasta/dzce"
)

// ReadFixture reads one test fixture file by relative path.
func ReadFixture(t *testing.T, path string) []byte {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%s) error: %v", path, err)
	}

	return data
}

// WriteFile writes UTF-8 test fixture to target path.
func WriteFile(t *testing.T, path string, content string) {
	t.Helper()

	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile(%q) error: %v", path, err)
	}
}

// Sample returns a valid native document for a registered text format.
// Only custom names and patterns need a path outside the format catalog.
func Sample(t *testing.T, dir string, kind dzce.Kind) []byte {
	t.Helper()

	format, ok := kind.Format()
	if !ok || format.Encoding == "binary" {
		t.Fatalf("no text sample for %q", kind)
	}

	path := format.Path

	switch kind {
	case dzce.KindExternalLocks, dzce.KindBunkerBroadcast:
		return []byte("{}")

	case dzce.KindPlayerRestrictedArea:
		return []byte(`{"safePositions2D":[[1,2]]}`)

	case dzce.KindTerritories:
		path = "env/hare_territories.xml"

	case dzce.KindMapGroupCluster:
		path = "mapgroupcluster.xml"

	case dzce.KindCEProjectConfig:
		path = "ceproject-config.xml"

	case dzce.KindGameplayGearPresets, dzce.KindObjectSpawner:
		path = format.Schema + "." + format.Encoding
	}

	return ReadFixture(t, filepath.Join(dir, "positive", path))
}

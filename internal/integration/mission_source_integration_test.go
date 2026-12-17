//go:build integration

// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package integration_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/woozymasta/dzce/internal/testutil"
)

const (
	// moduleRoot keeps configured relative paths anchored at the module.
	moduleRoot = "../.."

	// missionRepo is the upstream corpus used when no local path is configured.
	missionRepo = "https://github.com/BohemiaInteractive/DayZ-Central-Economy.git"
	// missionCache is excluded from the module repository.
	missionCache = moduleRoot + "/testdata/DayZ-Central-Economy"
)

// prepareMissions updates the checkout at most once per test process.
var prepareMissions = sync.OnceValues(syncMissions)

// TestRealMissionDiscovery checks both input layouts without a gameplay config.
func TestRealMissionDiscovery(t *testing.T) {
	root := t.TempDir()
	mission := filepath.Join(root, "Seasonal.Custom")

	if err := os.Mkdir(mission, 0o700); err != nil {
		t.Fatal(err)
	}

	testutil.WriteFile(t, filepath.Join(mission, "cfgSpawnableTypes.xml"), "<spawnabletypes/>")

	for _, path := range []string{root, mission} {
		t.Setenv(missionDirEnv, path)

		roots := missionRoots(t)
		if len(roots) != 1 || roots[0] != mission {
			t.Fatalf("unexpected missions under %s: %v", path, roots)
		}

		if refs := missionJSONReferences(t, mission); len(refs) != 0 {
			t.Fatalf("unexpected references: %v", refs)
		}
	}
}

// syncMissions leaves manually supplied directories untouched and allows offline reuse.
func syncMissions() (string, error) {
	git, err := exec.LookPath("git")
	if err != nil {
		return missionCache, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	var cmd *exec.Cmd

	_, err = os.Stat(missionCache)
	switch {
	case errors.Is(err, os.ErrNotExist):
		cmd = exec.CommandContext(
			ctx, git, "clone", "--depth=1", missionRepo, missionCache,
		)

	case fileExists(filepath.Join(missionCache, ".git", "HEAD")):
		cmd = exec.CommandContext(
			ctx, git, "-C", missionCache, "pull", "--ff-only", "--no-rebase", missionRepo, "HEAD",
		)

	default:
		return missionCache, nil
	}

	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	if err := cmd.Run(); err != nil {
		return missionCache, fmt.Errorf("sync official missions: %w", err)
	}

	return missionCache, nil
}

// missionRoots accepts an individual mission or a directory of full and partial missions.
func missionRoots(t *testing.T) []string {
	t.Helper()

	raw := strings.TrimSpace(os.Getenv(missionDirEnv))
	if raw == "" {
		var err error

		raw, err = missionDirFromDotEnv()
		if err != nil {
			t.Fatalf("read .env: %v", err)
		}
	}

	if raw == "" {
		var err error

		raw, err = prepareMissions()
		if err != nil {
			t.Logf("official mission update unavailable, checking local data: %v", err)
		}
	} else if !filepath.IsAbs(raw) {
		raw = filepath.Join(moduleRoot, raw)
	}

	root := filepath.Clean(raw)

	entries, err := os.ReadDir(root)
	if errors.Is(err, os.ErrNotExist) {
		t.Skipf("mission directory unavailable: %s", root)
	}

	if err != nil {
		t.Fatalf("read mission directory %s: %v", root, err)
	}

	if isMissionDir(entries) {
		return []string{root}
	}

	var roots []string

	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}

		mission := filepath.Join(root, entry.Name())

		files, readErr := os.ReadDir(mission)
		if readErr != nil {
			t.Fatal(readErr)
		}

		if isMissionDir(files) {
			roots = append(roots, mission)
		}
	}

	if len(roots) == 0 {
		t.Fatalf("no missions found under %s", root)
	}

	return roots
}

// isMissionDir includes seasonal overlays that ship without cfggameplay.json.
func isMissionDir(entries []os.DirEntry) bool {
	for _, entry := range entries {
		name := strings.ToLower(entry.Name())
		if entry.IsDir() {
			if name == "db" || name == "env" {
				return true
			}

			continue
		}

		if name == "areaflags.map" || name == "init.c" ||
			(strings.HasPrefix(name, "cfg") &&
				(strings.HasSuffix(name, ".xml") || strings.HasSuffix(name, ".json"))) {
			return true
		}
	}

	return false
}

// missionFile accounts for mixed case in official filenames on case-sensitive systems.
func missionFile(root, rel string) string {
	path := filepath.Join(root, rel)
	if fileExists(path) {
		return path
	}

	dir, name := filepath.Split(path)

	entries, err := os.ReadDir(dir)
	if err == nil {
		for _, entry := range entries {
			if strings.EqualFold(entry.Name(), name) {
				return filepath.Join(dir, entry.Name())
			}
		}
	}

	return path
}

// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package project

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// ensureEconomyCoreIncludeWithinRoot rejects lexical and symlink escapes.
func ensureEconomyCoreIncludeWithinRoot(root string, candidate string) error {
	absoluteRoot, err := filepath.Abs(root)
	if err != nil {
		return fmt.Errorf("resolve mission root: %w", err)
	}

	absoluteCandidate, err := filepath.Abs(candidate)
	if err != nil {
		return fmt.Errorf("resolve economycore include: %w", err)
	}

	if !pathWithin(absoluteRoot, absoluteCandidate) {
		return ErrEconomyCoreIncludeEscape
	}

	realRoot, err := filepath.EvalSymlinks(absoluteRoot)
	if err != nil {
		return fmt.Errorf("resolve mission root symlinks: %w", err)
	}

	realCandidate, err := filepath.EvalSymlinks(absoluteCandidate)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}

		return fmt.Errorf("resolve economycore include symlinks: %w", err)
	}

	if !pathWithin(realRoot, realCandidate) {
		return ErrEconomyCoreIncludeEscape
	}

	return nil
}

// pathWithin reports whether candidate is root or one of its descendants.
func pathWithin(root string, candidate string) bool {
	relative, err := filepath.Rel(root, candidate)
	if err != nil || filepath.IsAbs(relative) {
		return false
	}

	if relative == "." {
		return true
	}

	return relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}

// missionPath normalizes both CE separator styles on every host.
func missionPath(name string) (string, error) {
	return resolveMissionPath(".", "", name)
}

// resolveMissionPath allows parent references within the mission only.
func resolveMissionPath(base, folder, name string) (string, error) {
	folder = strings.ReplaceAll(strings.TrimSpace(folder), `\`, "/")
	name = strings.ReplaceAll(strings.TrimSpace(name), `\`, "/")
	target := path.Join(base, folder, name)

	if name == "" ||
		target == "." ||
		path.IsAbs(folder) ||
		path.IsAbs(name) ||
		strings.ContainsAny(folder+name, ":\x00") ||
		!fs.ValidPath(target) ||
		!filepath.IsLocal(target) {
		return target, fmt.Errorf(
			"%w: folder=%q name=%q",
			ErrEconomyCoreIncludeEscape, folder, name,
		)
	}

	return target, nil
}

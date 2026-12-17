// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

//go:build !windows

package fileio

import "os"

// Replace atomically renames a same-directory file over its target.
func Replace(tempPath, targetPath string) error {
	return os.Rename(tempPath, targetPath)
}

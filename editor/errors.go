// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package editor

import "github.com/woozymasta/dzce/internal/source"

var (
	// ErrPatchPath reports an invalid field or record path or a missing target.
	ErrPatchPath = source.ErrPatchPath

	// ErrPatchConflict reports ambiguous targets, conflicting edits or a stale file revision.
	ErrPatchConflict = source.ErrPatchConflict

	// ErrPatchValue reports an invalid operation or a value that cannot be represented or decoded.
	ErrPatchValue = source.ErrPatchValue
)

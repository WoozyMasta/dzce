// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import "errors"

var (
	// ErrUnsupportedKind reports an unsupported CE file kind.
	ErrUnsupportedKind = errors.New("unsupported ce kind")

	// ErrUnknownFileKind reports an unknown CE file kind by path.
	ErrUnknownFileKind = errors.New("unknown ce file kind")
)

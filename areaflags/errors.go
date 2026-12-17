// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package areaflags

import (
	"errors"
)

var (
	// ErrNilMap reports a missing `*Map` input.
	ErrNilMap = errors.New("nil area flags file")

	// ErrNilMask reports a missing `*Mask` input.
	ErrNilMask = errors.New("nil mask image")
)

// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package project

import (
	"errors"
)

var (
	// ErrEconomyCoreCycle reports recursive economycore include cycle.
	ErrEconomyCoreCycle = errors.New("economycore include cycle")

	// ErrEconomyCoreIncludeEscape reports an include resolving outside its mission root.
	ErrEconomyCoreIncludeEscape = errors.New("economycore include escapes mission root")

	// ErrMergeConflict reports incompatible CE include merge values.
	ErrMergeConflict = errors.New("ce merge conflict")

	// ErrUnrepresentableOverride means no supported overlay produces the requested model.
	ErrUnrepresentableOverride = errors.New("unrepresentable CE override")
)

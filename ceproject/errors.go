// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package ceproject

import (
	"errors"
)

var (
	// ErrNilConfig reports a missing `*model.CEProjectConfigFile` input.
	ErrNilConfig = errors.New("nil CEProject config")

	// ErrMissingLayers reports absent CEProject `<layers>` section.
	ErrMissingLayers = errors.New("missing CEProject layers section")

	// ErrEmptyLayerName reports a layer entry with empty `name`.
	ErrEmptyLayerName = errors.New("layer with empty name")

	// ErrEmptyTerritoryDirPath reports an empty territory directory path.
	ErrEmptyTerritoryDirPath = errors.New("empty territory directory path")
)

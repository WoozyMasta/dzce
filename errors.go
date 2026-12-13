// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"errors"
)

var (
	// ErrUnsupportedKind reports an unsupported CE file kind.
	ErrUnsupportedKind = errors.New("unsupported ce kind")

	// ErrUnsupportedValue reports unsupported value type for selected kind.
	ErrUnsupportedValue = errors.New("unsupported ce value")

	// ErrUnknownFileKind reports an unknown CE file kind by path.
	ErrUnknownFileKind = errors.New("unknown ce file kind")

	// ErrInvalidJSONRoot reports JSON that does not represent a CE model root.
	ErrInvalidJSONRoot = errors.New("top-level JSON null is not a CE model")

	// ErrXMLMultipleRootElements reports an XML document with multiple roots.
	ErrXMLMultipleRootElements = errors.New("XML document has multiple root elements")

	// ErrXMLTextOutsideRoot reports non-whitespace text outside the XML root.
	ErrXMLTextOutsideRoot = errors.New("XML document has text outside its root element")

	// ErrXMLRootCount reports an XML document without exactly one root element.
	ErrXMLRootCount = errors.New("XML document must have exactly one root element")

	// ErrPatchPath reports an invalid field or record path or a missing target.
	ErrPatchPath = errors.New("invalid patch path")

	// ErrPatchConflict reports ambiguous targets, conflicting edits or a stale file revision.
	ErrPatchConflict = errors.New("ambiguous patch target")

	// ErrPatchValue reports an invalid operation or a value that cannot be represented or decoded.
	ErrPatchValue = errors.New("invalid patch value")

	// ErrEconomyCoreCycle reports recursive economycore include cycle.
	ErrEconomyCoreCycle = errors.New("economycore include cycle")

	// ErrEconomyCoreIncludeEscape reports an include resolving outside its mission root.
	ErrEconomyCoreIncludeEscape = errors.New("economycore include escapes mission root")

	// ErrMergeConflict reports incompatible CE include merge values.
	ErrMergeConflict = errors.New("ce merge conflict")

	// ErrUnrepresentableOverride means no supported overlay produces the requested model.
	ErrUnrepresentableOverride = errors.New("unrepresentable CE override")

	// ErrUnsupportedImageFormat reports unsupported mask image format.
	ErrUnsupportedImageFormat = errors.New("unsupported image format")

	// ErrNilAreaFlagsFile reports a missing `*AreaFlagsMapFile` input.
	ErrNilAreaFlagsFile = errors.New("nil area flags file")

	// ErrNilMaskImage reports a missing `*MaskImage` input.
	ErrNilMaskImage = errors.New("nil mask image")

	// ErrNilCEProjectConfig reports a missing `*CEProjectConfigFile` input.
	ErrNilCEProjectConfig = errors.New("nil CEProject config")

	// ErrMissingCEProjectLayers reports absent CEProject `<layers>` section.
	ErrMissingCEProjectLayers = errors.New("missing CEProject layers section")

	// ErrEmptyLayerName reports a layer entry with empty `name`.
	ErrEmptyLayerName = errors.New("layer with empty name")

	// ErrEmptyTerritoryDirPath reports an empty territory directory path.
	ErrEmptyTerritoryDirPath = errors.New("empty territory directory path")
)

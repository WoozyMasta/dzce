// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package model

import (
	"errors"
)

var (
	// ErrUnsupportedValue reports unsupported value type for selected kind.
	ErrUnsupportedValue = errors.New("unsupported ce value")

	// ErrInvalidJSONRoot reports JSON that does not represent a CE model root.
	ErrInvalidJSONRoot = errors.New("top-level JSON null is not a CE model")

	// ErrXMLMultipleRootElements reports an XML document with multiple roots.
	ErrXMLMultipleRootElements = errors.New("XML document has multiple root elements")

	// ErrXMLTextOutsideRoot reports non-whitespace text outside the XML root.
	ErrXMLTextOutsideRoot = errors.New("XML document has text outside its root element")

	// ErrXMLRootCount reports an XML document without exactly one root element.
	ErrXMLRootCount = errors.New("XML document must have exactly one root element")
)

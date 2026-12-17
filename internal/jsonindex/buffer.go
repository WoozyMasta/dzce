// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package jsonindex

import (
	"fmt"
	"unicode/utf8"

	"github.com/woozymasta/dzce/internal/source"
	"github.com/woozymasta/dzce/model"
)

// Index pairs original JSON bytes with the indexed value tree.
type Index struct {
	json          *node  // json retains the parsed tree for indexed revisions.
	shape         *Shape // shape binds editor queries to the revision's model.
	source.Buffer        // Buffer provides source bytes and line offsets.
}

// Parse indexes a complete JSON text, including duplicate keys.
func Parse(buf source.Buffer, shape *Shape) (Index, error) {
	n, err := indexJSON(buf.Data)
	if err == nil && (!utf8.Valid(buf.Data) || !source.ValidSurrogates(buf.Data)) {
		err = fmt.Errorf("%w: invalid JSON Unicode", model.ErrUnsupportedValue)
	}

	return Index{Buffer: buf, json: n, shape: shape}, err
}

// Spans resolves every occurrence of an authored model pointer.
func (s *Index) Spans(pointer string) []source.Span {
	return s.json.spans(pointer, nil)
}

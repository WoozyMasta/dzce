// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package editor

import (
	"fmt"

	"github.com/woozymasta/dzce"
	"github.com/woozymasta/dzce/internal/jsonindex"
	"github.com/woozymasta/dzce/internal/revision"
	"github.com/woozymasta/dzce/internal/source"
	"github.com/woozymasta/dzce/internal/xmlindex"
)

// Cursor identifies a source token or a completion position.
// Use [LookupField] with Pointer for hover text, constraints and binding.
type Cursor struct {
	// Pointer targets the field, or the enclosing object for a new name.
	Pointer string `json:"pointer"`

	// Part is "element", "attribute", "key" or "value".
	Part string `json:"part"`

	// Candidates contains unescaped names or literal values.
	// The caller supplies project-specific values, such as named usage flags.
	Candidates []string `json:"candidates,omitempty"`

	// Span covers the token without quotes, or is empty at an insertion point.
	Span Span `json:"span"`
}

// Cursor locates a byte in this revision. Offsets and spans use UTF-8 bytes.
// Use [Complete] for unfinished buffers.
func (d *Document) Cursor(offset int) (Cursor, bool) {
	s := (*revision.Snapshot)(d)
	if offset < 0 || offset >= len(s.Buffer().Data) {
		return Cursor{}, false
	}

	k := d.Kind()

	if x := s.XML(); x != nil {
		token, ok := x.Cursor(offset)

		return finishCursor(k, token, ok)
	}

	j := s.JSON()
	token, ok := j.Cursor(offset)

	return finishCursor(k, token, ok)
}

// Complete inspects an unfinished XML or JSON prefix ending at the caret.
// The replacement span refers to the supplied UTF-8 bytes.
func Complete(k dzce.Kind, prefix []byte) (Cursor, bool) {
	format, ok := k.Format()
	if !ok {
		return Cursor{}, false
	}

	var token source.Cursor

	switch format.Encoding {
	case "xml":
		token, ok = xmlindex.Describe(format.Model).Prefix(prefix)

	case "json":
		token, ok = jsonindex.Describe(format.Model).Prefix(prefix)

	default:
		return Cursor{}, false
	}

	return finishCursor(k, token, ok)
}

// finishCursor enriches native tokens with declared values from the field schema.
func finishCursor(k dzce.Kind, token source.Cursor, ok bool) (Cursor, bool) {
	c := Cursor{
		Pointer:    token.Pointer,
		Part:       token.Part,
		Span:       Span(token.Span),
		Candidates: token.Candidates,
	}
	if !ok || c.Part != "value" {
		return c, ok
	}

	if field, ok := LookupField(k, c.Pointer); ok {
		for _, v := range field.Enum {
			c.Candidates = append(c.Candidates, fmt.Sprint(v))
		}

		if len(field.Enum) == 0 && field.Type == "boolean" {
			c.Candidates = []string{"false", "true"}
		}
	}

	return c, true
}

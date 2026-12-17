// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package editor

import (
	"encoding/json"
	"strings"

	"github.com/woozymasta/dzce"
	"github.com/woozymasta/dzce/internal/revision"
	"github.com/woozymasta/dzce/internal/source"
)

// Symbol is one declaration or reference in source order.
//
// Names are decoded but the half-open span refers to the original spelling, excluding quotes.
type Symbol struct {
	// Name is the CE identifier. Project queries resolve file references.
	Name string `json:"name"`

	// Pointer addresses the field within this source revision.
	Pointer string `json:"pointer"`

	// Binding identifies the symbol namespace and direction.
	Binding Binding `json:"binding"`

	// Span locates the identifier in the original document.
	Span Span `json:"span"`
}

// Spans returns every occurrence of a pointer, including duplicate fields.
// Missing paths and invalid pointers have no occurrences.
func (d *Document) Spans(pointer string) []Span {
	if pointer != "" && !strings.HasPrefix(pointer, "/") {
		return nil
	}

	s := (*revision.Snapshot)(d)

	var spans []source.Span

	if x := s.XML(); x != nil {
		spans = x.Root().Spans(pointer)
	} else {
		j := s.JSON()
		spans = j.Spans(pointer)
	}

	if len(spans) == 0 {
		return nil
	}

	out := make([]Span, len(spans))
	for i, span := range spans {
		out[i] = Span(span)
	}

	return out
}

// Symbols returns declarations and references in source order.
func (d *Document) Symbols() []Symbol {
	state := (*revision.Snapshot)(d)

	var out []Symbol

	k := d.Kind()

	if state.XML() == nil {
		s := state.JSON()
		if k == dzce.KindGameplay {
			s.Walk("", nil, func(_, ptr []byte, span source.Span) {
				if s.Data[span.Start] != '"' {
					return
				}

				field, ok := LookupField(k, string(ptr))
				if !ok || field.Binding.Domain == "" {
					return
				}

				var name string

				if json.Unmarshal(s.Data[span.Start:span.End], &name) == nil && name != "" {
					out = append(
						out,
						Symbol{
							Name:    name,
							Pointer: string(ptr),
							Binding: field.Binding,
							Span:    Span{Start: span.Start + 1, End: span.End - 1},
						},
					)
				}
			})
		}

		return out
	}

	if bindings[k] == nil {
		return nil
	}

	state.XML().Symbols(
		k == dzce.KindEvents,
		func(path string) bool { return bindingFor(k, path).Domain != "" },
		func(path, ptr, name string, span source.Span) {
			binding := bindingFor(k, path)
			if path == "" {
				field, ok := LookupField(k, ptr)
				if !ok || field.Binding.Domain == "" {
					return
				}

				binding = field.Binding
			}

			out = append(out, Symbol{
				Name:    name,
				Pointer: ptr,
				Binding: binding,
				Span:    Span(span),
			})
		},
	)

	return out
}

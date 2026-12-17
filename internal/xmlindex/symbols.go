// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package xmlindex

import (
	"encoding/xml"
	"strings"

	"github.com/woozymasta/dzce/internal/source"
)

// Symbols visits bound attributes and event secondary text in source order.
func (s *Index) Symbols(
	events bool,
	bound func(string) bool,
	visit func(string, string, string, source.Span),
) {
	for i := range s.nodes {
		r := Element{source: s, index: i}
		node := r.node()

		if node.model == nil {
			if events && string(r.local(r.name())) == "secondary" {
				ptr := r.Pointer("")
				span, ok := r.scalar()

				if !ok {
					continue
				}

				var value string

				if xml.Unmarshal(s.Data[node.open.Start:node.End], &value) == nil &&
					strings.TrimSpace(value) != "" {
					visit("", ptr, value, span)
				}
			}

			continue
		}

		if len(node.model.attributes) == 0 {
			continue
		}

		var pattern strings.Builder

		pattern.WriteByte('$')

		if !r.appendPointer(&pattern, true) {
			continue
		}

		for attr := range r.attributes() {
			key := "@" + r.attributeName(attr)
			token := node.model.tokens[key]

			if token == "" {
				continue
			}

			path := pattern.String() + "." + token
			if !bound(path) {
				continue
			}

			name := r.attributeValue(attr)
			if strings.TrimSpace(name) == "" {
				continue
			}

			visit(path, r.Pointer(key), name, attr.value)
		}
	}
}

// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"bytes"
	"sort"
	"strconv"
	"strings"
)

// XMLCursor inspects an incomplete buffer up to the caret (data[:offset]).
//
// It never constructs a writable document.
// Only the unfinished start tag is scanned lexically.
// encoding/xml handles the preceding tokens.
func (k Kind) XMLCursor(prefix []byte) (Cursor, bool) {
	c := formats[k]
	if c == nil || c.xml == nil {
		return Cursor{}, false
	}

	s := validationSource{data: prefix}

	_, err := s.checkXMLDocument("", c.xml)
	if err == nil {
		return Cursor{}, false
	}

	if len(s.nodes) != 0 {
		root := s.xmlRoot()
		if string(root.local(root.name())) != c.XMLRoot {
			return Cursor{}, false
		}
	}

	start := s.token.start
	tail := prefix[start:]

	if len(tail) == 0 {
		row, ok := s.xmlAt(start)
		if !ok {
			return Cursor{}, false
		}

		if row.node().model == nil {
			ptr := row.pointer("")
			if ptr == "" {
				return Cursor{}, false
			}

			span := row.node().text
			if span.end <= 0 {
				span = sourceSpan{start: start, end: start}
			}

			return k.valueCursor(ptr, span), true
		}

		return namesCursor(
			row.pointer(""),
			row.node().model,
			false,
			row.presentChildren(),
			"", start,
		)
	}

	if tail[0] != '<' || len(tail) > 1 && strings.ContainsRune("!/?", rune(tail[1])) {
		return Cursor{}, false
	}

	name, rest := xmlWord(tail[1:])
	parent, nested := s.xmlAt(start)

	if !nested && len(s.nodes) > 0 {
		return Cursor{}, false
	}

	if !nested && len(rest) == 0 && strings.HasPrefix(c.XMLRoot, name) {
		return Cursor{
			Part:       "element",
			Span:       Span{Start: start + 1, End: len(prefix)},
			Candidates: []string{c.XMLRoot},
		}, true
	}

	model, ptr := c.xml, ""
	if nested {
		model = parent.node().model
		if model == nil {
			return Cursor{}, false
		}

		ptr = parent.pointer("")
		if len(rest) == 0 {
			return namesCursor(ptr, model, false, parent.presentChildren(), name, len(prefix))
		}

		key := model.tokens[name]
		if key == "" {
			return Cursor{}, false
		}

		ptr += "/" + key

		if _, single := model.single[name]; !single {
			ptr += "/" + strconv.Itoa(parent.presentChildren()[name])
		}

		model = model.children[name]
	} else if name != c.XMLRoot {
		return Cursor{}, false
	}

	if model == nil {
		return Cursor{}, false
	}

	return k.partialAttribute(ptr, model, rest, len(prefix))
}

// partialAttribute consumes complete quoted values, including literal '>' characters.
func (k Kind) partialAttribute(ptr string, model *xmlElement, rest []byte, end int) (Cursor, bool) {
	seen := make(map[string]int)

	for {
		trimmed := bytes.TrimLeft(rest, " \t\n\r")
		if len(trimmed) == len(rest) {
			return Cursor{}, false
		}

		key, tail := xmlWord(trimmed)
		if len(tail) == 0 {
			return namesCursor(ptr, model, true, seen, key, end)
		}

		tail, ok := bytes.CutPrefix(bytes.TrimLeft(tail, " \t\n\r"), []byte("="))
		if !ok || key == "" {
			return Cursor{}, false
		}

		tail = bytes.TrimLeft(tail, " \t\n\r")
		if len(tail) == 0 || tail[0] != '"' && tail[0] != '\'' {
			return Cursor{}, false
		}

		quote := tail[0]
		tail = tail[1:]
		i := bytes.IndexByte(tail, quote)

		if i < 0 {
			token := model.tokens["@"+key]
			if token == "" || bytes.ContainsRune(tail, '<') {
				return Cursor{}, false
			}

			return k.valueCursor(ptr+"/"+token, sourceSpan{start: end - len(tail), end: end}), true
		}

		seen[key]++
		rest = tail[i+1:]
	}
}

// xmlWord separates the current name from markup and whitespace.
func xmlWord(raw []byte) (string, []byte) {
	i := bytes.IndexAny(raw, " \t\r\n=/>")
	if i < 0 {
		return string(raw), nil
	}

	return string(raw[:i]), raw[i:]
}

// inMarkup excludes non-element tokens from insertion queries.
func (s *validationSource) inMarkup(offset int) bool {
	i := sort.Search(len(s.markup), func(i int) bool { return s.markup[i].end > offset })

	return i < len(s.markup) && s.markup[i].start <= offset
}

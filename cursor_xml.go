// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"bytes"
	"encoding/xml"
	"sort"
	"strconv"
	"strings"
)

// XMLCursor inspects an incomplete buffer up to the caret (data[:offset]).
//
// It tracks open elements and sibling counts without validating the buffer.
// Use [ParseDocument] for editing and [Document.Cursor] on indexed revisions.
func (k Kind) XMLCursor(prefix []byte) (Cursor, bool) {
	c := formats[k]
	if c == nil || c.xml == nil {
		return Cursor{}, false
	}

	s := validationSource{data: prefix}

	seen, ok := s.xmlPrefix(c)
	if !ok {
		return Cursor{}, false
	}

	tail := prefix[s.token.start:]
	parent := xmlRef{source: &s, index: len(s.nodes) - 1}

	if len(tail) == 0 {
		if parent.index < 0 {
			return Cursor{}, false
		}

		ptr := parent.pointer("")
		if parent.node().model == nil {
			if ptr == "" {
				return Cursor{}, false
			}

			return k.valueCursor(ptr, parent.node().text), true
		}

		return namesCursor(ptr, parent.node().model, false, seen, "", len(prefix))
	}

	if tail[0] != '<' || len(tail) > 1 && strings.ContainsRune("!/?", rune(tail[1])) {
		return Cursor{}, false
	}

	name, rest := xmlWord(tail[1:])
	if parent.index < 0 && len(rest) == 0 && strings.HasPrefix(c.XMLRoot, name) {
		return Cursor{
			Part:       "element",
			Span:       Span{Start: s.token.start + 1, End: len(prefix)},
			Candidates: []string{c.XMLRoot},
		}, true
	}

	model, ptr := c.xml, ""
	if parent.index >= 0 {
		model = parent.node().model
		if model == nil {
			return Cursor{}, false
		}

		ptr = parent.pointer("")
		if len(rest) == 0 {
			return namesCursor(ptr, model, false, seen, name, len(prefix))
		}

		key := model.tokens[name]
		if key == "" {
			return Cursor{}, false
		}

		ptr += "/" + key

		if _, single := model.single[name]; !single {
			ptr += "/" + strconv.Itoa(seen[name])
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

// xmlPrefix keeps only the open path.
// Closed records reuse the same stack slots
// and counters even in catalogs with thousands of sibling records.
func (s *validationSource) xmlPrefix(c *codec) (map[string]int, bool) {
	var counts []map[string]int

	for pos := 0; ; {
		depth := len(s.nodes)
		i := bytes.IndexByte(s.data[pos:], '<')

		if i < 0 {
			s.token.start = len(s.data)
			if depth > 0 {
				s.nodes[depth-1].text = sourceSpan{start: pos, end: len(s.data)}
			}

			break
		}

		start := pos + i
		tag := s.data[start:]

		if len(tag) > 1 && (tag[1] == '!' || tag[1] == '?') {
			// Let encoding/xml handle comments, CDATA, directives and PIs.
			decoder := xml.NewDecoder(bytes.NewReader(tag))
			if _, err := decoder.RawToken(); err != nil {
				return nil, false
			}

			pos = start + int(decoder.InputOffset())

			continue
		}

		size := xmlTagSize(tag)
		if size == 0 {
			s.token.start = start

			break
		}

		pos = start + size

		if tag[1] == '/' {
			if depth < 2 {
				return nil, false
			}

			row := xmlRef{source: s, index: depth - 1}
			name := row.name()

			if !bytes.Equal(bytes.TrimRight(tag[2:size-1], " \t\r\n"), s.data[name.start:name.end]) {
				return nil, false
			}

			s.nodes = s.nodes[:depth-1]

			continue
		}

		s.nodes = append(s.nodes, xmlNode{open: sourceSpan{start: start, end: pos}, parent: depth - 1})
		row := xmlRef{source: s, index: depth}
		name := row.local(row.name())

		if depth == 0 {
			if string(name) != c.XMLRoot || tag[size-2] == '/' {
				return nil, false
			}

			row.node().model = c.xml
		} else if parent := s.nodes[depth-1].model; parent != nil {
			// Use interned model names as keys instead of retaining source strings.
			key := parent.tokens[string(name)]
			if key != "" {
				child := parent.properties[key].name
				row.node().model = parent.children[child]
				row.node().ordinal = counts[depth-1][child]
				counts[depth-1][child]++
			}
		}

		if tag[size-2] == '/' {
			s.nodes = s.nodes[:depth]
		} else if depth == len(counts) {
			counts = append(counts, make(map[string]int))
		} else {
			clear(counts[depth])
		}
	}

	if len(s.nodes) == 0 {
		return nil, true
	}

	return counts[len(s.nodes)-1], true
}

// xmlTagSize returns zero when the caret is still inside a tag.
func xmlTagSize(tag []byte) int {
	for i := 1; i < len(tag); i++ {
		switch tag[i] {
		case '>':
			return i + 1

		case '<':
			return 0

		case '"', '\'':
			n := bytes.IndexByte(tag[i+1:], tag[i])
			if n < 0 {
				return 0
			}

			i += n + 1
		}
	}

	return 0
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

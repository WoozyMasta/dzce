// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package xmlindex

import (
	"bytes"
	"encoding/xml"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/woozymasta/dzce/internal/source"
)

// Prefix tracks the open XML path up to the caret without a full parse.
func (c *Shape) Prefix(prefix []byte) (source.Cursor, bool) {
	s := Index{Buffer: source.New(prefix)}

	seen, ok := s.xmlPrefix(c)
	if !ok {
		return source.Cursor{}, false
	}

	tail := prefix[s.token.Start:]
	parent := Element{source: &s, index: len(s.nodes) - 1}

	if len(tail) == 0 {
		if parent.index < 0 {
			return source.Cursor{}, false
		}

		ptr := parent.Pointer("")
		if parent.node().model == nil {
			if ptr == "" {
				return source.Cursor{}, false
			}

			return source.Value(ptr, parent.node().text), true
		}

		return namesCursor(ptr, parent.node().model, false, seen, "", len(prefix))
	}

	if tail[0] != '<' || len(tail) > 1 && strings.ContainsRune("!/?", rune(tail[1])) {
		return source.Cursor{}, false
	}

	name, rest := xmlWord(tail[1:])
	if parent.index < 0 && len(rest) == 0 && strings.HasPrefix(c.root, name) {
		return source.Cursor{
			Part:       "element",
			Span:       source.Span{Start: s.token.Start + 1, End: len(prefix)},
			Candidates: []string{c.root},
		}, true
	}

	shape, ptr := c, ""
	if parent.index >= 0 {
		shape = parent.node().model
		if shape == nil {
			return source.Cursor{}, false
		}

		ptr = parent.Pointer("")
		if len(rest) == 0 {
			return namesCursor(ptr, shape, false, seen, name, len(prefix))
		}

		key := shape.tokens[name]
		if key == "" {
			return source.Cursor{}, false
		}

		ptr += "/" + key

		if _, single := shape.single[name]; !single {
			ptr += "/" + strconv.Itoa(seen[name])
		}

		shape = shape.children[name]
	} else if name != c.root {
		return source.Cursor{}, false
	}

	if shape == nil {
		return source.Cursor{}, false
	}

	return partialAttribute(ptr, shape, rest, len(prefix))
}

// xmlPrefix keeps only the open path.
// Closed records reuse the same stack slots
// and counters even in catalogs with thousands of sibling records.
func (s *Index) xmlPrefix(c *Shape) (map[string]int, bool) {
	var counts []map[string]int

	for pos := 0; ; {
		depth := len(s.nodes)
		i := bytes.IndexByte(s.Data[pos:], '<')

		if i < 0 {
			s.token.Start = len(s.Data)
			if depth > 0 {
				s.nodes[depth-1].text = source.Span{Start: pos, End: len(s.Data)}
			}

			break
		}

		start := pos + i
		tag := s.Data[start:]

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
			s.token.Start = start

			break
		}

		pos = start + size

		if tag[1] == '/' {
			if depth < 2 {
				return nil, false
			}

			row := Element{source: s, index: depth - 1}
			name := row.name()

			if !bytes.Equal(bytes.TrimRight(tag[2:size-1], " \t\r\n"), s.Data[name.Start:name.End]) {
				return nil, false
			}

			s.nodes = s.nodes[:depth-1]

			continue
		}

		s.nodes = append(s.nodes, node{open: source.Span{Start: start, End: pos}, parent: depth - 1})
		row := Element{source: s, index: depth}
		name := row.local(row.name())

		if depth == 0 {
			if string(name) != c.root || tag[size-2] == '/' {
				return nil, false
			}

			row.node().model = c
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

// partialAttribute consumes complete Quoted values, including literal '>' characters.
func partialAttribute(ptr string, shape *Shape, rest []byte, end int) (source.Cursor, bool) {
	seen := make(map[string]int)

	for {
		trimmed := bytes.TrimLeft(rest, " \t\n\r")
		if len(trimmed) == len(rest) {
			return source.Cursor{}, false
		}

		key, tail := xmlWord(trimmed)
		if len(tail) == 0 {
			return namesCursor(ptr, shape, true, seen, key, end)
		}

		tail, ok := bytes.CutPrefix(bytes.TrimLeft(tail, " \t\n\r"), []byte("="))
		if !ok || key == "" {
			return source.Cursor{}, false
		}

		tail = bytes.TrimLeft(tail, " \t\n\r")
		if len(tail) == 0 || tail[0] != '"' && tail[0] != '\'' {
			return source.Cursor{}, false
		}

		quote := tail[0]
		tail = tail[1:]
		i := bytes.IndexByte(tail, quote)

		if i < 0 {
			token := shape.tokens["@"+key]
			if token == "" || bytes.ContainsRune(tail, '<') {
				return source.Cursor{}, false
			}

			return source.Value(ptr+"/"+token, source.Span{Start: end - len(tail), End: end}), true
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
func (s *Index) inMarkup(offset int) bool {
	i := sort.Search(len(s.markup), func(i int) bool { return s.markup[i].End > offset })

	return i < len(s.markup) && s.markup[i].Start <= offset
}

// Cursor locates a token or insertion point in this XML revision.
func (s *Index) Cursor(offset int) (source.Cursor, bool) {
	row, ok := s.xmlAt(offset)
	if !ok {
		return source.Cursor{}, false
	}

	name := row.name()
	ptr := row.Pointer("")

	if row.index != 0 && ptr == "" {
		return source.Cursor{}, false
	}

	if offset >= name.Start && offset < name.End {
		return source.Cursor{Pointer: ptr, Part: "element", Span: name}, true
	}

	if offset < row.node().open.End {
		seen := make(map[string]int)

		for attr := range row.attributes() {
			key := row.attributeName(attr)
			seen[key]++

			if offset < attr.name.Start || offset > attr.value.End {
				continue
			}

			target := row.Pointer("@" + key)
			if target == "" {
				return source.Cursor{}, false
			}

			if offset <= attr.name.End {
				return source.Cursor{Pointer: target, Part: "attribute", Span: attr.name}, true
			}

			return source.Value(target, attr.value), true
		}

		return namesCursor(ptr, row.node().model, true, seen, "", offset)
	}

	if span, ok := row.scalar(); ok && offset >= span.Start && offset < span.End {
		return source.Value(ptr, span), true
	}

	// The decoder matched the closing name, including any namespace prefix.
	end := skipXMLSpaceBack(s.Data, row.node().End-1)
	start := end - (name.End - name.Start)

	if offset >= start && offset < end {
		return source.Cursor{Pointer: ptr, Part: "element", Span: source.Span{Start: start, End: end}}, true
	}

	if !strings.ContainsRune(" \t\r\n", rune(s.Data[offset])) || s.inMarkup(offset) {
		return source.Cursor{}, false
	}

	return namesCursor(ptr, row.node().model, false, row.presentChildren(), "", offset)
}

// namesCursor filters known names without suppressing repeatable records.
func namesCursor(
	ptr string,
	shape *Shape,
	attr bool,
	seen map[string]int,
	prefix string,
	end int,
) (source.Cursor, bool) {
	if shape == nil {
		return source.Cursor{}, false
	}

	c := source.Cursor{
		Pointer: ptr,
		Part:    "element",
		Span:    source.Span{Start: end - len(prefix), End: end},
	}
	if attr {
		c.Part = "attribute"
	}

	for _, prop := range shape.properties {
		_, single := shape.single[prop.name]
		if prop.attr != attr ||
			seen[prop.name] > 0 && (attr || single) ||
			!strings.HasPrefix(prop.name, prefix) {
			continue
		}

		c.Candidates = append(c.Candidates, prop.name)
	}

	slices.Sort(c.Candidates)

	return c, true
}

// presentChildren counts only direct children, skipping complete nested records.
func (r Element) presentChildren() map[string]int {
	seen := make(map[string]int)

	for i := r.index + 1; i < len(r.source.nodes); {
		child := Element{source: r.source, index: i}
		if child.node().parent != r.index {
			break
		}

		seen[string(child.local(child.name()))]++
		i = child.node().next

		if i == 0 {
			break
		}
	}

	return seen
}

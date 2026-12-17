// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package xmlindex

import (
	"bytes"
	"strings"

	"github.com/woozymasta/dzce/internal/source"
)

// xmlInsertions groups appended fields and records by their original parent.
type xmlInsertions map[Element]*xmlAdditions

// xmlAdditions preserves request order within the attributes and children of one parent.
type xmlAdditions struct {
	path     string   // path identifies the first request in a conflicting group.
	attrs    []string // attrs includes the separator before each new attribute.
	children []string // children contains complete scalar elements and records.
}

// group keeps one expansion per self-closing parent.
func (insertions xmlInsertions) group(parent Element, path string) *xmlAdditions {
	group := insertions[parent]
	if group == nil {
		group = &xmlAdditions{path: path}
		insertions[parent] = group
	}

	return group
}

// add accepts only missing fields. All checks use the original parent.
func (group *xmlAdditions) add(parent Element, field property, edit xmlEdit) error {
	if edit.text == "" && field.requiresValue() {
		return source.ErrPatchValue
	}

	change, err := edit.replacement(source.Span{}, false)
	if err != nil {
		return err
	}

	if field.attr {
		if _, exists := parent.attribute(field.name); exists {
			return source.ErrPatchConflict
		}

		group.attrs = append(group.attrs, parent.newAttribute(field.name, change.Value))

		return nil
	}

	if parent.node().text.End != 0 {
		return source.ErrPatchConflict
	}

	for range parent.Children(field.name) {
		return source.ErrPatchConflict
	}

	group.children = append(group.children, "<"+field.name+">"+change.Value+"</"+field.name+">")

	return nil
}

// newAttribute reuses the last attribute's spacing, assignment and quote style.
func (r Element) newAttribute(name, value string) string {
	data := r.source.Data
	end := r.name().End
	separator, assignment := " ", `="`

	for attr := range r.attributes() {
		separator = string(data[end:attr.name.Start])
		assignment = string(data[attr.name.End:attr.value.Start])
		end = attr.value.End + 1
	}

	if separator == "" {
		separator = " "
	}

	return separator + name + assignment + value + assignment[len(assignment)-1:]
}

// appendChanges emits at most two splices, one in the start tag and one before the end tag.
func (group *xmlAdditions) appendChanges(changes []source.Change, parent Element) []source.Change {
	node := parent.node()
	data := parent.source.Data
	empty := node.open.End == node.End
	end := node.open.End - 1

	if empty {
		end--
	}

	attrPos := skipXMLSpaceBack(data, end)
	attrs := strings.Join(group.attrs, "")

	if empty && len(group.children) != 0 {
		name := parent.name()
		body := strings.Join(group.children, "")
		value := attrs + ">" + body + "</" + string(data[name.Start:name.End]) + ">"

		return append(changes, source.Change{
			Path:  group.path,
			Span:  source.Span{Start: attrPos, End: node.End},
			Value: value,
		})
	}

	if attrs != "" {
		changes = append(changes, source.Change{
			Path:  group.path,
			Span:  source.Span{Start: attrPos, End: attrPos},
			Value: attrs,
		})
	}

	if len(group.children) != 0 {
		pos, separator := parent.childInsertion()
		changes = append(changes, source.Change{
			Path:  group.path,
			Span:  source.Span{Start: pos, End: pos},
			Value: separator + strings.Join(group.children, separator),
		})
	}

	return changes
}

// childInsertion locates the end of the body and reuses a sibling's indentation.
func (r Element) childInsertion() (int, string) {
	data := r.source.Data
	node := r.node()

	if node.open.End == node.End {
		return node.open.End - 2, ""
	}

	closePos := node.open.End + bytes.LastIndexByte(data[node.open.End:node.End], '<')
	pos := skipXMLSpaceBack(data, closePos)

	if r.index+1 < node.next {
		start := r.source.nodes[r.index+1].open.Start
		space := data[skipXMLSpaceBack(data, start):start]

		return pos, lastXMLIndent(space)
	}

	trailing := data[pos:closePos]
	if bytes.ContainsAny(trailing, "\r\n") {
		return pos, lastXMLIndent(trailing) + "\t"
	}

	return pos, string(trailing)
}

// lastXMLIndent keeps only the last line break and its indentation.
func lastXMLIndent(space []byte) string {
	i := bytes.LastIndexAny(space, "\r\n")
	if i < 0 {
		return string(space)
	}

	if i > 0 && space[i] == '\n' && space[i-1] == '\r' {
		i--
	}

	return string(space[i:])
}

// skipXMLSpaceBack stops at the preceding non-layout byte.
func skipXMLSpaceBack(data []byte, pos int) int {
	return len(bytes.TrimRight(data[:pos], " \t\r\n"))
}

// removeElement refuses to discard nested content, comments or extension attributes.
func (r Element) removeElement(path string) (source.Change, error) {
	data := r.source.Data
	node := r.node()

	if node.next != r.index+1 || node.text.End < 0 {
		return source.Change{}, source.ErrPatchConflict
	}

	for range r.attributes() {
		return source.Change{}, source.ErrPatchConflict
	}

	if node.open.End != node.End {
		body := data[node.open.End:node.End]
		body = body[:bytes.LastIndexByte(body, '<')]
		body = bytes.Trim(body, " \t\r\n")

		// A single CDATA token accounts for its own markup.
		// Any other markup here belongs to a comment, directive or processing instruction.
		if bytes.ContainsRune(body, '<') &&
			!bytes.Equal(body, data[node.text.Start:node.text.End]) {
			return source.Change{}, source.ErrPatchConflict
		}
	}

	return r.removal(path), nil
}

// removal also removes a preceding indentation line when present.
func (r Element) removal(path string) source.Change {
	node := r.node()
	data := r.source.Data
	start := node.open.Start
	space := data[skipXMLSpaceBack(data, start):start]

	if bytes.ContainsAny(space, "\r\n") {
		start -= len(lastXMLIndent(space))
	}

	return source.Change{Path: path, Span: source.Span{Start: start, End: node.End}}
}

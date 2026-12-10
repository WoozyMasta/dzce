// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"bytes"
	"strings"
)

// xmlInsertions groups appended fields and records by their original parent.
type xmlInsertions map[xmlRef]*xmlAdditions

// xmlAdditions preserves request order within the attributes and children of one parent.
type xmlAdditions struct {
	path     string   // path identifies the first request in a conflicting group.
	attrs    []string // attrs includes the separator before each new attribute.
	children []string // children contains complete scalar elements and records.
}

// group keeps one expansion per self-closing parent.
func (insertions xmlInsertions) group(parent xmlRef, path string) *xmlAdditions {
	group := insertions[parent]
	if group == nil {
		group = &xmlAdditions{path: path}
		insertions[parent] = group
	}

	return group
}

// add accepts only missing fields. All checks use the original parent.
func (group *xmlAdditions) add(parent xmlRef, field xmlProperty, edit XMLEdit) error {
	if edit.Value == "" && field.requiresValue() {
		return ErrXMLPatchValue
	}

	change, err := edit.replacement(sourceSpan{}, false)
	if err != nil {
		return err
	}

	if field.attr {
		if _, exists := parent.attribute(field.name); exists {
			return ErrXMLPatchConflict
		}

		group.attrs = append(group.attrs, parent.newAttribute(field.name, change.value))

		return nil
	}

	if parent.node().text.end != 0 {
		return ErrXMLPatchConflict
	}

	for range parent.children(field.name) {
		return ErrXMLPatchConflict
	}

	group.children = append(group.children, "<"+field.name+">"+change.value+"</"+field.name+">")

	return nil
}

// newAttribute reuses the last attribute's spacing, assignment and quote style.
func (r xmlRef) newAttribute(name, value string) string {
	data := r.source.data
	end := r.name().end
	separator, assignment := " ", `="`

	for attr := range r.attributes() {
		separator = string(data[end:attr.name.start])
		assignment = string(data[attr.name.end:attr.value.start])
		end = attr.value.end + 1
	}

	if separator == "" {
		separator = " "
	}

	return separator + name + assignment + value + assignment[len(assignment)-1:]
}

// appendChanges emits at most two splices, one in the start tag and one before the end tag.
func (group *xmlAdditions) appendChanges(changes []xmlReplacement, parent xmlRef) []xmlReplacement {
	node := parent.node()
	data := parent.source.data
	empty := node.open.end == node.end
	end := node.open.end - 1

	if empty {
		end--
	}

	attrPos := skipXMLSpaceBack(data, end)
	attrs := strings.Join(group.attrs, "")

	if empty && len(group.children) != 0 {
		name := parent.name()
		body := strings.Join(group.children, "")
		value := attrs + ">" + body + "</" + string(data[name.start:name.end]) + ">"

		return append(changes, xmlReplacement{
			path:  group.path,
			span:  sourceSpan{start: attrPos, end: node.end},
			value: value,
		})
	}

	if attrs != "" {
		changes = append(changes, xmlReplacement{
			path:  group.path,
			span:  sourceSpan{start: attrPos, end: attrPos},
			value: attrs,
		})
	}

	if len(group.children) != 0 {
		pos, separator := parent.childInsertion()
		changes = append(changes, xmlReplacement{
			path:  group.path,
			span:  sourceSpan{start: pos, end: pos},
			value: separator + strings.Join(group.children, separator),
		})
	}

	return changes
}

// childInsertion locates the end of the body and reuses a sibling's indentation.
func (r xmlRef) childInsertion() (int, string) {
	data := r.source.data
	node := r.node()

	if node.open.end == node.end {
		return node.open.end - 2, ""
	}

	closePos := node.open.end + bytes.LastIndexByte(data[node.open.end:node.end], '<')
	pos := skipXMLSpaceBack(data, closePos)

	if r.index+1 < node.next {
		start := r.source.nodes[r.index+1].open.start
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
func (r xmlRef) removeElement(path string) (xmlReplacement, error) {
	data := r.source.data
	node := r.node()

	if node.next != r.index+1 || node.text.end < 0 {
		return xmlReplacement{}, ErrXMLPatchConflict
	}

	for range r.attributes() {
		return xmlReplacement{}, ErrXMLPatchConflict
	}

	if node.open.end != node.end {
		body := data[node.open.end:node.end]
		body = body[:bytes.LastIndexByte(body, '<')]
		body = bytes.Trim(body, " \t\r\n")

		// A single CDATA token accounts for its own markup.
		// Any other markup here belongs to a comment, directive or processing instruction.
		if bytes.ContainsRune(body, '<') &&
			!bytes.Equal(body, data[node.text.start:node.text.end]) {
			return xmlReplacement{}, ErrXMLPatchConflict
		}
	}

	return r.removal(path), nil
}

// removal also removes a preceding indentation line when present.
func (r xmlRef) removal(path string) xmlReplacement {
	node := r.node()
	data := r.source.data
	start := node.open.start
	space := data[skipXMLSpaceBack(data, start):start]

	if bytes.ContainsAny(space, "\r\n") {
		start -= len(lastXMLIndent(space))
	}

	return xmlReplacement{path: path, span: sourceSpan{start: start, end: node.end}}
}

// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// jsonGroup collects one container's changes at original slot boundaries.
type jsonGroup struct {
	insert    map[int][]string // insert holds values before a slot, including appends.
	remove    map[int]bool     // remove marks original entries to skip.
	path      string           // path identifies a request in conflict errors.
	dashAdded bool             // dashAdded distinguishes a literal object key from repeated array appends.
}

// planJSON leaves existing values and their key spellings untouched unless targeted.
func (d *Document) planJSON(edits []Edit) ([]replacement, error) {
	var changes []replacement

	groups := make(map[*jsonNode]*jsonGroup)

	for _, edit := range edits {
		target, err := d.source.json.resolve(edit.Path, edit.Op == Add, d.format.schema().strict())
		if err != nil {
			return nil, fmt.Errorf("patch %q: %w", edit.Path, err)
		}

		parent, i := target.parent, target.index
		if err := target.checkJSONEdit(edit); err != nil {
			return nil, fmt.Errorf("patch %q: %w", edit.Path, err)
		}

		value := string(bytes.TrimSpace(edit.Value))
		if edit.Op == Replace || edit.Op == "" {
			changes = append(changes, replacement{span: parent.children[i].span, path: edit.Path, value: value})

			continue
		}

		group := groups[parent]
		if group == nil {
			group = &jsonGroup{insert: make(map[int][]string), remove: make(map[int]bool), path: edit.Path}
			groups[parent] = group
		}

		if edit.Op == Remove {
			group.remove[i] = true

			continue
		}

		if parent.kind == '{' {
			key, err := json.Marshal(target.name)
			if err != nil {
				return nil, fmt.Errorf("encode key: %w", err)
			}

			value = string(key) + parent.colon(d.source.data) + value
		}

		if parent.kind == '{' && target.name == "-" {
			if group.dashAdded {
				return nil, fmt.Errorf("%w: %q", ErrPatchConflict, edit.Path)
			}

			group.dashAdded = true
		}

		group.insert[i] = append(group.insert[i], value)
	}

	for parent, g := range groups {
		changes = g.appendChanges(changes, parent, d.source.data)
	}

	return changes, nil
}

// checkJSONEdit checks only the affected model branch.
// Existing extensions may survive an unrelated patch.
// RawMessage fields have no fixed shape.
func (target jsonTarget) checkJSONEdit(edit Edit) error {
	model := target.model
	if model == nil || edit.Op == Remove {
		return nil
	}

	s := validationSource{data: edit.Value}
	findings := s.walkJSON("", model, func([]byte, sourceSpan) {})

	if len(findings) != 0 {
		return fmt.Errorf("%w: %s", ErrPatchValue, findings[0].Message)
	}

	return nil
}

// start includes the key when the value is an object member.
func (n *jsonNode) start() int {
	if n.key.end > 0 {
		return n.key.start
	}

	return n.span.start
}

// colon reuses the first key's spacing for additions to an object.
func (n *jsonNode) colon(data []byte) string {
	if len(n.children) == 0 {
		return ":"
	}

	child := n.children[0]

	return string(data[child.key.end:child.span.start])
}

// appendChanges replaces only the gaps between surviving entries.
// Adjacent removals share a comma, including at the end of a container.
func (g *jsonGroup) appendChanges(changes []replacement, n *jsonNode, data []byte) []replacement {
	children := n.children
	start, end := n.span.start+1, n.span.end-1

	if len(children) == 0 {
		return append(
			changes,
			replacement{
				span:  sourceSpan{start: start, end: start},
				value: strings.Join(g.insert[0], ","),
				path:  g.path,
			},
		)
	}

	prefix := string(data[start:children[0].start()])
	suffix := string(data[children[len(children)-1].span.end:end])
	separator := "," + prefix

	if len(children) > 1 {
		separator = string(data[children[0].span.end:children[1].start()])
	}

	left := -1

	var added []string

	for i := 0; i <= len(children); i++ {
		added = append(added, g.insert[i]...)
		if g.remove[i] {
			continue
		}

		if i != left+1 || len(added) > 0 {
			from, to := start, end
			before, after := prefix, suffix

			if left >= 0 {
				from = children[left].span.end
				before = separator
			}

			if i < len(children) {
				to = children[i].start()
				after = separator
			}

			if len(added) == 0 {
				// Keep just one separator for the two surviving neighbors.
				if i < len(children) {
					after = ""
				} else if left >= 0 {
					before = ""
				}
			}

			changes = append(changes, replacement{
				span: sourceSpan{start: from, end: to}, path: g.path,
				value: before + strings.Join(added, separator) + after,
			})
		}

		left = i
		added = added[:0]
	}

	return changes
}

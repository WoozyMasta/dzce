// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package jsonindex

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/woozymasta/dzce/internal/source"
)

// jsonGroup collects one container's changes at original slot boundaries.
type jsonGroup struct {
	insert    map[int][]string // insert holds values before a slot, including appends.
	remove    map[int]bool     // remove marks original entries to skip.
	path      string           // path identifies a request in conflict errors.
	dashAdded bool             // dashAdded distinguishes a literal object key from repeated array appends.
}

// Plan leaves existing values and their key spellings untouched unless targeted.
func (s *Index) Plan(edits []source.Edit) ([]source.Change, error) {
	var changes []source.Change

	groups := make(map[*node]*jsonGroup)

	for _, edit := range edits {
		target, err := s.json.resolve(edit.Path, edit.Op == source.Add, s.shape)
		if err != nil {
			return nil, fmt.Errorf("patch %q: %w", edit.Path, err)
		}

		parent, i := target.parent, target.index
		if err := target.checkJSONEdit(edit); err != nil {
			return nil, fmt.Errorf("patch %q: %w", edit.Path, err)
		}

		value := string(bytes.TrimSpace(edit.Value))
		if edit.Op == source.Replace {
			changes = append(changes, source.Change{
				Span:  parent.children[i].span,
				Path:  edit.Path,
				Value: value,
			})

			continue
		}

		group := groups[parent]
		if group == nil {
			group = &jsonGroup{insert: make(map[int][]string), remove: make(map[int]bool), path: edit.Path}
			groups[parent] = group
		}

		if edit.Op == source.Remove {
			group.remove[i] = true

			continue
		}

		if parent.kind == '{' {
			key, err := json.Marshal(target.name)
			if err != nil {
				return nil, fmt.Errorf("encode key: %w", err)
			}

			value = string(key) + parent.colon(s.Data) + value
		}

		if parent.kind == '{' && target.name == "-" {
			if group.dashAdded {
				return nil, fmt.Errorf("%w: %q", source.ErrPatchConflict, edit.Path)
			}

			group.dashAdded = true
		}

		group.insert[i] = append(group.insert[i], value)
	}

	for parent, g := range groups {
		changes = g.appendChanges(changes, parent, s.Data)
	}

	return changes, nil
}

// checkJSONEdit checks only the affected model branch.
// Existing extensions may survive an unrelated patch.
// RawMessage fields have no fixed shape.
func (target jsonTarget) checkJSONEdit(edit source.Edit) error {
	shape := target.model
	if shape == nil || edit.Op == source.Remove {
		return nil
	}

	s := Index{Buffer: source.New(edit.Value)}
	findings := s.Walk("", shape, nil)

	if len(findings) != 0 {
		return fmt.Errorf("%w: %s", source.ErrPatchValue, findings[0].Message)
	}

	return nil
}

// start includes the key when the value is an object member.
func (n *node) start() int {
	if n.key.End > 0 {
		return n.key.Start
	}

	return n.span.Start
}

// colon reuses the first key's spacing for additions to an object.
func (n *node) colon(data []byte) string {
	if len(n.children) == 0 {
		return ":"
	}

	child := n.children[0]

	return string(data[child.key.End:child.span.Start])
}

// appendChanges replaces only the gaps between surviving entries.
// Adjacent removals share a comma, including at the end of a container.
func (g *jsonGroup) appendChanges(changes []source.Change, n *node, data []byte) []source.Change {
	children := n.children
	start, end := n.span.Start+1, n.span.End-1

	if len(children) == 0 {
		return append(
			changes,
			source.Change{
				Span:  source.Span{Start: start, End: start},
				Value: strings.Join(g.insert[0], ","),
				Path:  g.path,
			},
		)
	}

	prefix := string(data[start:children[0].start()])
	suffix := string(data[children[len(children)-1].span.End:end])
	separator := "," + prefix

	if len(children) > 1 {
		separator = string(data[children[0].span.End:children[1].start()])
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
				from = children[left].span.End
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

			changes = append(changes, source.Change{
				Span:  source.Span{Start: from, End: to},
				Path:  g.path,
				Value: before + strings.Join(added, separator) + after,
			})
		}

		left = i
		added = added[:0]
	}

	return changes
}

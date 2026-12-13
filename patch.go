// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	// Replace updates an existing value. It is the default operation.
	Replace PatchOp = "replace"
	// Add inserts a missing field or inserts an array entry before an original index.
	Add PatchOp = "add"
	// Remove deletes an existing field or array entry.
	Remove PatchOp = "remove"
)

// PatchOp selects a source edit operation.
type PatchOp string

// Edit addresses a model field in the original document.
//
// Array additions accept the original length or "-" for append.
// Parents must already exist.
type Edit struct {
	// Path is a JSON Pointer using model names and zero-based indices.
	Path string `json:"path"`

	// Op defaults to [Replace].
	Op PatchOp `json:"op,omitempty"`

	// Value is one JSON value. Omit for [Remove].
	// XML also accepts scalar strings for lexical forms, such as a weather toggle spelled "yes".
	Value json.RawMessage `json:"value,omitempty"`
}

// TextEdit replaces a half-open range of original source bytes.
type TextEdit struct {
	// Text contains the encoded replacement. Empty text deletes the range.
	Text string `json:"text"`

	// Span is relative to the unchanged document.
	Span Span `json:"span"`
}

// replacement retains the pointer until conflict checking completes.
type replacement struct {
	value string     // value is encoded for the destination.
	path  string     // path identifies a conflicting request.
	span  sourceSpan // span is independent of request order.
}

// Plan returns non-overlapping edits in ascending source order.
// Apply from last to first when modifying an editor buffer in place.
func (d *Document) Plan(edits ...Edit) ([]TextEdit, error) {
	changes, _, err := d.prepare(edits)
	if err != nil {
		return nil, err
	}

	out := make([]TextEdit, len(changes))
	for i, c := range changes {
		out[i] = TextEdit{Span: Span{Start: c.span.start, End: c.span.end}, Text: c.value}
	}

	return out, nil
}

// Patch applies a batch atomically and returns independent bytes.
//
// Only the result must decode, so a patch can repair invalid typed values.
// Use [Document.Validate] separately to check CE rules.
func (d *Document) Patch(edits ...Edit) ([]byte, error) {
	_, out, err := d.prepare(edits)

	return out, err
}

// PatchFile applies [Document.Patch] and atomically replaces an existing file.
// The path is explicit because a document's diagnostic label may be virtual.
// It returns [ErrPatchConflict] if the bytes changed since parsing.
// Serialize concurrent writers externally. The comparison and rename are separate operations.
func (d *Document) PatchFile(path string, edits ...Edit) error {
	data, err := d.Patch(edits...)
	if err != nil {
		return err
	}

	if err := writeRevision(path, data, d.source.data); err != nil {
		return fmt.Errorf("patch file %q: %w", path, err)
	}

	return nil
}

// prepare validates the whole batch before exposing any text or edits.
func (d *Document) prepare(edits []Edit) ([]replacement, []byte, error) {
	seen := make(map[string]bool, len(edits))
	for _, edit := range edits {
		appendItem := edit.Op == Add && strings.HasSuffix(edit.Path, "/-")
		if seen[edit.Path] && !appendItem {
			return nil, nil, fmt.Errorf("%w: %q", ErrPatchConflict, edit.Path)
		}

		seen[edit.Path] = true
		if err := edit.check(); err != nil {
			return nil, nil, fmt.Errorf("patch %q: %w", edit.Path, err)
		}
	}

	var (
		changes []replacement
		err     error
	)

	if d.format.xml != nil {
		changes, err = planXMLEdits(d.source.xmlRoot(), edits)
	} else {
		changes, err = d.planJSON(edits)
	}

	if err != nil {
		return nil, nil, err
	}

	out, err := applyReplacements(d.source.data, changes)
	if err != nil {
		return nil, nil, err
	}

	if _, err := d.format.decode(out); err != nil {
		return nil, nil, fmt.Errorf("%w: %w", ErrPatchValue, err)
	}

	return changes, out, nil
}

// check rejects malformed operations independently of the destination format.
func (e Edit) check() error {
	if !utf8.ValidString(e.Path) || !strings.HasPrefix(e.Path, "/") {
		return ErrPatchPath
	}

	switch e.Op {
	case "", Replace, Add:
		if !validJSONValue(e.Value) {
			return ErrPatchValue
		}

	case Remove:
		if e.Value != nil {
			return ErrPatchValue
		}

	default:
		return fmt.Errorf("%w: operation %q", ErrPatchValue, e.Op)
	}

	return nil
}

// applyReplacements copies untouched ranges once in source order.
func applyReplacements(data []byte, changes []replacement) ([]byte, error) {
	slices.SortFunc(changes, func(a, b replacement) int {
		return cmp.Compare(a.span.start, b.span.start)
	})

	size := len(data)
	pos := 0

	for i, change := range changes {
		if change.span.start < pos || (i > 0 && change.span.start == changes[i-1].span.start) {
			return nil, fmt.Errorf("%w: %q and %q", ErrPatchConflict, changes[i-1].path, change.path)
		}

		size += len(change.value) - (change.span.end - change.span.start)
		pos = change.span.end
	}

	out := make([]byte, 0, size)
	pos = 0

	for _, change := range changes {
		out = append(out, data[pos:change.span.start]...)
		out = append(out, change.value...)
		pos = change.span.end
	}

	return append(out, data[pos:]...), nil
}

// pointerToken encodes a JSON property as a single reference token.
func pointerToken(name string) string {
	return strings.ReplaceAll(strings.ReplaceAll(name, "~", "~0"), "/", "~1")
}

// arrayIndex accepts only canonical nonnegative decimal indices.
func arrayIndex(token string) (int, error) {
	index, err := strconv.Atoi(token)
	if err != nil || index < 0 || strconv.Itoa(index) != token {
		return 0, ErrPatchPath
	}

	return index, nil
}

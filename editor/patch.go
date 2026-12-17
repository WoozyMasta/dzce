// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package editor

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/woozymasta/dzce/internal/fileio"
	"github.com/woozymasta/dzce/internal/revision"
	"github.com/woozymasta/dzce/internal/source"
	"github.com/woozymasta/dzce/internal/xmlindex"
)

const (
	// Replace updates an existing value. It is the default operation.
	Replace PatchOp = source.Replace
	// Add inserts a missing field or inserts an array entry before an original index.
	Add PatchOp = source.Add
	// Remove deletes an existing field or array entry.
	Remove PatchOp = source.Remove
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

// Plan returns non-overlapping edits in ascending source order.
// Apply from last to first when modifying an editor buffer in place.
func (d *Document) Plan(edits ...Edit) ([]TextEdit, error) {
	changes, _, err := d.prepare(edits)
	if err != nil {
		return nil, err
	}

	out := make([]TextEdit, len(changes))
	for i, c := range changes {
		out[i] = TextEdit{Span: Span(c.Span), Text: c.Value}
	}

	return out, nil
}

// Patch applies a batch atomically and returns independent bytes.
//
// Only the result must decode, so a patch can repair invalid typed values.
// Check the patched bytes with the validate package to enforce CE rules.
func (d *Document) Patch(edits ...Edit) ([]byte, error) {
	_, out, err := d.prepare(edits)

	return out, err
}

// PatchFile applies [Document.Patch] and atomically replaces an existing file.
//
// The path is explicit because a document's diagnostic label may be virtual.
// It returns [ErrPatchConflict] if the bytes changed since parsing.
// Serialize concurrent writers externally. The comparison and rename are separate operations.
func (d *Document) PatchFile(path string, edits ...Edit) error {
	data, err := d.Patch(edits...)
	if err != nil {
		return err
	}

	if err := fileio.WriteRevision(path, data, (*revision.Snapshot)(d).Buffer().Data); err != nil {
		if errors.Is(err, fileio.ErrChanged) {
			return fmt.Errorf("%w: %w", ErrPatchConflict, err)
		}

		return fmt.Errorf("patch file %q: %w", path, err)
	}

	return nil
}

// prepare validates the whole batch before exposing any text or edits.
func (d *Document) prepare(edits []Edit) ([]source.Change, []byte, error) {
	seen := make(map[string]bool, len(edits))
	batch := make([]source.Edit, len(edits))

	for i, edit := range edits {
		if edit.Op == "" {
			edit.Op = Replace
		}

		appendItem := edit.Op == Add && strings.HasSuffix(edit.Path, "/-")
		if seen[edit.Path] && !appendItem {
			return nil, nil, fmt.Errorf("%w: %q", ErrPatchConflict, edit.Path)
		}

		seen[edit.Path] = true
		if err := edit.check(); err != nil {
			return nil, nil, fmt.Errorf("patch %q: %w", edit.Path, err)
		}

		batch[i] = source.Edit{Path: edit.Path, Op: string(edit.Op), Value: edit.Value}
	}

	var (
		changes []source.Change
		err     error
	)

	s := (*revision.Snapshot)(d)

	if x := s.XML(); x != nil {
		changes, err = xmlindex.Plan(x.Root(), batch)
	} else {
		j := s.JSON()
		changes, err = j.Plan(batch)
	}

	if err != nil {
		return nil, nil, err
	}

	out, err := source.Apply(s.Buffer().Data, changes)
	if err != nil {
		return nil, nil, err
	}

	if _, err := d.Kind().Decode(out); err != nil {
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
	case Replace, Add:
		if !source.ValidJSON(e.Value) {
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

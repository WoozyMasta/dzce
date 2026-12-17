// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package source

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

const (
	// Replace changes an existing value.
	Replace = "replace"
	// Add inserts a field or array entry.
	Add = "add"
	// Remove deletes an existing value.
	Remove = "remove"
)

// ErrPatchPath reports an invalid field or record path or a missing target.
var ErrPatchPath = errors.New("invalid patch path")

// ErrPatchConflict reports ambiguous targets, conflicting edits or a stale file revision.
var ErrPatchConflict = errors.New("ambiguous patch target")

// ErrPatchValue reports an invalid operation or a value that cannot be represented or decoded.
var ErrPatchValue = errors.New("invalid patch value")

// Change retains the pointer until conflict checking completes.
type Change struct {
	Value string // Value is encoded for the destination.
	Path  string // Path identifies a conflicting request.
	Span  Span   // Span is independent of request order.
}

// Edit carries a checked operation to the native format planner.
type Edit struct {
	Path  string          // Path is relative to the original document.
	Op    string          // Op is replace, add or remove.
	Value json.RawMessage // Value is absent on removal.
}

// Cursor describes a native token before schema value completion.
type Cursor struct {
	Pointer    string   // Pointer identifies the model field.
	Part       string   // Part identifies a name or value.
	Candidates []string // Candidates are native field names.
	Span       Span     // Span is the replacement range.
}

// Value marks a scalar token for completion.
func Value(pointer string, span Span) Cursor {
	return Cursor{Pointer: pointer, Part: "value", Span: span}
}

// Apply copies untouched ranges once in source order.
func Apply(data []byte, changes []Change) ([]byte, error) {
	slices.SortFunc(changes, func(a, b Change) int {
		return cmp.Compare(a.Span.Start, b.Span.Start)
	})

	size := len(data)
	pos := 0

	for i, change := range changes {
		if change.Span.Start < pos ||
			(i > 0 && change.Span.Start == changes[i-1].Span.Start) {
			return nil, fmt.Errorf(
				"%w: %q and %q",
				ErrPatchConflict, changes[i-1].Path, change.Path,
			)
		}

		size += len(change.Value) - (change.Span.End - change.Span.Start)
		pos = change.Span.End
	}

	out := make([]byte, 0, size)
	pos = 0

	for _, change := range changes {
		out = append(out, data[pos:change.Span.Start]...)
		out = append(out, change.Value...)
		pos = change.Span.End
	}

	return append(out, data[pos:]...), nil
}

// PointerToken encodes a JSON property as a single reference token.
func PointerToken(name string) string {
	return strings.ReplaceAll(strings.ReplaceAll(name, "~", "~0"), "/", "~1")
}

// ArrayIndex accepts only canonical nonnegative decimal indices.
func ArrayIndex(token string) (int, error) {
	index, err := strconv.Atoi(token)
	if err != nil || index < 0 || strconv.Itoa(index) != token {
		return 0, ErrPatchPath
	}

	return index, nil
}

// SplitPointer takes one escaped token and leaves the next leading slash.
func SplitPointer(pointer string) (string, string) {
	token, _, _ := strings.Cut(pointer[1:], "/")

	return token, pointer[len(token)+1:]
}

// ValidJSON rejects malformed Unicode before encoding/json can replace it.
func ValidJSON(raw []byte) bool {
	return utf8.Valid(raw) && json.Valid(raw) && ValidSurrogates(raw)
}

// ValidSurrogates scans syntax-checked JSON before encoding/xml
// can persist a replacement character introduced by encoding/json.
func ValidSurrogates(raw []byte) bool {
	for len(raw) > 0 {
		i := bytes.IndexByte(raw, '\\')
		if i < 0 {
			return true
		}

		raw = raw[i+1:]
		if raw[0] != 'u' {
			raw = raw[1:]

			continue
		}

		// json.Unmarshal already checked that each escape has four hex digits.
		first, _ := strconv.ParseUint(string(raw[1:5]), 16, 16)
		raw = raw[5:]

		if !utf16.IsSurrogate(rune(first)) {
			continue
		}

		if !bytes.HasPrefix(raw, []byte(`\u`)) {
			return false
		}

		second, _ := strconv.ParseUint(string(raw[2:6]), 16, 16)
		if utf16.DecodeRune(rune(first), rune(second)) == utf8.RuneError {
			return false
		}

		raw = raw[6:]
	}

	return true
}

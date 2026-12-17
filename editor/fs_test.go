// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package editor_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/woozymasta/dzce"
	"github.com/woozymasta/dzce/editor"
	"github.com/woozymasta/dzce/internal/testutil"
)

// TestPatchFile preserves source layout and refuses stale or missing destinations.
func TestPatchFile(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name, input, want, pointer string
	}{
		{
			name:    "types.xml",
			input:   `<types><!-- keep --><type name='A'><min>1</min></type></types>`,
			want:    `<types><!-- keep --><type name='A'><min>2</min></type></types>`,
			pointer: "/type/0/min",
		},
		{
			name:    "cfggameplay.json",
			input:   `{"extra":1e0, "version" : 1}`,
			want:    `{"extra":1e0, "version" : 2}`,
			pointer: "/version",
		},
	} {
		doc, err := editor.Parse(dzce.KindUnknown, tc.name, []byte(tc.input))
		if err != nil {
			t.Fatal(err)
		}

		dir := t.TempDir()
		path := filepath.Join(dir, tc.name)
		edit := editor.Edit{Path: tc.pointer, Value: []byte("2")}

		if err := doc.PatchFile(path, edit); !errors.Is(err, os.ErrNotExist) {
			t.Fatal(err)
		}

		testutil.WriteFile(t, path, tc.input)

		if err := doc.PatchFile(path, edit); err != nil {
			t.Fatal(err)
		}

		edit.Value = []byte("3")
		if err := doc.PatchFile(path, edit); !errors.Is(err, editor.ErrPatchConflict) {
			t.Fatal(err)
		}

		if data, err := os.ReadFile(path); err != nil || string(data) != tc.want {
			t.Fatal(string(data), err)
		}

		if entries, err := os.ReadDir(dir); err != nil || len(entries) != 1 {
			t.Fatal(entries, err)
		}
	}
}

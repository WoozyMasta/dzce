// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// TestPatchFile preserves source layout and refuses stale or missing destinations.
func TestPatchFile(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name, input, want, pointer string
	}{
		{
			"types.xml",
			`<types><!-- keep --><type name='A'><min>1</min></type></types>`,
			`<types><!-- keep --><type name='A'><min>2</min></type></types>`,
			"/type/0/min",
		},
		{"cfggameplay.json", `{"extra":1e0, "version" : 1}`, `{"extra":1e0, "version" : 2}`, "/version"},
	} {
		doc, err := ParseDocument(KindUnknown, tc.name, []byte(tc.input))
		if err != nil {
			t.Fatal(err)
		}

		dir := t.TempDir()
		path := filepath.Join(dir, tc.name)
		edit := Edit{Path: tc.pointer, Value: []byte("2")}

		if err := doc.PatchFile(path, edit); !errors.Is(err, os.ErrNotExist) {
			t.Fatal(err)
		}

		writeTestFile(t, path, tc.input)

		if err := doc.PatchFile(path, edit); err != nil {
			t.Fatal(err)
		}

		edit.Value = []byte("3")
		if err := doc.PatchFile(path, edit); !errors.Is(err, ErrPatchConflict) {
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

// TestWriteFileAtomicReplacesAndPreservesPermissions checks file mode retention on replacement.
func TestWriteFileAtomicReplacesAndPreservesPermissions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	// #nosec G306 -- Use a mode distinct from the 0600 default to detect permission resets.
	if err := os.WriteFile(path, []byte("old"), 0o640); err != nil {
		t.Fatalf("WriteFile() error: %v", err)
	}

	before, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat() before write error: %v", err)
	}

	if err = writeFileAtomic(path, []byte("new config")); err != nil {
		t.Fatalf("writeFileAtomic() error: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error: %v", err)
	}

	if string(data) != "new config" {
		t.Fatalf("file content = %q, want %q", data, "new config")
	}

	after, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat() after write error: %v", err)
	}

	if after.Mode().Perm() != before.Mode().Perm() {
		t.Fatalf("file permissions = %04o, want %04o", after.Mode().Perm(), before.Mode().Perm())
	}

	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatalf("ReadDir() error: %v", err)
	}

	if len(entries) != 1 || entries[0].Name() != filepath.Base(path) {
		t.Fatalf("directory entries after write = %v, want only %q", entries, filepath.Base(path))
	}
}

// TestWriteFileAtomicCreatesWithPrivatePermissions compares modes with a private reference file.
func TestWriteFileAtomicCreatesWithPrivatePermissions(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "new.json")

	if err := writeFileAtomic(path, []byte("new")); err != nil {
		t.Fatalf("writeFileAtomic() error: %v", err)
	}

	referencePath := filepath.Join(dir, "reference.json")
	if err := os.WriteFile(referencePath, []byte("reference"), 0o600); err != nil {
		t.Fatalf("WriteFile() reference error: %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat() error: %v", err)
	}

	referenceInfo, err := os.Stat(referencePath)
	if err != nil {
		t.Fatalf("Stat() reference error: %v", err)
	}

	if info.Mode().Perm() != referenceInfo.Mode().Perm() {
		t.Fatalf(
			"file permissions = %04o, want os.WriteFile(0600) behavior %04o",
			info.Mode().Perm(), referenceInfo.Mode().Perm(),
		)
	}
}

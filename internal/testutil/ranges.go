// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package testutil

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/woozymasta/dzce/diagnostic"
)

// CheckRange verifies the rule and the document containing the offending field.
func CheckRange(t *testing.T, d *diagnostic.Finding, code diagnostic.Code, file, want string) {
	t.Helper()

	if d.Code != code || filepath.Base(d.Path) != file {
		t.Fatalf("expected %s in %s, got %+v", diagnostic.Token(code), file, d)
	}

	CheckSpan(t, d.Path, d.Start, d.End, want)
}

// CheckSpan checks primary and related positions against the original file.
func CheckSpan(t *testing.T, path string, start, end diagnostic.Position, want string) {
	t.Helper()

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if start.File != path || end.File != path ||
		start.Line < 1 || end.Line < start.Line ||
		start.Offset < 0 || end.Offset < start.Offset || end.Offset > len(raw) ||
		string(raw[start.Offset:end.Offset]) != want ||
		(want == "" && end.Offset != len(raw)) {
		t.Fatalf("expected %q in %s, got %+v to %+v", want, path, start, end)
	}
}

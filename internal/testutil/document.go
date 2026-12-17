// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package testutil

import (
	"bytes"
	"testing"

	"github.com/woozymasta/dzce"
	"github.com/woozymasta/dzce/editor"
)

// CheckDocumentRoundTrip compares model JSON after a complete native regeneration.
func CheckDocumentRoundTrip(
	t *testing.T,
	generate func(dzce.Kind, []byte) ([]byte, error),
	k dzce.Kind,
	path string,
	raw []byte,
) {
	t.Helper()

	doc, err := editor.Parse(k, path, raw)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}

	shape, err := doc.JSON()
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}

	out, err := generate(k, shape)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}

	other, err := editor.Parse(k, path, out)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}

	got, err := other.JSON()
	if err != nil || !bytes.Equal(got, shape) {
		t.Fatalf("%s: model changed after generation (%v)", path, err)
	}
}

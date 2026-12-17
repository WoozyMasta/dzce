// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package validate_test

import (
	"errors"
	"testing"

	"github.com/woozymasta/dzce"
	"github.com/woozymasta/dzce/internal/testutil"
	"github.com/woozymasta/dzce/validate"
)

// TestCatalogRoundTrip checks every text model against its actual embedded schema.
func TestCatalogRoundTrip(t *testing.T) {
	t.Parallel()

	list := dzce.Formats()

	for _, info := range list {
		t.Run(string(info.Kind), func(t *testing.T) {
			t.Parallel()

			k := info.Kind
			if k == dzce.KindAreaFlagsMap {
				if _, err := validate.Generate(k, []byte("{}")); !errors.Is(err, dzce.ErrUnsupportedKind) {
					t.Fatal(err)
				}

				return
			}

			raw := testutil.Sample(t, "../testdata", k)
			testutil.CheckDocumentRoundTrip(t, validate.Generate, k, info.Path, raw)
		})
	}
}

// TestDocumentGeneration rejects input that a typed decoder could silently discard.
func TestDocumentGeneration(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		kind dzce.Kind
		raw  string
	}{
		{kind: dzce.KindTypes, raw: `{"type":[{"Name":"A"}]}`},
		{kind: dzce.KindTypes, raw: `{"type":[{"name":"A","name":"B"}]}`},
		{kind: dzce.KindTypes, raw: `{"type":[{"name":"A","min":null}]}`},
		{kind: dzce.KindTypes, raw: `{"type":[{"name":"A","flags":{"crafted":3}}]}`},
		{kind: dzce.KindTypes, raw: `{"type":[{"name":"\u0000"}]}`},
		{kind: dzce.KindGameplay, raw: `{"version":1,"version":2}`},
		{kind: dzce.KindGameplay, raw: `{"version":1,"typo":1}`},
		{kind: dzce.KindGameplay, raw: `null`},
	} {
		if out, err := validate.Generate(tc.kind, []byte(tc.raw)); err == nil || out != nil {
			t.Errorf("accepted %s", tc.raw)
		}
	}
}

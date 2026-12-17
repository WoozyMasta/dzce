// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package validate

import (
	"sync"
	"testing"

	"github.com/woozymasta/dzce"
	"github.com/woozymasta/dzce/internal/jsonindex"
)

// TestJSONBinding checks concurrent first use and coverage of every selected field.
func TestJSONBinding(t *testing.T) {
	t.Parallel()

	format, _ := dzce.KindObjectSpawner.Format()

	var (
		checks [8]*jsonCheck
		strict [8]*jsonindex.Shape
		group  sync.WaitGroup
	)

	for i := range checks {
		group.Go(func() {
			checks[i] = schemaFor(format)
			strict[i] = checks[i].strict
		})
	}

	group.Wait()

	for i, check := range checks {
		if check == nil || check != checks[0] || strict[i] == nil || strict[i] != strict[0] {
			t.Fatal("expected a shared binding")
		}
	}
}

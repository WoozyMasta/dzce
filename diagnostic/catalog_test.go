// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package diagnostic

import (
	"reflect"
	"testing"
)

// TestDiagnosticCatalogIntegrity checks diagnostic codes for uniqueness and required metadata.
func TestDiagnosticCatalogIntegrity(t *testing.T) {
	t.Parallel()

	catalog := Catalog()
	if len(catalog) == 0 {
		t.Fatal("expected non-empty diagnostics catalog")
	}

	seen := make(map[Code]struct{}, len(catalog))
	for _, spec := range catalog {
		if spec.Code == 0 {
			t.Fatal("diagnostic catalog contains empty code")
		}

		if spec.Scope == "" {
			t.Fatalf("diagnostic %d has empty scope", spec.Code)
		}

		if spec.Severity == "" {
			t.Fatalf("diagnostic %d has empty severity", spec.Code)
		}

		if spec.Message == "" {
			t.Fatalf("diagnostic %d has empty message", spec.Code)
		}

		if _, ok := seen[spec.Code]; ok {
			t.Fatalf("diagnostic catalog has duplicate code %d", spec.Code)
		}

		seen[spec.Code] = struct{}{}

		lookup, ok := Lookup(spec.Code)
		if !ok {
			t.Fatalf("Lookup(%d) returned not found", spec.Code)
		}

		if !reflect.DeepEqual(lookup, spec) {
			t.Fatalf("Lookup(%d) returned different spec", spec.Code)
		}
	}
}

// TestDiagnosticByCodeUnknown checks that the reserved zero code has no catalog entry.
func TestDiagnosticByCodeUnknown(t *testing.T) {
	t.Parallel()

	if _, ok := Lookup(0); ok {
		t.Fatal("expected unknown diagnostic code lookup to fail")
	}
}

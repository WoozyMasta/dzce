// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import "testing"

// TestCatalog checks the secondary indexes against all registered formats.
func TestCatalog(t *testing.T) {
	t.Parallel()

	list := Formats()
	if len(list) != 32 || len(modelKinds) != len(list) {
		t.Fatalf("catalog: %d formats, %d models", len(list), len(modelKinds))
	}

	for _, info := range list {
		k := info.Kind
		if found, ok := k.Format(); !ok ||
			found != info || ParseKind(string(k)) != k ||
			modelKinds[info.Model] != k {
			t.Fatalf("lookup: %+v", info)
		}

		if info.IncludeType != "" && KindFromEconomyCoreType(info.IncludeType) != k {
			t.Fatal(info.IncludeType)
		}
	}
}

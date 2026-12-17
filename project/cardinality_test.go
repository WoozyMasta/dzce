// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package project

import (
	"path/filepath"
	"testing"

	"github.com/woozymasta/dzce/diagnostic"
	"github.com/woozymasta/dzce/internal/testutil"
	"github.com/woozymasta/dzce/validate"
)

// TestStrictXMLCardinality checks scalar, container and attribute locations in included XML.
func TestStrictXMLCardinality(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	core := filepath.Join(dir, "core.xml")
	testutil.WriteFile(t, core, `<economycore><ce><file name="a.xml" type="types"/></ce></economycore>`)

	const input = `<types><type name="A">
    <nominal>1</nominal><nominal><!-- missing --></nominal>
    <flags crafted=""/><flags crafted="0"/>
    <usage name="A"/><usage name="B"/>
</type><type name="B"><nominal>0</nominal></type></types>`

	testutil.WriteFile(t, filepath.Join(dir, "a.xml"), input)

	options := validate.StrictXML
	ds := ValidateEconomyCore(core, options)

	if len(ds) != 4 {
		t.Fatal(ds)
	}

	testutil.CheckRange(t, &ds[0], diagnostic.ValidateEmptyXMLNumber, "a.xml", "<nominal>")
	testutil.CheckRange(t, &ds[1], diagnostic.ValidateDuplicateXMLElement, "a.xml", "nominal")
	testutil.CheckRange(t, &ds[2], diagnostic.ValidateEmptyXMLNumber, "a.xml", "crafted")
	testutil.CheckRange(t, &ds[3], diagnostic.ValidateDuplicateXMLElement, "a.xml", "flags")

	if got := ValidateEconomyCore(core, validate.Default); len(got) != 0 {
		t.Fatal(got)
	}
}

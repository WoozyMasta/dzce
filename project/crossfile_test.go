// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package project

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/woozymasta/dzce"
	"github.com/woozymasta/dzce/diagnostic"
	"github.com/woozymasta/dzce/internal/testutil"
	"github.com/woozymasta/dzce/model"
	"github.com/woozymasta/dzce/validate"
)

// TestAnalyzeLintEconomyCoreTreeMissingInclude checks reporting of missing include files.
func TestAnalyzeLintEconomyCoreTreeMissingInclude(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	corePath := filepath.Join(root, "cfgeconomycore.xml")

	testutil.WriteFile(
		t,
		corePath,
		`<?xml version="1.0"?>
<economycore>
	<ce folder="db">
		<file name="missing.xml" type="types"/>
	</ce>
</economycore>`,
	)

	diagnostics := ValidateEconomyCore(corePath, validate.Default)
	if len(diagnostics) != 1 || !testutil.HasCode(diagnostics, diagnostic.MergeMissingIncludeFile) {
		t.Fatalf("expected one missing include diagnostic, got %+v", diagnostics)
	}
}

// TestAnalyzeLintEconomyCoreTreeCycle checks that recursive includes produce a cycle diagnostic.
func TestAnalyzeLintEconomyCoreTreeCycle(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	a := filepath.Join(root, "a.xml")
	b := filepath.Join(root, "b.xml")

	testutil.WriteFile(
		t,
		a,
		`<?xml version="1.0"?>
<economycore>
	<ce folder=".">
		<file name="b.xml" type="economycore"/>
	</ce>
</economycore>`,
	)
	testutil.WriteFile(
		t,
		b,
		`<?xml version="1.0"?>
<economycore>
	<ce folder=".">
		<file name="a.xml" type="economycore"/>
	</ce>
</economycore>`,
	)

	diagnostics := ValidateEconomyCore(a, validate.Default)
	if len(diagnostics) != 1 || !testutil.HasCode(diagnostics, diagnostic.MergeIncludeCycle) {
		t.Fatalf("expected one cycle diagnostic, got %+v", diagnostics)
	}

	testutil.CheckRange(t, &diagnostics[0], diagnostic.MergeIncludeCycle, "b.xml", "a.xml")
}

// TestEconomyCoreIncludeFailures checks recovery across nested and sibling includes.
func TestEconomyCoreIncludeFailures(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	core := filepath.Join(dir, "core.xml")
	testutil.WriteFile(t, core, `<economycore><ce>
		<file name="nested.xml" type="economycore"/>
		<file name="bad.xml" type="types"/>
		<file name="broken.xml" type="economycore"/>
		<file name="events.xml" type="events"/>
	</ce></economycore>`)
	testutil.WriteFile(t, filepath.Join(dir, "nested.xml"), `<economycore><ce>
		<file name="bad.xml" type="unknown"/>
		<file name="bad.xml" type="types"/>
		<file name="missing.xml" type="types"/>
	</ce></economycore>`)
	testutil.WriteFile(t, filepath.Join(dir, "bad.xml"), "<types>")
	testutil.WriteFile(t, filepath.Join(dir, "broken.xml"), "<economycore>")
	testutil.WriteFile(t, filepath.Join(dir, "events.xml"),
		`<events><event name="A"><secondary>B</secondary></event></events>`,
	)

	if merged, err := LoadMergedEconomyCore(core); merged != nil ||
		!errors.Is(err, dzce.ErrUnknownFileKind) {
		t.Fatalf("expected loader to stop at the unknown type, got %+v, %v", merged, err)
	}

	// A partial tree cannot establish whether the secondary event exists.
	diagnostics := ValidateEconomyCore(core, validate.Default)
	if len(diagnostics) != 4 {
		t.Fatalf("unexpected diagnostics: %+v", diagnostics)
	}

	testutil.CheckRange(t, &diagnostics[0], diagnostic.MergeUnknownIncludeType, "nested.xml", "unknown")
	testutil.CheckRange(t, &diagnostics[1], diagnostic.ParseInvalidXML, "bad.xml", "")
	testutil.CheckRange(t, &diagnostics[2], diagnostic.MergeMissingIncludeFile, "nested.xml", "missing.xml")
	testutil.CheckRange(t, &diagnostics[3], diagnostic.ParseInvalidXML, "broken.xml", "")

	for i := range diagnostics {
		if diagnostics[i].Severity != diagnostic.Error {
			t.Errorf("unexpected severity: %+v", diagnostics[i])
		}
	}
}

// TestEconomyCoreRootFailures covers failures before any include can be visited.
func TestEconomyCoreRootFailures(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, "core.xml")
	testutil.WriteFile(t, path, "<economycore>")

	diagnostics := ValidateEconomyCore(path, validate.Default)
	if len(diagnostics) != 1 || !testutil.HasCode(diagnostics, diagnostic.ParseInvalidXML) {
		t.Fatalf("expected one XML decode failure, got %+v", diagnostics)
	}

	diagnostics = ValidateEconomyCore(dir, validate.Default)
	if len(diagnostics) != 1 || !testutil.HasCode(diagnostics, diagnostic.MergeLoadFailed) {
		t.Fatalf("expected one read failure, got %+v", diagnostics)
	}
}

// TestEconomyCoreEventsWithoutTypes checks event links independently of type availability.
func TestEconomyCoreEventsWithoutTypes(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	core := filepath.Join(dir, "core.xml")
	testutil.WriteFile(
		t, core,
		`<economycore><ce><file name="events.xml" type="events"/></ce></economycore>`,
	)
	testutil.WriteFile(
		t, filepath.Join(dir, "events.xml"),
		`<events><event name="A">
		<secondary>B</secondary>
		<children><child type="UnknownType"/></children>
	</event></events>`,
	)

	diagnostics := ValidateEconomyCore(core, validate.Default)
	if len(diagnostics) != 1 || !testutil.HasCode(diagnostics, diagnostic.CrossRefMissingEvent) {
		t.Fatalf("expected only the secondary event diagnostic, got %+v", diagnostics)
	}
}

// TestEconomyCoreMergeConflict checks that incompatible globals reach the analyzer.
func TestEconomyCoreMergeConflict(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	core := filepath.Join(dir, "core.xml")
	testutil.WriteFile(t, core, `<economycore><ce>
		<file name="a.xml" type="globals"/>
		<file name="b.xml" type="globals"/>
	</ce></economycore>`)
	testutil.WriteFile(
		t, filepath.Join(dir, "a.xml"),
		`<variables><var name="X" type="0" value="1"/></variables>`,
	)
	testutil.WriteFile(
		t, filepath.Join(dir, "b.xml"),
		`<variables><var name="X" type="1" value="1"/></variables>`,
	)

	diagnostics := ValidateEconomyCore(core, validate.Default)
	if len(diagnostics) != 1 || !testutil.HasCode(diagnostics, diagnostic.MergeLoadFailed) {
		t.Fatalf("expected one merge failure, got %+v", diagnostics)
	}

	testutil.CheckRange(t, &diagnostics[0], diagnostic.MergeLoadFailed, "b.xml", "1")
}

// TestAnalyzeLintEconomyCoreTreeCrossRefsAndOverrides checks overrides and unresolved references.
func TestAnalyzeLintEconomyCoreTreeCrossRefsAndOverrides(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	corePath := filepath.Join(root, "cfgeconomycore.xml")
	dbPath := filepath.Join(root, "db")

	if err := os.MkdirAll(dbPath, 0o750); err != nil {
		t.Fatalf("MkdirAll() error: %v", err)
	}

	testutil.WriteFile(
		t,
		corePath,
		`<?xml version="1.0"?>
<economycore>
	<ce folder="db">
		<file name="types.xml" type="types"/>
		<file name="types_mod.xml" type="types"/>
		<file name="events.xml" type="events"/>
	</ce>
</economycore>`,
	)
	testutil.WriteFile(
		t,
		filepath.Join(dbPath, "types.xml"),
		`<?xml version="1.0"?>
<types>
	<type name="Rag"><nominal>1</nominal></type>
</types>`,
	)
	testutil.WriteFile(
		t,
		filepath.Join(dbPath, "types_mod.xml"),
		`<?xml version="1.0"?>
<types>
	<type name="Rag"><nominal>2</nominal></type>
</types>`,
	)
	testutil.WriteFile(
		t,
		filepath.Join(dbPath, "events.xml"),
		`<?xml version="1.0"?>
<events>
	<event name="A">
		<secondary>B</secondary>
		<children><child type="UnknownType"/></children>
	</event>
</events>`,
	)

	diagnostics := ValidateEconomyCore(corePath, validate.Default)
	if !testutil.HasCode(diagnostics, diagnostic.MergeDuplicateTypeOverride) {
		t.Fatalf(
			"expected %s code in diagnostics",
			diagnostic.Token(diagnostic.MergeDuplicateTypeOverride),
		)
	}

	if !testutil.HasCode(diagnostics, diagnostic.CrossRefMissingEvent) {
		t.Fatalf(
			"expected %s code in diagnostics",
			diagnostic.Token(diagnostic.CrossRefMissingEvent),
		)
	}

	if !testutil.HasCode(diagnostics, diagnostic.CrossRefMissingType) {
		t.Fatalf(
			"expected %s code in diagnostics",
			diagnostic.Token(diagnostic.CrossRefMissingType),
		)
	}
}

// TestEconomyCoreExactNames checks that references and overrides use the same keys as merge.
func TestEconomyCoreExactNames(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	core := filepath.Join(dir, "core.xml")
	testutil.WriteFile(
		t, core,
		`<economycore><ce>
		<file name="base.xml" type="types"/>
		<file name="patch.xml" type="types"/>
		<file name="events.xml" type="events"/>
	</ce></economycore>`,
	)
	testutil.WriteFile(
		t, filepath.Join(dir, "base.xml"),
		`<types><type name="Apple"/></types>`,
	)
	testutil.WriteFile(
		t, filepath.Join(dir, "patch.xml"),
		`<types><type name="apple"/><type name=" Apple"/></types>`,
	)
	testutil.WriteFile(
		t, filepath.Join(dir, "events.xml"),
		`<events>
		<event name="A"><secondary>b</secondary>
			<children><child type="Apple"/><child type="APPLE"/><child type="Apple "/></children>
		</event>
		<event name="B"><secondary>A</secondary></event>
	</events>`,
	)

	merged, err := LoadMergedEconomyCore(core)
	if err != nil {
		t.Fatal(err)
	}

	types, ok := merged.Values[dzce.KindTypes].(*model.TypesFile)
	if !ok || len(types.Types) != 3 {
		t.Fatalf("expected three distinct types, got %+v", types)
	}

	diagnostics := ValidateEconomyCore(core, validate.Default)
	if len(diagnostics) != 3 ||
		testutil.CountCode(diagnostics, diagnostic.CrossRefMissingEvent) != 1 ||
		testutil.CountCode(diagnostics, diagnostic.CrossRefMissingType) != 2 {
		t.Fatalf("unexpected cross-references or overrides: %+v", diagnostics)
	}
}

// TestEconomyCoreOverrideSources checks stable name order and repeated source priority.
func TestEconomyCoreOverrideSources(t *testing.T) {
	t.Parallel()

	dir := resolvedTempDir(t)
	core := filepath.Join(dir, "core.xml")
	testutil.WriteFile(t, core, `<economycore><ce>
		<file name="base.xml" type="types"/>
		<file name="z.xml" type="types"/>
		<file name="a.xml" type="types"/>
		<file name="base.xml" type="types"/>
	</ce></economycore>`)

	for _, file := range []string{"base.xml", "z.xml", "a.xml"} {
		testutil.WriteFile(
			t, filepath.Join(dir, file),
			`<types><type name="Rag"/><type name="Apple"/></types>`,
		)
	}

	diagnostics := ValidateEconomyCore(core, validate.Default)
	if len(diagnostics) != 2 {
		t.Fatalf("expected one override per type, got %+v", diagnostics)
	}

	for i, name := range []string{"Apple", "Rag"} {
		d := &diagnostics[i]
		if d.Code != diagnostic.MergeDuplicateTypeOverride ||
			d.Pointer != fmt.Sprintf("/type/%d/name", 1-i) ||
			!strings.Contains(d.Message, name) ||
			d.Path != filepath.Join(dir, "base.xml") ||
			len(d.RelatedLocations) != 2 ||
			d.RelatedLocations[0].Path != filepath.Join(dir, "z.xml") ||
			d.RelatedLocations[1].Path != filepath.Join(dir, "a.xml") {
			t.Fatalf("unexpected override for %s: %+v", name, d)
		}

		testutil.CheckRange(t, d, diagnostic.MergeDuplicateTypeOverride, "base.xml", name)

		for _, related := range d.RelatedLocations {
			if related.Pointer != d.Pointer {
				t.Fatalf("related pointer %s, expected %s", related.Pointer, d.Pointer)
			}

			testutil.CheckSpan(t, related.Path, related.Start, related.End, name)
		}
	}
}

// TestTreeEventSources checks inherited fields, overwritten links and repeated names.
func TestTreeEventSources(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	core := filepath.Join(dir, "core.xml")
	testutil.WriteFile(t, core, `<economycore><ce>
		<file name="types.xml" type="types"/>
		<file name="base.xml" type="events"/>
		<file name="patch.xml" type="events"/>
	</ce></economycore>`)
	testutil.WriteFile(t, filepath.Join(dir, "types.xml"), `<types/>`)
	testutil.WriteFile(t, filepath.Join(dir, "base.xml"), `<events>
		<event name="A"><secondary>old</secondary><children>
			<child type="left"/><child type="same"/><child type="s&#97;me"/>
		</children></event>
		<event name="A"><secondary>other</secondary></event>
		<event name="B"><secondary>inherited</secondary></event>
	</events>`)
	testutil.WriteFile(t, filepath.Join(dir, "patch.xml"), `<events>
		<event name="A"><secondary> new </secondary><children><child type='same'/></children></event>
		<event name="B"><children><child type="added"/></children></event>
	</events>`)

	ds := ValidateEconomyCore(core, validate.Default)
	if len(ds) != 7 {
		t.Fatal(ds)
	}

	testutil.CheckRange(t, &ds[0], diagnostic.CrossRefMissingEvent, "patch.xml", "new")
	testutil.CheckRange(t, &ds[1], diagnostic.CrossRefMissingType, "base.xml", "left")
	testutil.CheckRange(t, &ds[2], diagnostic.CrossRefMissingType, "patch.xml", "same")
	testutil.CheckRange(t, &ds[3], diagnostic.CrossRefMissingType, "base.xml", "s&#97;me")
	testutil.CheckRange(t, &ds[4], diagnostic.CrossRefMissingEvent, "base.xml", "other")
	testutil.CheckRange(t, &ds[5], diagnostic.CrossRefMissingEvent, "base.xml", "inherited")
	testutil.CheckRange(t, &ds[6], diagnostic.CrossRefMissingType, "patch.xml", "added")
}

// TestTreeIncludeLocations checks group selection and typed errors in the referenced file.
func TestTreeIncludeLocations(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	core := filepath.Join(dir, "core.xml")
	testutil.WriteFile(t, core, `<economycore>
		<ce><file name="vars.xml" type="globals"/></ce>
		<ce><file name="missing.xml" type="types"/><file name="../outside.xml" type="types"/></ce>
	</economycore>`)
	testutil.WriteFile(
		t, filepath.Join(dir, "vars.xml"),
		`<variables><var name="X" value="0" type="bad"/></variables>`,
	)

	ds := ValidateEconomyCore(core, validate.Default)
	if len(ds) != 3 {
		t.Fatal(ds)
	}

	testutil.CheckRange(t, &ds[0], diagnostic.ParseInvalidXML, "vars.xml", "bad")
	testutil.CheckRange(t, &ds[1], diagnostic.MergeMissingIncludeFile, "core.xml", "missing.xml")
	testutil.CheckRange(t, &ds[2], diagnostic.MergeIncludePathEscape, "core.xml", "../outside.xml")
}

// TestStrictXMLTree checks source positions and merge priority across shared branches.
func TestStrictXMLTree(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	core := filepath.Join(dir, "root.xml")
	testutil.WriteFile(t, core, `<economycore extra="1"><ce>
		<file name="nested.xml" type="economycore"/>
		<file name="overlay.xml" type="types"/>
		<file name="nested.xml" type="economycore"/>
		<file name="links.xml" type="events"/>
	</ce></economycore>`)
	testutil.WriteFile(t, filepath.Join(dir, "nested.xml"), `<economycore><ce>
		<file name="base.xml" type="types"/>
		<file name="notes.xml" type="messages"/>
	</ce><extension/></economycore>`)
	testutil.WriteFile(t, filepath.Join(dir, "base.xml"), `<types>
		<type name="A"><nominal>-1</nominal></type>¨
	</types>`)
	testutil.WriteFile(t, filepath.Join(dir, "notes.xml"), `<messages><message><typo/></message></messages>`)
	testutil.WriteFile(t, filepath.Join(dir, "overlay.xml"), `<types><type name="A"/></types>`)
	testutil.WriteFile(t, filepath.Join(dir, "links.xml"), `<events>
		<event name="E" custom="1"><children><child type="Missing"/></children></event>
	</events>`)

	options := validate.Strict
	ds := ValidateEconomyCore(core, options)

	if len(ds) != 7 {
		t.Fatal(ds)
	}

	testutil.CheckRange(t, &ds[0], diagnostic.ValidateUnknownXMLAttribute, "root.xml", "extra")
	testutil.CheckRange(t, &ds[1], diagnostic.ValidateUnknownXMLElement, "nested.xml", "extension")
	testutil.CheckRange(t, &ds[2], diagnostic.ValidateUnexpectedXMLText, "base.xml", "¨")
	testutil.CheckRange(t, &ds[3], diagnostic.ValidateUnknownXMLElement, "notes.xml", "typo")
	testutil.CheckRange(t, &ds[4], diagnostic.ValidateUnknownXMLAttribute, "links.xml", "custom")
	testutil.CheckRange(t, &ds[5], diagnostic.MergeDuplicateTypeOverride, "base.xml", "A")
	testutil.CheckRange(t, &ds[6], diagnostic.CrossRefMissingType, "links.xml", "Missing")

	if got := ValidateEconomyCore(core, validate.Default); len(got) != 2 {
		t.Fatalf("default analysis changed: %+v", got)
	}
}

// TestStrictXMLTreeFailures checks partial scans, failed loads and continued traversal.
func TestStrictXMLTreeFailures(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	core := filepath.Join(dir, "core.xml")
	testutil.WriteFile(t, core, `<economycore><ce>
		<file name="bad.xml" type="types"/>
		<file name="bad.xml" type="types"/>
		<file name="missing.xml" type="types"/>
		<file name="vars.xml" type="globals"/>
		<file name="tail.xml" type="types"/>
	</ce></economycore>`)
	testutil.WriteFile(t, filepath.Join(dir, "bad.xml"), `<types><unknown/>`)
	testutil.WriteFile(t, filepath.Join(dir, "vars.xml"), `<variables>
		<var name="X" value="0" type="bad" mod="1"/>
	</variables>`)
	testutil.WriteFile(t, filepath.Join(dir, "tail.xml"), `<types><type/><Type/></types>`)

	options := validate.Strict
	ds := ValidateEconomyCore(core, options)

	if len(ds) != 7 {
		t.Fatal(ds)
	}

	testutil.CheckRange(t, &ds[0], diagnostic.ValidateUnknownXMLElement, "bad.xml", "unknown")
	testutil.CheckRange(t, &ds[1], diagnostic.ParseInvalidXML, "bad.xml", "")
	testutil.CheckRange(t, &ds[2], diagnostic.MergeMissingIncludeFile, "core.xml", "missing.xml")
	testutil.CheckRange(t, &ds[3], diagnostic.ValidateUnknownXMLAttribute, "vars.xml", "mod")
	testutil.CheckRange(t, &ds[4], diagnostic.ParseInvalidXML, "vars.xml", "bad")
	testutil.CheckRange(t, &ds[5], diagnostic.ValidateMissingRequiredAttr, "tail.xml", "<type/>")
	testutil.CheckRange(t, &ds[6], diagnostic.ValidateXMLNameCase, "tail.xml", "Type")
}

// TestMergedLimits checks effective pairs across differently ordered records.
func TestMergedLimits(t *testing.T) {
	t.Parallel()

	dir := resolvedTempDir(t)
	core := filepath.Join(dir, "core.xml")
	testutil.WriteFile(t, core, `<economycore><ce>
  <file type="types" name="types.xml"/>
  <file type="events" name="events.xml"/>
  <file type="types" name="items.xml"/>
  <file type="events" name="limits.xml"/>
</ce></economycore>`)
	testutil.WriteFile(t, filepath.Join(dir, "types.xml"), `<types>
  <type name="Other"/>
  <type name="A"><min>8</min><nominal>10</nominal><quantmax>40</quantmax></type>
</types>`)
	testutil.WriteFile(t, filepath.Join(dir, "items.xml"), `<types>
  <type name="A"><nominal>3</nominal><quantmin>60</quantmin></type>
</types>`)
	testutil.WriteFile(t, filepath.Join(dir, "events.xml"), `<events>
  <event name="E"><min>7</min></event>
</events>`)
	testutil.WriteFile(t, filepath.Join(dir, "limits.xml"), `<events>
  <event name="E"><nominal>4</nominal><max>5</max></event>
</events>`)

	ds := ValidateEconomyCore(core, validate.Default)
	if len(ds) != 5 || ds[0].Code != diagnostic.MergeDuplicateTypeOverride {
		t.Fatal(ds)
	}

	for i, tc := range []struct {
		code                       diagnostic.Code
		file, pointer, value       string
		other, otherPointer, bound string
	}{
		{
			code:         diagnostic.TypesMinGreaterThanNominal,
			file:         "types.xml",
			pointer:      "/type/1/min",
			value:        "8",
			other:        "items.xml",
			otherPointer: "/type/0/nominal",
			bound:        "3",
		},
		{
			code:         diagnostic.TypesQuantityRange,
			file:         "items.xml",
			pointer:      "/type/0/quantmin",
			value:        "60",
			other:        "types.xml",
			otherPointer: "/type/1/quantmax",
			bound:        "40",
		},
		{
			code:         diagnostic.EventsInvalidLimitWindow,
			file:         "events.xml",
			pointer:      "/event/0/min",
			value:        "7",
			other:        "limits.xml",
			otherPointer: "/event/0/nominal",
			bound:        "4",
		},
		{
			code:         diagnostic.EventsInvalidLimitWindow,
			file:         "limits.xml",
			pointer:      "/event/0/max",
			value:        "5",
			other:        "events.xml",
			otherPointer: "/event/0/min",
			bound:        "7",
		},
	} {
		d := &ds[i+1]
		testutil.CheckRange(t, d, tc.code, tc.file, tc.value)

		if d.Pointer != tc.pointer || len(d.RelatedLocations) != 1 {
			t.Fatal(d)
		}

		ref := d.RelatedLocations[0]
		if want := filepath.Join(dir, tc.other); ref.Path != want ||
			ref.Pointer != tc.otherPointer {
			t.Fatalf(
				"related location = %q %q, want %q %q",
				ref.Path, ref.Pointer, want, tc.otherPointer,
			)
		}

		testutil.CheckSpan(t, ref.Path, ref.Start, ref.End, tc.bound)
	}
}

// TestStrictXMLTreeRoot checks that both load paths reject a second root.
func TestStrictXMLTreeRoot(t *testing.T) {
	t.Parallel()

	core := filepath.Join(t.TempDir(), "core.xml")
	testutil.WriteFile(t, core, `<economycore/><other/>`)

	if _, err := LoadMergedEconomyCore(core); !errors.Is(
		err, model.ErrXMLMultipleRootElements,
	) {
		t.Fatal(err)
	}

	options := validate.Strict
	ds := ValidateEconomyCore(core, options)

	if len(ds) != 1 {
		t.Fatal(ds)
	}

	testutil.CheckRange(t, &ds[0], diagnostic.ParseInvalidXML, "core.xml", "<other/>")
}

// resolvedTempDir matches the loader's path after resolving symlinks and Windows casing.
func resolvedTempDir(t *testing.T) string {
	t.Helper()

	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatalf("resolve temporary directory: %v", err)
	}

	return dir
}

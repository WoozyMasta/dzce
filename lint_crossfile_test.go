// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/woozymasta/lintkit/lint"
)

// TestAnalyzeLintEconomyCoreTreeMissingInclude checks reporting of missing include files.
func TestAnalyzeLintEconomyCoreTreeMissingInclude(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	corePath := filepath.Join(root, "cfgeconomycore.xml")

	writeTestFile(
		t,
		corePath,
		`<?xml version="1.0"?>
<economycore>
	<ce folder="db">
		<file name="missing.xml" type="types"/>
	</ce>
</economycore>`,
	)

	diagnostics := Default.ValidateEconomyCore(corePath)
	if len(diagnostics) != 1 || !hasCode(diagnostics, CodeMergeMissingIncludeFile) {
		t.Fatalf("expected one missing include diagnostic, got %+v", diagnostics)
	}
}

// TestAnalyzeLintEconomyCoreTreeCycle checks that recursive includes produce a cycle diagnostic.
func TestAnalyzeLintEconomyCoreTreeCycle(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	a := filepath.Join(root, "a.xml")
	b := filepath.Join(root, "b.xml")

	writeTestFile(
		t,
		a,
		`<?xml version="1.0"?>
<economycore>
	<ce folder=".">
		<file name="b.xml" type="economycore"/>
	</ce>
</economycore>`,
	)
	writeTestFile(
		t,
		b,
		`<?xml version="1.0"?>
<economycore>
	<ce folder=".">
		<file name="a.xml" type="economycore"/>
	</ce>
</economycore>`,
	)

	diagnostics := Default.ValidateEconomyCore(a)
	if len(diagnostics) != 1 || !hasCode(diagnostics, CodeMergeIncludeCycle) {
		t.Fatalf("expected one cycle diagnostic, got %+v", diagnostics)
	}

	checkTreeRange(t, &diagnostics[0], CodeMergeIncludeCycle, "b.xml", "a.xml")
}

// TestEconomyCoreIncludeFailures checks recovery across nested and sibling includes.
func TestEconomyCoreIncludeFailures(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	core := filepath.Join(dir, "core.xml")
	writeTestFile(t, core, `<economycore><ce>
		<file name="nested.xml" type="economycore"/>
		<file name="bad.xml" type="types"/>
		<file name="broken.xml" type="economycore"/>
		<file name="events.xml" type="events"/>
	</ce></economycore>`)
	writeTestFile(t, filepath.Join(dir, "nested.xml"), `<economycore><ce>
		<file name="bad.xml" type="unknown"/>
		<file name="bad.xml" type="types"/>
		<file name="missing.xml" type="types"/>
	</ce></economycore>`)
	writeTestFile(t, filepath.Join(dir, "bad.xml"), "<types>")
	writeTestFile(t, filepath.Join(dir, "broken.xml"), "<economycore>")
	writeTestFile(t, filepath.Join(dir, "events.xml"),
		`<events><event name="A"><secondary>B</secondary></event></events>`,
	)

	if merged, err := LoadMergedEconomyCore(core); merged != nil ||
		!errors.Is(err, ErrUnknownFileKind) {
		t.Fatalf("expected loader to stop at the unknown type, got %+v, %v", merged, err)
	}

	// A partial tree cannot establish whether the secondary event exists.
	diagnostics := Default.ValidateEconomyCore(core)
	if len(diagnostics) != 4 {
		t.Fatalf("unexpected diagnostics: %+v", diagnostics)
	}

	checkTreeRange(t, &diagnostics[0], CodeMergeUnknownIncludeType, "nested.xml", "unknown")
	checkTreeRange(t, &diagnostics[1], CodeParseInvalidXML, "bad.xml", "")
	checkTreeRange(t, &diagnostics[2], CodeMergeMissingIncludeFile, "nested.xml", "missing.xml")
	checkTreeRange(t, &diagnostics[3], CodeParseInvalidXML, "broken.xml", "")

	for i := range diagnostics {
		if diagnostics[i].Severity != lint.SeverityError {
			t.Errorf("unexpected severity: %+v", diagnostics[i])
		}
	}
}

// TestEconomyCoreRootFailures covers failures before any include can be visited.
func TestEconomyCoreRootFailures(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, "core.xml")
	writeTestFile(t, path, "<economycore>")

	diagnostics := Default.ValidateEconomyCore(path)
	if len(diagnostics) != 1 || !hasCode(diagnostics, CodeParseInvalidXML) {
		t.Fatalf("expected one XML decode failure, got %+v", diagnostics)
	}

	diagnostics = Default.ValidateEconomyCore(dir)
	if len(diagnostics) != 1 || !hasCode(diagnostics, CodeMergeLoadFailed) {
		t.Fatalf("expected one read failure, got %+v", diagnostics)
	}
}

// TestEconomyCoreEventsWithoutTypes checks event links independently of type availability.
func TestEconomyCoreEventsWithoutTypes(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	core := filepath.Join(dir, "core.xml")
	writeTestFile(t, core, `<economycore><ce><file name="events.xml" type="events"/></ce></economycore>`)
	writeTestFile(t, filepath.Join(dir, "events.xml"), `<events><event name="A">
		<secondary>B</secondary>
		<children><child type="UnknownType"/></children>
	</event></events>`)

	diagnostics := Default.ValidateEconomyCore(core)
	if len(diagnostics) != 1 || !hasCode(diagnostics, CodeCrossRefMissingEvent) {
		t.Fatalf("expected only the secondary event diagnostic, got %+v", diagnostics)
	}
}

// TestEconomyCoreMergeConflict checks that incompatible globals reach the analyzer.
func TestEconomyCoreMergeConflict(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	core := filepath.Join(dir, "core.xml")
	writeTestFile(t, core, `<economycore><ce>
		<file name="a.xml" type="globals"/>
		<file name="b.xml" type="globals"/>
	</ce></economycore>`)
	writeTestFile(t, filepath.Join(dir, "a.xml"), `<variables><var name="X" type="0" value="1"/></variables>`)
	writeTestFile(t, filepath.Join(dir, "b.xml"), `<variables><var name="X" type="1" value="1"/></variables>`)

	diagnostics := Default.ValidateEconomyCore(core)
	if len(diagnostics) != 1 || !hasCode(diagnostics, CodeMergeLoadFailed) {
		t.Fatalf("expected one merge failure, got %+v", diagnostics)
	}

	checkTreeRange(t, &diagnostics[0], CodeMergeLoadFailed, "b.xml", "1")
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

	writeTestFile(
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
	writeTestFile(
		t,
		filepath.Join(dbPath, "types.xml"),
		`<?xml version="1.0"?>
<types>
	<type name="Rag"><nominal>1</nominal></type>
</types>`,
	)
	writeTestFile(
		t,
		filepath.Join(dbPath, "types_mod.xml"),
		`<?xml version="1.0"?>
<types>
	<type name="Rag"><nominal>2</nominal></type>
</types>`,
	)
	writeTestFile(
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

	diagnostics := Default.ValidateEconomyCore(corePath)
	if !hasCode(diagnostics, CodeMergeDuplicateTypeOverride) {
		t.Fatalf(
			"expected %s code in diagnostics",
			codeToken(CodeMergeDuplicateTypeOverride),
		)
	}

	if !hasCode(diagnostics, CodeCrossRefMissingEvent) {
		t.Fatalf("expected %s code in diagnostics", codeToken(CodeCrossRefMissingEvent))
	}

	if !hasCode(diagnostics, CodeCrossRefMissingType) {
		t.Fatalf("expected %s code in diagnostics", codeToken(CodeCrossRefMissingType))
	}
}

// TestEconomyCoreExactNames checks that references and overrides use the same keys as merge.
func TestEconomyCoreExactNames(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	core := filepath.Join(dir, "core.xml")
	writeTestFile(t, core, `<economycore><ce>
		<file name="base.xml" type="types"/>
		<file name="patch.xml" type="types"/>
		<file name="events.xml" type="events"/>
	</ce></economycore>`)
	writeTestFile(t, filepath.Join(dir, "base.xml"), `<types><type name="Apple"/></types>`)
	writeTestFile(t, filepath.Join(dir, "patch.xml"), `<types><type name="apple"/><type name=" Apple"/></types>`)
	writeTestFile(t, filepath.Join(dir, "events.xml"), `<events>
		<event name="A"><secondary>b</secondary>
			<children><child type="Apple"/><child type="APPLE"/><child type="Apple "/></children>
		</event>
		<event name="B"><secondary>A</secondary></event>
	</events>`)

	merged, err := LoadMergedEconomyCore(core)
	if err != nil {
		t.Fatal(err)
	}

	types, ok := merged.Values[KindTypes].(*TypesFile)
	if !ok || len(types.Types) != 3 {
		t.Fatalf("expected three distinct types, got %+v", types)
	}

	diagnostics := Default.ValidateEconomyCore(core)
	if len(diagnostics) != 3 ||
		countCode(diagnostics, CodeCrossRefMissingEvent) != 1 ||
		countCode(diagnostics, CodeCrossRefMissingType) != 2 {
		t.Fatalf("unexpected cross-references or overrides: %+v", diagnostics)
	}
}

// TestEconomyCoreOverrideSources checks stable name order and repeated source priority.
func TestEconomyCoreOverrideSources(t *testing.T) {
	t.Parallel()

	dir := resolvedTempDir(t)
	core := filepath.Join(dir, "core.xml")
	writeTestFile(t, core, `<economycore><ce>
		<file name="base.xml" type="types"/>
		<file name="z.xml" type="types"/>
		<file name="a.xml" type="types"/>
		<file name="base.xml" type="types"/>
	</ce></economycore>`)

	for _, file := range []string{"base.xml", "z.xml", "a.xml"} {
		writeTestFile(t, filepath.Join(dir, file), `<types><type name="Rag"/><type name="Apple"/></types>`)
	}

	diagnostics := Default.ValidateEconomyCore(core)
	if len(diagnostics) != 2 {
		t.Fatalf("expected one override per type, got %+v", diagnostics)
	}

	for i, name := range []string{"Apple", "Rag"} {
		d := &diagnostics[i]
		if d.Code != CodeMergeDuplicateTypeOverride ||
			d.Pointer != fmt.Sprintf("/type/%d/name", 1-i) ||
			!strings.Contains(d.Message, name) ||
			d.Path != filepath.Join(dir, "base.xml") ||
			len(d.RelatedLocations) != 2 ||
			d.RelatedLocations[0].Path != filepath.Join(dir, "z.xml") ||
			d.RelatedLocations[1].Path != filepath.Join(dir, "a.xml") {
			t.Fatalf("unexpected override for %s: %+v", name, d)
		}

		checkTreeRange(t, d, CodeMergeDuplicateTypeOverride, "base.xml", name)

		for _, related := range d.RelatedLocations {
			if related.Pointer != d.Pointer {
				t.Fatalf("related pointer %s, expected %s", related.Pointer, d.Pointer)
			}

			checkTreeSpan(t, related.Path, related.Start, related.End, name)
		}
	}
}

// TestTreeEventSources checks inherited fields, overwritten links and repeated names.
func TestTreeEventSources(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	core := filepath.Join(dir, "core.xml")
	writeTestFile(t, core, `<economycore><ce>
		<file name="types.xml" type="types"/>
		<file name="base.xml" type="events"/>
		<file name="patch.xml" type="events"/>
	</ce></economycore>`)
	writeTestFile(t, filepath.Join(dir, "types.xml"), `<types/>`)
	writeTestFile(t, filepath.Join(dir, "base.xml"), `<events>
		<event name="A"><secondary>old</secondary><children>
			<child type="left"/><child type="same"/><child type="s&#97;me"/>
		</children></event>
		<event name="A"><secondary>other</secondary></event>
		<event name="B"><secondary>inherited</secondary></event>
	</events>`)
	writeTestFile(t, filepath.Join(dir, "patch.xml"), `<events>
		<event name="A"><secondary> new </secondary><children><child type='same'/></children></event>
		<event name="B"><children><child type="added"/></children></event>
	</events>`)

	ds := Default.ValidateEconomyCore(core)
	if len(ds) != 7 {
		t.Fatal(ds)
	}

	checkTreeRange(t, &ds[0], CodeCrossRefMissingEvent, "patch.xml", "new")
	checkTreeRange(t, &ds[1], CodeCrossRefMissingType, "base.xml", "left")
	checkTreeRange(t, &ds[2], CodeCrossRefMissingType, "patch.xml", "same")
	checkTreeRange(t, &ds[3], CodeCrossRefMissingType, "base.xml", "s&#97;me")
	checkTreeRange(t, &ds[4], CodeCrossRefMissingEvent, "base.xml", "other")
	checkTreeRange(t, &ds[5], CodeCrossRefMissingEvent, "base.xml", "inherited")
	checkTreeRange(t, &ds[6], CodeCrossRefMissingType, "patch.xml", "added")
}

// TestTreeIncludeLocations checks group selection and typed errors in the referenced file.
func TestTreeIncludeLocations(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	core := filepath.Join(dir, "core.xml")
	writeTestFile(t, core, `<economycore>
		<ce><file name="vars.xml" type="globals"/></ce>
		<ce><file name="missing.xml" type="types"/><file name="../outside.xml" type="types"/></ce>
	</economycore>`)
	writeTestFile(t, filepath.Join(dir, "vars.xml"), `<variables><var name="X" value="0" type="bad"/></variables>`)

	ds := Default.ValidateEconomyCore(core)
	if len(ds) != 3 {
		t.Fatal(ds)
	}

	checkTreeRange(t, &ds[0], CodeParseInvalidXML, "vars.xml", "bad")
	checkTreeRange(t, &ds[1], CodeMergeMissingIncludeFile, "core.xml", "missing.xml")
	checkTreeRange(t, &ds[2], CodeMergeIncludePathEscape, "core.xml", "../outside.xml")
}

// TestStrictXMLTree checks source positions and merge priority across shared branches.
func TestStrictXMLTree(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	core := filepath.Join(dir, "root.xml")
	writeTestFile(t, core, `<economycore extra="1"><ce>
		<file name="nested.xml" type="economycore"/>
		<file name="overlay.xml" type="types"/>
		<file name="nested.xml" type="economycore"/>
		<file name="links.xml" type="events"/>
	</ce></economycore>`)
	writeTestFile(t, filepath.Join(dir, "nested.xml"), `<economycore><ce>
		<file name="base.xml" type="types"/>
		<file name="notes.xml" type="messages"/>
	</ce><extension/></economycore>`)
	writeTestFile(t, filepath.Join(dir, "base.xml"), `<types>
		<type name="A"><nominal>-1</nominal></type>¨
	</types>`)
	writeTestFile(t, filepath.Join(dir, "notes.xml"), `<messages><message><typo/></message></messages>`)
	writeTestFile(t, filepath.Join(dir, "overlay.xml"), `<types><type name="A"/></types>`)
	writeTestFile(t, filepath.Join(dir, "links.xml"), `<events>
		<event name="E" custom="1"><children><child type="Missing"/></children></event>
	</events>`)

	options := Strict
	ds := options.ValidateEconomyCore(core)

	if len(ds) != 7 {
		t.Fatal(ds)
	}

	checkTreeRange(t, &ds[0], CodeValidateUnknownXMLAttribute, "root.xml", "extra")
	checkTreeRange(t, &ds[1], CodeValidateUnknownXMLElement, "nested.xml", "extension")
	checkTreeRange(t, &ds[2], CodeValidateUnexpectedXMLText, "base.xml", "¨")
	checkTreeRange(t, &ds[3], CodeValidateUnknownXMLElement, "notes.xml", "typo")
	checkTreeRange(t, &ds[4], CodeValidateUnknownXMLAttribute, "links.xml", "custom")
	checkTreeRange(t, &ds[5], CodeMergeDuplicateTypeOverride, "base.xml", "A")
	checkTreeRange(t, &ds[6], CodeCrossRefMissingType, "links.xml", "Missing")

	if got := Default.ValidateEconomyCore(core); len(got) != 2 {
		t.Fatalf("default analysis changed: %+v", got)
	}
}

// TestStrictXMLTreeFailures checks partial scans, failed loads and continued traversal.
func TestStrictXMLTreeFailures(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	core := filepath.Join(dir, "core.xml")
	writeTestFile(t, core, `<economycore><ce>
		<file name="bad.xml" type="types"/>
		<file name="bad.xml" type="types"/>
		<file name="missing.xml" type="types"/>
		<file name="vars.xml" type="globals"/>
		<file name="tail.xml" type="types"/>
	</ce></economycore>`)
	writeTestFile(t, filepath.Join(dir, "bad.xml"), `<types><unknown/>`)
	writeTestFile(t, filepath.Join(dir, "vars.xml"), `<variables>
		<var name="X" value="0" type="bad" mod="1"/>
	</variables>`)
	writeTestFile(t, filepath.Join(dir, "tail.xml"), `<types><type/><Type/></types>`)

	options := Strict
	ds := options.ValidateEconomyCore(core)

	if len(ds) != 7 {
		t.Fatal(ds)
	}

	checkTreeRange(t, &ds[0], CodeValidateUnknownXMLElement, "bad.xml", "unknown")
	checkTreeRange(t, &ds[1], CodeParseInvalidXML, "bad.xml", "")
	checkTreeRange(t, &ds[2], CodeMergeMissingIncludeFile, "core.xml", "missing.xml")
	checkTreeRange(t, &ds[3], CodeValidateUnknownXMLAttribute, "vars.xml", "mod")
	checkTreeRange(t, &ds[4], CodeParseInvalidXML, "vars.xml", "bad")
	checkTreeRange(t, &ds[5], CodeValidateMissingRequiredAttr, "tail.xml", "<type/>")
	checkTreeRange(t, &ds[6], CodeValidateXMLNameCase, "tail.xml", "Type")
}

// TestMergedLimits checks effective pairs across differently ordered records.
func TestMergedLimits(t *testing.T) {
	t.Parallel()

	dir := resolvedTempDir(t)
	core := filepath.Join(dir, "core.xml")
	writeTestFile(t, core, `<economycore><ce>
  <file type="types" name="types.xml"/>
  <file type="events" name="events.xml"/>
  <file type="types" name="items.xml"/>
  <file type="events" name="limits.xml"/>
</ce></economycore>`)
	writeTestFile(t, filepath.Join(dir, "types.xml"), `<types>
  <type name="Other"/>
  <type name="A"><min>8</min><nominal>10</nominal><quantmax>40</quantmax></type>
</types>`)
	writeTestFile(t, filepath.Join(dir, "items.xml"), `<types>
  <type name="A"><nominal>3</nominal><quantmin>60</quantmin></type>
</types>`)
	writeTestFile(t, filepath.Join(dir, "events.xml"), `<events>
  <event name="E"><min>7</min></event>
</events>`)
	writeTestFile(t, filepath.Join(dir, "limits.xml"), `<events>
  <event name="E"><nominal>4</nominal><max>5</max></event>
</events>`)

	ds := Default.ValidateEconomyCore(core)
	if len(ds) != 5 || ds[0].Code != CodeMergeDuplicateTypeOverride {
		t.Fatal(ds)
	}

	for i, tc := range []struct {
		code                       lint.Code
		file, pointer, value       string
		other, otherPointer, bound string
	}{
		{CodeTypesMinGreaterThanNominal, "types.xml", "/type/1/min", "8", "items.xml", "/type/0/nominal", "3"},
		{CodeTypesQuantityRange, "items.xml", "/type/0/quantmin", "60", "types.xml", "/type/1/quantmax", "40"},
		{CodeEventsInvalidLimitWindow, "events.xml", "/event/0/min", "7", "limits.xml", "/event/0/nominal", "4"},
		{CodeEventsInvalidLimitWindow, "limits.xml", "/event/0/max", "5", "events.xml", "/event/0/min", "7"},
	} {
		d := &ds[i+1]
		checkTreeRange(t, d, tc.code, tc.file, tc.value)

		if d.Pointer != tc.pointer || len(d.RelatedLocations) != 1 {
			t.Fatal(d)
		}

		ref := d.RelatedLocations[0]
		if want := filepath.Join(dir, tc.other); ref.Path != want || ref.Pointer != tc.otherPointer {
			t.Fatalf("related location = %q %q, want %q %q", ref.Path, ref.Pointer, want, tc.otherPointer)
		}

		checkTreeSpan(t, ref.Path, ref.Start, ref.End, tc.bound)
	}
}

// TestStrictXMLTreeRoot checks that both load paths reject a second root.
func TestStrictXMLTreeRoot(t *testing.T) {
	t.Parallel()

	core := filepath.Join(t.TempDir(), "core.xml")
	writeTestFile(t, core, `<economycore/><other/>`)

	if _, err := LoadMergedEconomyCore(core); !errors.Is(err, ErrXMLMultipleRootElements) {
		t.Fatal(err)
	}

	options := Strict
	ds := options.ValidateEconomyCore(core)

	if len(ds) != 1 {
		t.Fatal(ds)
	}

	checkTreeRange(t, &ds[0], CodeParseInvalidXML, "core.xml", "<other/>")
}

// checkTreeRange verifies the rule and the document containing the offending field.
func checkTreeRange(t *testing.T, d *Finding, code lint.Code, file, want string) {
	t.Helper()

	if d.Code != code || filepath.Base(d.Path) != file {
		t.Fatalf("expected %s in %s, got %+v", codeToken(code), file, d)
	}

	checkTreeSpan(t, d.Path, d.Start, d.End, want)
}

// checkTreeSpan checks primary and related positions against the original file.
func checkTreeSpan(t *testing.T, path string, start, end lint.Position, want string) {
	t.Helper()

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if start.File != path || end.File != path || start.Line < 1 || end.Line < start.Line ||
		start.Offset < 0 || end.Offset < start.Offset || end.Offset > len(raw) ||
		string(raw[start.Offset:end.Offset]) != want || (want == "" && end.Offset != len(raw)) {
		t.Fatalf("expected %q in %s, got %+v to %+v", want, path, start, end)
	}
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

// writeTestFile writes UTF-8 test fixture to target path.
func writeTestFile(t *testing.T, path string, content string) {
	t.Helper()

	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile(%q) error: %v", path, err)
	}
}

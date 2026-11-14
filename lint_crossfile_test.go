// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"errors"
	"os"
	"path/filepath"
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

	diagnostics := AnalyzeLintEconomyCoreTree(corePath)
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

	diagnostics := AnalyzeLintEconomyCoreTree(a)
	if len(diagnostics) != 1 || !hasCode(diagnostics, CodeMergeIncludeCycle) {
		t.Fatalf("expected one cycle diagnostic, got %+v", diagnostics)
	}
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
	want := map[string]lint.Code{
		"nested.xml":  CodeMergeUnknownIncludeType,
		"bad.xml":     CodeParseInvalidXML,
		"missing.xml": CodeMergeMissingIncludeFile,
		"broken.xml":  CodeParseInvalidXML,
	}

	diagnostics := AnalyzeLintEconomyCoreTree(core)

	for i := range diagnostics {
		d := &diagnostics[i]
		name := filepath.Base(d.Path)

		code, ok := want[name]
		if !ok || d.Code != codeToken(code) || d.Severity != lint.SeverityError {
			t.Fatalf("unexpected diagnostic: %+v", d)
		}

		delete(want, name)
	}

	if len(want) != 0 {
		t.Fatalf("missing diagnostics: %v", want)
	}
}

// TestEconomyCoreRootFailures covers failures before any include can be visited.
func TestEconomyCoreRootFailures(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, "core.xml")
	writeTestFile(t, path, "<economycore>")

	diagnostics := AnalyzeLintEconomyCoreTree(path)
	if len(diagnostics) != 1 || !hasCode(diagnostics, CodeParseInvalidXML) {
		t.Fatalf("expected one XML decode failure, got %+v", diagnostics)
	}

	diagnostics = AnalyzeLintEconomyCoreTree(dir)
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

	diagnostics := AnalyzeLintEconomyCoreTree(core)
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

	diagnostics := AnalyzeLintEconomyCoreTree(core)
	if len(diagnostics) != 1 || !hasCode(diagnostics, CodeMergeLoadFailed) {
		t.Fatalf("expected one merge failure, got %+v", diagnostics)
	}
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

	diagnostics := AnalyzeLintEconomyCoreTree(corePath)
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

// writeTestFile writes UTF-8 test fixture to target path.
func writeTestFile(t *testing.T, path string, content string) {
	t.Helper()

	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile(%q) error: %v", path, err)
	}
}

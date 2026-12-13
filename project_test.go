// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
)

// countedFS reports repeated reads, including attempts to read missing targets.
type countedFS struct {
	fs.FS                // FS supplies read-only mission files.
	reads map[string]int // reads counts opens per mission-relative path.
}

// Open records the paths resolved by the project.
func (f countedFS) Open(name string) (fs.File, error) {
	f.reads[name]++

	return f.FS.Open(name)
}

// TestProjectSnapshot separates drafts, active sources and repeated includes.
func TestProjectSnapshot(t *testing.T) {
	t.Parallel()

	disk := fstest.MapFS{
		"db/types.xml": {Data: []byte(`<types>
  <type name="Other"/>
  <type name="Apple"><min>2</min><nominal>5</nominal><usage name="Town"/><usage name="Old"/></type>
</types>`)},
		"limits.xml": {Data: []byte(`<lists>
  <usageflags><usage name="Town"/><usage name="Farm"/></usageflags>
</lists>`)},
		"mod/core.xml": {Data: []byte(`<economycore>
  <ce folder="nested"><file name="patch.data" type="types"/></ce>
</economycore>`)},
		"mod/nested/patch.data": {Data: []byte("<types/>")},
	}
	source := countedFS{FS: disk, reads: make(map[string]int)}
	opts := ProjectOptions{
		FS:       source,
		Baseline: []MergeSource{{Path: "db/types.xml"}, {Path: "limits.xml", Kind: KindLimitsDefinition}},
		Core:     "core.xml",
		Drafts: map[string][]byte{
			"core.xml": []byte(`<economycore>
  <ce folder="mod">
    <file name="core.xml" type="economycore"/>
    <file name="core.xml" type="economycore"/>
  </ce>
</economycore>`),
			`mod\nested\patch.data`: []byte(`<types>
  <type name="Apple" extension="1"><nominal>0</nominal><usage name="Farm"/></type>
</types>`),
			"idle.xml": []byte(`<types><type name="Hidden"/></types>`),
		},
	}

	p, err := OpenProject(t.Context(), opts)
	if err != nil {
		t.Fatal(err)
	}

	clear(opts.Drafts["core.xml"])
	clear(opts.Drafts[`mod\nested\patch.data`])
	clear(disk["db/types.xml"].Data)

	if len(p.Files()) != 5 ||
		len(p.Sources()) != 4 ||
		len(p.Dependencies()) != 4 ||
		!p.IsDraft("mod/nested/patch.data") ||
		p.IsDraft("idle.xml") ||
		p.IsDraft("db/types.xml") {
		t.Fatal(p.Files(), p.Sources(), p.Dependencies())
	}

	if got := p.Names("type"); !slices.Equal(got, []string{"Apple", "Other"}) {
		t.Fatal(got)
	}

	if got := p.Names("usage"); !slices.Equal(got, []string{"Farm", "Town"}) {
		t.Fatal(got)
	}

	if refs := p.References("usage", "Farm"); len(refs) != 1 ||
		refs[0].Path != "mod/nested/patch.data" {
		t.Fatal(refs)
	}

	if defs := p.Definitions("usage", "Farm"); len(defs) != 1 ||
		defs[0].Path != "limits.xml" {
		t.Fatal(defs)
	}

	if defs := p.Definitions("type", "Apple"); len(defs) != 2 ||
		defs[1].Pointer != "/type/0/name" {
		t.Fatal(defs)
	}

	if refs := p.References("file", "mod/nested/patch.data"); len(refs) != 1 ||
		refs[0].Path != "mod/core.xml" {
		t.Fatal(refs)
	}

	for _, tc := range []struct{ path, token, target string }{
		{"mod/core.xml", "patch.data", "mod/nested/patch.data"},
		{"mod/nested/patch.data", "Farm", "limits.xml"},
	} {
		doc, ok := p.Document(tc.path)
		if !ok {
			t.Fatal(tc.path)
		}

		offset := bytes.Index(doc.Bytes(), []byte(tc.token))
		sym, ok := p.SymbolAt(tc.path, offset)

		if !ok || sym.Span.Start != offset {
			t.Fatal(sym)
		}

		if _, ok := p.SymbolAt(tc.path, sym.Span.End); ok {
			t.Fatal("matched the closing quote")
		}

		if loc, ok := p.Definition(sym.Binding.Domain, sym.Name); !ok || loc.Path != tc.target {
			t.Fatal(loc)
		}
	}

	checkOrigin(
		t, p, KindTypes,
		"/type/1/min", "db/types.xml", "/type/1/min", "<min>2</min>",
	)
	checkOrigin(
		t, p, KindTypes,
		"/type/1/nominal", "mod/nested/patch.data", "/type/0/nominal", "<nominal>0</nominal>",
	)

	if loc, ok := p.Origin(KindTypes, "/type/1/usage/1/name"); ok {
		t.Fatal(loc)
	}

	d, err := p.Merged(KindTypes)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Contains(d.Bytes(), []byte("<nominal>0</nominal>")) ||
		bytes.Contains(d.Bytes(), []byte("Old")) {
		t.Fatal(string(d.Bytes()))
	}

	ds := p.Validate(Strict)
	if countCode(ds, CodeValidateUnknownXMLAttribute) != 1 ||
		countCode(ds, CodeMergeDuplicateTypeOverride) != 1 {
		t.Fatal(ds)
	}

	if hasCode(p.Validate(Default), CodeValidateUnknownXMLAttribute) {
		t.Fatal("strict finding leaked")
	}

	for name, n := range source.reads {
		if n != 1 {
			t.Fatalf("%s read %d times", name, n)
		}
	}

	if len(source.reads) != 3 {
		t.Fatal(source.reads)
	}
}

// TestProjectEvents covers field inheritance and child lookup after a partial overlay.
func TestProjectEvents(t *testing.T) {
	t.Parallel()

	p, err := OpenProject(t.Context(), ProjectOptions{
		Baseline: []MergeSource{
			{Path: "events.xml"}, {Path: "more", Kind: KindEvents}, {Path: "types.xml"},
		},
		Drafts: map[string][]byte{
			"events.xml": []byte(`<events>
  <event name="E"><secondary>F</secondary><children>
    <child type="A"/><child type="B" min="1" max="4"/>
  </children></event>
  <event name="F"/>
</events>`),
			"more": []byte(`<events>
  <event name="E"><children><child type="B" max="5"/></children></event>
</events>`),
			"types.xml": []byte(`<types><type name="A"/></types>`),
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	const child = "/event/0/children/child/1"

	checkOrigin(t, p, KindEvents, child+"/min", "events.xml", child+"/min", "1")
	checkOrigin(t, p, KindEvents, child+"/max", "more", "/event/0/children/child/0/max", "5")

	if ds := p.Validate(Default); countCode(ds, CodeCrossRefMissingType) != 1 ||
		hasCode(ds, CodeCrossRefMissingEvent) {
		t.Fatal(ds)
	}

	if refs := p.References("type", "B"); len(refs) != 2 {
		t.Fatal(refs)
	}
}

// TestProjectPartialXML retains complete identifiers before an unfinished tag.
func TestProjectPartialXML(t *testing.T) {
	t.Parallel()

	const src = `<types><type name="Apple"><usage name="Town"/></type><type name="Pear"/></types>`

	before, _, _ := strings.Cut(src, "Pear")

	p, err := OpenProject(t.Context(), ProjectOptions{
		Baseline: []MergeSource{{Path: "types.xml"}, {Path: "cfglimitsdefinition.xml"}},
		Drafts: map[string][]byte{
			"types.xml":               []byte(before),
			"cfglimitsdefinition.xml": []byte(`<lists><usageflags><usage name="Town"/></usageflags></lists>`),
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, ok := p.Document("types.xml"); ok ||
		!hasCode(p.Validate(Strict), CodeParseInvalidXML) {
		t.Fatal("partial source became editable or lost its syntax error")
	}

	if names := p.Names("type"); !slices.Equal(names, []string{"Apple"}) {
		t.Fatal(names)
	}

	sym, ok := p.SymbolAt("types.xml", strings.Index(src, "Town"))
	if !ok || sym.Name != "Town" || sym.Binding.Domain != "usage" {
		t.Fatal(sym)
	}

	if loc, ok := p.Definition(sym.Binding.Domain, sym.Name); !ok ||
		loc.Path != "cfglimitsdefinition.xml" {
		t.Fatal(loc)
	}
}

// TestProjectEnvironment follows direct paths and resolves registered territory stems.
func TestProjectEnvironment(t *testing.T) {
	t.Parallel()

	const src = `<env><territories>
  <file path="env\hare.xml"/>
  <file path="env/hare.xml"/>
  <territory><file usable="hare"/><file path="env/other.xml"/></territory>
  <territory><file usable="unknown"/><file path="../outside.xml"/></territory>
</territories></env>`

	opts := ProjectOptions{
		Baseline: []MergeSource{{Path: "cfgenvironment.xml"}},
		Drafts: map[string][]byte{
			"cfgenvironment.xml": []byte(src),
			"env/hare.xml":       []byte("<territory-type/>"),
		},
	}

	p, err := OpenProject(t.Context(), opts)
	if err != nil {
		t.Fatal(err)
	}

	if len(p.Files()) != 3 || len(p.Dependencies()) != 3 || len(p.Sources()) != 1 {
		t.Fatal(p.Files(), p.Dependencies(), p.Sources())
	}

	for _, tc := range []struct{ token, domain, name string }{
		{`env\hare`, "file", "env/hare.xml"},
		{`hare"`, "territory", "hare"},
	} {
		sym, ok := p.SymbolAt("cfgenvironment.xml", strings.Index(src, tc.token))
		if !ok || sym.Binding.Domain != tc.domain || sym.Name != tc.name {
			t.Fatal(sym)
		}

		if loc, ok := p.Definition(tc.domain, tc.name); !ok || loc.Path != "env/hare.xml" {
			t.Fatal(loc)
		}
	}

	ds := p.Validate(Default)
	if countCode(ds, CodeMergeMissingIncludeFile) != 1 ||
		countCode(ds, CodeMergeIncludePathEscape) != 1 ||
		countCode(ds, CodeCrossRefMissingName) != 1 {
		t.Fatal(ds)
	}

	for i := range ds {
		d := &ds[i]
		if d.Path != "cfgenvironment.xml" || d.Pointer == "" ||
			!slices.Contains([]string{
				"unknown", "../outside.xml", "env/other.xml",
			}, src[d.Start.Offset:d.End.Offset]) {
			t.Fatal(d)
		}
	}

	opts.Drafts["cfgenvironment.xml"] = []byte(strings.Replace(src, "env/hare.xml", "other/hare.xml", 1))

	p, err = OpenProject(t.Context(), opts)
	if err != nil {
		t.Fatal(err)
	}

	if _, ok := p.Definition("territory", "hare"); ok ||
		len(p.Definitions("territory", "hare")) != 2 {
		t.Fatal("resolved an ambiguous stem")
	}
}

// TestProjectGameplay follows only effective branches and validates custom JSON filenames.
func TestProjectGameplay(t *testing.T) {
	t.Parallel()

	opts := ProjectOptions{
		Baseline: []MergeSource{{Path: "cfggameplay.json"}, {Path: "next", Kind: KindGameplay}},
		Drafts: map[string][]byte{
			"cfggameplay.json": []byte(`{"WorldsData":{"objectSpawnersArr":["old"]}}`),
			"next":             []byte(`{"WorldsData":{"objectSpawnersArr":["custom.data"]}}`),
			"custom.data":      []byte(`{"Objects":[],"extra":1}`),
		},
	}

	p, err := OpenProject(t.Context(), opts)
	if err != nil {
		t.Fatal(err)
	}

	edges := p.Dependencies()
	if len(edges) != 1 ||
		edges[0].Target.Kind != KindObjectSpawner ||
		edges[0].From.Path != "next" ||
		edges[0].From.Pointer != "/WorldsData/objectSpawnersArr/0" ||
		len(p.Files()) != 3 {
		t.Fatal(edges, p.Files())
	}

	if ds := p.Validate(
		StrictJSON,
	); countCode(ds, CodeValidateUnknownJSONKey) != 1 ||
		hasCode(ds, CodeMergeMissingIncludeFile) {
		t.Fatal(ds)
	}

	delete(opts.Drafts, "custom.data")

	broken, err := OpenProject(t.Context(), opts)
	if err != nil {
		t.Fatal(err)
	}

	ds := broken.Validate(Default)
	if len(ds) != 1 ||
		ds[0].Pointer != edges[0].From.Pointer ||
		ds[0].Path != "next" ||
		ds[0].Code != CodeMergeMissingIncludeFile {
		t.Fatal(ds)
	}

	if _, ok := p.Document("custom.data"); !ok {
		t.Fatal("previous snapshot changed")
	}
}

// TestProjectIndependentFailures keeps checks available outside a failed branch.
func TestProjectIndependentFailures(t *testing.T) {
	t.Parallel()

	opts := ProjectOptions{
		Baseline: []MergeSource{
			{Path: "types.xml"}, {Path: "patch", Kind: KindTypes},
			{Path: "events.xml"}, {Path: "cfglimitsdefinition.xml"}, {Path: "cfggameplay.json"},
		},
		Drafts: map[string][]byte{
			"types.xml": []byte(`<types>
  <type name="A"><min>8</min><nominal>10</nominal><usage name="Unknown"/></type>
  <type name="B"><min>5</min><nominal>2</nominal></type>
</types>`),
			"patch": []byte(`<types><type name="A"><nominal>3</nominal></type></types>`),
			"events.xml": []byte(`<events><event name="E">
  <secondary>Missing</secondary><children><child type="Absent"/></children>
</event></events>`),
			"cfglimitsdefinition.xml": []byte("<lists/>"),
			"cfggameplay.json":        []byte(`{"WorldsData":{"objectSpawnersArr":["absent.json"]}}`),
		},
	}

	p, err := OpenProject(t.Context(), opts)
	if err != nil {
		t.Fatal(err)
	}

	ds := p.Validate(Strict)
	if countCode(ds, CodeMergeMissingIncludeFile) != 1 ||
		countCode(ds, CodeCrossRefMissingEvent) != 1 ||
		countCode(ds, CodeCrossRefMissingType) != 1 ||
		countCode(ds, CodeCrossRefMissingName) != 1 ||
		countCode(ds, CodeTypesMinGreaterThanNominal) != 2 {
		t.Fatal(ds)
	}

	if loc, ok := p.Origin(KindTypes, "/type/0/nominal"); !ok || loc.Path != "patch" {
		t.Fatal(loc)
	}

	view, err := p.Merged(KindTypes)
	if err != nil {
		t.Fatal(err)
	}

	raw, err := view.JSON()
	if err != nil {
		t.Fatal(err)
	}

	if _, err := p.BuildOverride(KindTypes, raw); err != nil {
		t.Fatal(err)
	}

	// A missing types overlay affects child and dictionary checks, not secondary events.
	opts.Baseline = append(opts.Baseline, MergeSource{Kind: KindTypes, Path: "missing.xml"})

	p, err = OpenProject(t.Context(), opts)
	if err != nil {
		t.Fatal(err)
	}

	ds = p.Validate(Default)
	if countCode(ds, CodeCrossRefMissingEvent) != 1 ||
		hasCode(ds, CodeCrossRefMissingType) || hasCode(ds, CodeCrossRefMissingName) ||
		countCode(ds, CodeTypesMinGreaterThanNominal) != 1 {
		t.Fatal(ds)
	}

	if _, err := p.Merged(KindTypes); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
}

// TestProjectFailures rejects partial output but keeps usable editor inputs.
func TestProjectFailures(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	if p, err := OpenProject(ctx, ProjectOptions{}); p != nil ||
		!errors.Is(err, context.Canceled) {
		t.Fatal(p, err)
	}

	for _, name := range []string{"../bad", `..\bad`, "/outside", "D:/bad", ""} {
		if _, err := OpenProject(
			t.Context(),
			ProjectOptions{Core: "core", Drafts: map[string][]byte{name: nil}},
		); !errors.Is(
			err,
			ErrEconomyCoreIncludeEscape,
		) {
			t.Fatal(name, err)
		}
	}

	p, err := OpenProject(t.Context(), ProjectOptions{
		Core: "core",
		Drafts: map[string][]byte{
			"core": []byte(`<economycore>
  <ce folder="">
    <file name="bad" type="types"/><file name="bad" type="types"/>
    <file name="core" type="economycore"/><file name="../escape" type="events"/>
    <file name="good" type="events"/><file name="good" type="types"/>
  </ce>
</economycore>`),
			"bad":  []byte("<types><broken/>"),
			"good": []byte("<events/>"),
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, ok := p.Document("bad"); ok {
		t.Fatal("exposed partial document")
	}

	if _, ok := p.Document("good"); !ok {
		t.Fatal("lost valid sibling")
	}

	if _, err := p.Merged(KindEvents); err == nil {
		t.Fatal("published incomplete merge")
	}

	if _, err := p.BuildOverride(KindEvents, []byte("{}")); err == nil {
		t.Fatal("built partial override")
	}

	ds := p.Validate(Strict)
	if countCode(ds, CodeParseInvalidXML) != 1 ||
		countCode(ds, CodeMergeIncludeCycle) != 1 ||
		countCode(ds, CodeMergeIncludePathEscape) != 1 ||
		countCode(ds, CodeMergeLoadFailed) != 1 {
		t.Fatal(ds)
	}
}

// TestProjectConcurrentQueries checks caller ownership of cached results.
func TestProjectConcurrentQueries(t *testing.T) {
	t.Parallel()

	p, err := OpenProject(
		t.Context(), ProjectOptions{Root: "testdata/merge/main", Core: "cfgeconomycore.xml"},
	)
	if err != nil {
		t.Fatal(err)
	}

	var group sync.WaitGroup

	for range 4 {
		group.Go(func() {
			clear(p.Definitions("type", "PatchItemA"))
			clear(p.Sources())
			clear(p.Dependencies())

			for _, d := range p.Validate(Strict) {
				clear(d.RelatedLocations)
			}

			if _, err := p.Merged(KindTypes); err != nil {
				t.Error(err)
			}
		})
	}

	group.Wait()

	defs := p.Definitions("type", "PatchItemA")
	if len(defs) == 0 || !strings.HasSuffix(defs[0].Path, "types_patch.xml") {
		t.Fatal(defs)
	}
}

// TestProjectCatalogs requires active catalogs and ignores replaced references.
func TestProjectCatalogs(t *testing.T) {
	t.Parallel()

	opts := ProjectOptions{
		Baseline: []MergeSource{
			{Path: "types.xml"}, {Path: "patch", Kind: KindTypes},
			{Path: "cfgspawnabletypes.xml"},
		},
		Drafts: map[string][]byte{
			"types.xml": []byte(`<types>
  <type name="A"><usage name="Shadowed"/><tag name="OldTag"/></type>
</types>`),
			"patch": []byte(`<types>
  <type name="A"><usage name="Town"/><value name="Unknown"/></type>
</types>`),
			"cfgspawnabletypes.xml": []byte(`<spawnabletypes>
  <type name="A"><cargo preset="Missing"/></type>
</spawnabletypes>`),
			"cfglimitsdefinition.xml": []byte(`<lists>
  <usageflags><usage name="Town"/></usageflags>
</lists>`),
			"cfgrandompresets.xml": []byte("<randompresets/>"),
		},
	}

	for _, want := range []int{0, 3, 1} {
		p, err := OpenProject(t.Context(), opts)
		if err != nil {
			t.Fatal(err)
		}

		if def, ok := p.Definition("type", "A"); !ok || def.Path != "patch" {
			t.Fatal(def)
		}

		if len(p.References("usage", "Shadowed")) != 1 {
			t.Fatal("missing authored reference")
		}

		ds := p.Validate(Strict)
		if countCode(ds, CodeCrossRefMissingName) != want {
			t.Fatalf("expected %d, got %+v", want, ds)
		}

		for i := range ds {
			d := &ds[i]
			if d.Code != CodeCrossRefMissingName {
				continue
			}

			doc, ok := p.Document(d.Path)
			if !ok {
				t.Fatal(d)
			}

			name := string(doc.Bytes()[d.Start.Offset:d.End.Offset])
			if !slices.Contains([]string{"Unknown", "OldTag", "Missing"}, name) || d.Pointer == "" {
				t.Fatal(d, name)
			}
		}

		if want == 0 {
			opts.Baseline = append(
				opts.Baseline,
				MergeSource{Path: "cfglimitsdefinition.xml"},
				MergeSource{Path: "cfgrandompresets.xml"},
			)
		} else {
			opts.Drafts["cfglimitsdefinition.xml"] = []byte("<lists><usageflags><usage/></usageflags></lists>")
		}
	}
}

// BenchmarkProjectDefinition measures repeated navigation after the initial index build.
func BenchmarkProjectDefinition(b *testing.B) {
	data := []byte("<types>")
	for i := range 2048 {
		data = fmt.Appendf(data, `<type name="item%d"/>`, i)
	}

	offset := bytes.Index(data, []byte("item2047"))

	p, err := OpenProject(b.Context(), ProjectOptions{
		Baseline: []MergeSource{{Path: "types.xml"}},
		Drafts:   map[string][]byte{"types.xml": append(data, "</types>"...)},
	})
	if err != nil {
		b.Fatal(err)
	}

	if _, ok := p.SymbolAt("types.xml", offset); !ok {
		b.Fatal("missing symbol")
	}

	b.ReportAllocs()

	for b.Loop() {
		sym, _ := p.SymbolAt("types.xml", offset)
		if _, ok := p.Definition(sym.Binding.Domain, sym.Name); !ok {
			b.Fatal("missing definition")
		}
	}
}

// checkOrigin verifies the returned pointer and byte range against the actual source.
func checkOrigin(t *testing.T, p *Project, kind Kind, ptr, path, original, text string) {
	t.Helper()

	loc, ok := p.Origin(kind, ptr)
	if !ok || loc.Path != path || loc.Pointer != original {
		t.Fatalf("%s: %+v", ptr, loc)
	}

	d, ok := p.Document(path)
	if !ok {
		t.Fatal(path)
	}

	span, ok := d.Span(original)
	if !ok || span != loc.Span || string(d.Bytes()[span.Start:span.End]) != text {
		t.Fatal(loc, span)
	}
}

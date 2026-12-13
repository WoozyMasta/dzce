// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"cmp"
	"context"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"sort"
	"strings"
	"sync"
)

// ProjectOptions selects the active mission files for [OpenProject].
// Paths are relative to the mission root. An empty source reads only Drafts.
type ProjectOptions struct {
	// FS supplies virtual files. It must enforce its own directory boundary.
	// Use Root for a local mission directory.
	FS fs.FS

	// Drafts replace file contents by path, including unsaved new files.
	// A draft becomes active only through Baseline, Core or a dependency.
	Drafts map[string][]byte

	// Root is a local mission directory. Mutually exclusive with FS.
	Root string

	// Core is the optional entry point for nested economy includes.
	Core string

	// Baseline lists files in merge order before Core. Gameplay and
	// environment files activate their mission-relative dependencies.
	Baseline []MergeSource

	// MergeOptions controls accepted include types.
	MergeOptions
}

// Project is an immutable snapshot. Queries never read the filesystem.
// Open a new snapshot when changing the active files or their contents.
type Project struct {
	incomplete map[Kind]error          // incomplete retains the first failure affecting each merge.
	files      map[string]*projectFile // files caches one revision per mission path.
	origins    originIndex             // origins tracks contributions by merged record.
	symbols    func() symbolIndex      // symbols builds the navigation index on first use.
	result     MergedConfig            // result owns the merged values, never exposed by reference.
	order      []MergeSource           // order lists active inputs once in first-visit order.
	edges      []Dependency            // edges retains file declarations in traversal order.
	findings   []Finding               // findings contains load and cross-file checks.
}

// projectFile retains the first read, including a failed read, for all occurrences.
type projectFile struct {
	err     error     // err describes a read, indexing or decoding failure.
	partial *Document // partial retains diagnostics and XML symbols before a syntax error.
	doc     *Document // doc indexes a well-formed text source.
	kind    Kind      // kind is fixed by the first activation.
	data    []byte    // data holds the immutable native input.
	draft   bool      // draft indicates that the caller supplied the bytes.
}

// Location addresses an authored field in a project file.
type Location struct {
	// Path is the slash-separated mission path.
	Path string `json:"path"`
	// Pointer is the model field in the source document.
	Pointer string `json:"pointer"`
	// Span covers the original token in UTF-8 bytes.
	Span Span `json:"span"`
}

// Dependency links a file reference to its resolved mission path.
// Missing targets retain their edge so editors can invalidate dependents.
type Dependency struct {
	// Target identifies the referenced file and its declared format.
	Target MergeSource `json:"target"`
	// From locates the file declaration.
	From Location `json:"from"`
}

// symbolKey keeps identifiers from unrelated CE namespaces separate.
type symbolKey struct {
	domain string // domain is a [Binding] namespace.
	name   string // name preserves case and whitespace.
}

// symbolIndex separates declaration order from authored references.
type symbolIndex struct {
	rows map[string][]Symbol      // rows orders names by their original byte offsets.
	defs map[symbolKey][]Location // defs orders declarations by merge priority.
	refs map[symbolKey][]Location // refs keeps distinct physical references.
}

// OpenProject snapshots the selected files, including repeated includes in their original order.
//
// Invalid options, cancellation and root errors abort.
// File problems remain available through [Project.Validate] for editor use.
func OpenProject(ctx context.Context, options ProjectOptions) (*Project, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	loader := newProjectLoader(ctx, options.MergeOptions)
	loader.analysis = newCoreAnalysis()
	loader.fs = options.FS

	if options.Root != "" {
		if options.FS != nil {
			return nil, fmt.Errorf("%w: specify either Root or FS", ErrUnsupportedValue)
		}

		root, err := loader.openRoot(options.Root)
		if err != nil {
			return nil, err
		}

		defer func() { _ = root.Close() }()
	}

	loader.drafts = make(map[string][]byte, len(options.Drafts))
	for name, data := range options.Drafts {
		clean, err := missionPath(name)
		if err != nil {
			return nil, err
		}

		if _, ok := loader.drafts[clean]; ok {
			return nil, fmt.Errorf("%w: duplicate draft %q", ErrMergeConflict, clean)
		}

		loader.drafts[clean] = data
	}

	for _, base := range options.Baseline {
		path, err := missionPath(base.Path)
		if err != nil {
			return nil, err
		}

		if base.Kind == KindEconomyCore {
			return nil, fmt.Errorf("%w: use Core for %q", ErrUnsupportedKind, path)
		}

		if err := loader.merge(path, base.Kind); err != nil {
			kind := base.Kind
			if f := loader.project.files[path]; kind == KindUnknown && f != nil {
				kind = f.kind
			}

			loader.fail(kind, sourceLocation{path: path}, path, err)
		}

		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}

	if options.Core != "" {
		path, err := missionPath(options.Core)
		if err != nil {
			return nil, err
		}

		if err := loader.walk(path); err != nil {
			loader.fail(KindEconomyCore, sourceLocation{path: path}, path, err)
		}
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	loader.followGameplay()
	loader.followEnvironment()

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	p := loader.project
	p.findings = loader.analysis.finish(p)
	p.symbols = sync.OnceValue(p.indexSymbols)

	return p, nil
}

// Files lists active sources in first-visit order, including missing targets.
func (p *Project) Files() []MergeSource {
	return slices.Clone(p.order)
}

// Sources lists successfully merged baseline files and includes in priority order.
// Repeated entries are significant. Referenced JSON and territory files stay separate.
func (p *Project) Sources() []MergeSource {
	return slices.Clone(p.result.Sources)
}

// Dependencies returns file links in traversal order.
func (p *Project) Dependencies() []Dependency {
	return slices.Clone(p.edges)
}

// IsDraft reports whether the active file came from the caller's buffers.
func (p *Project) IsDraft(path string) bool {
	name, err := missionPath(path)
	f := p.files[name]

	return err == nil && f != nil && f.draft
}

// Document returns the authored revision for a well-formed active text file.
func (p *Project) Document(path string) (*Document, bool) {
	name, err := missionPath(path)
	f := p.files[name]

	if err != nil || f == nil || f.doc == nil {
		return nil, false
	}

	return f.doc, true
}

// Merged projects the effective model into a new editable document.
//
// Its spans address generated bytes.
// Use [Project.Origin] for source ranges.
// Only failures that could change this kind prevent a merged view.
func (p *Project) Merged(kind Kind) (*Document, error) {
	if err := p.incomplete[kind]; err != nil {
		return nil, err
	}

	value, ok := p.result.Get(kind)
	if !ok {
		return nil, fmt.Errorf("%w: %s is not active", ErrUnsupportedKind, kind)
	}

	raw, err := kind.Encode(value)
	if err != nil {
		return nil, err
	}

	return ParseDocument(kind, "", raw)
}

// Validate reports per-file findings once, followed by project checks.
// Shared declarations retain their individual related locations.
func (p *Project) Validate(mode ValidationMode) []Finding {
	var out []Finding

	invalid := make(map[Kind]bool)
	for kind := range p.incomplete {
		invalid[kind] = true
	}

	for _, src := range p.order {
		f := p.files[src.Path]
		if f.doc != nil {
			result := f.doc.Validate(mode)
			if result.ErrorCount != 0 {
				invalid[src.Kind] = true
			}

			out = append(out, result.Diagnostics...)
		} else if f.partial != nil {
			for j := range f.partial.findings {
				d := &f.partial.findings[j]
				if mode&StrictXML != 0 || !d.strict {
					out = append(out, *d)
				}
			}
		}
	}

	for i := range p.findings {
		d := p.findings[i]
		if f := p.files[d.Path]; f != nil && f.doc != nil &&
			(d.Code == CodeParseInvalidXML || d.Code == CodeParseInvalidJSON) {
			continue
		}

		d.RelatedLocations = slices.Clone(d.RelatedLocations)
		out = append(out, d)
	}

	return append(out, p.missingNames(invalid)...)
}

// SymbolAt finds the identifier under a UTF-8 byte offset.
//
// A file reference uses the resolved mission path so its name works with [Project.Definition].
func (p *Project) SymbolAt(path string, offset int) (Symbol, bool) {
	name, err := missionPath(path)
	if err != nil {
		return Symbol{}, false
	}

	rows := p.symbols().rows[name]
	i := sort.Search(len(rows), func(i int) bool { return rows[i].Span.End > offset })

	if i == len(rows) || offset < rows[i].Span.Start {
		return Symbol{}, false
	}

	return rows[i], true
}

// Definition returns the effective declaration.
// The territory domain resolves a usable stem to its registered file.
//
// A duplicate in the same source or an ambiguous dictionary entry has no unique definition.
// Use [Project.Definitions] to inspect the possible targets.
func (p *Project) Definition(domain, name string) (Location, bool) {
	defs := p.symbols().defs[symbolKey{domain, name}]
	if len(defs) == 0 {
		return Location{}, false
	}

	if len(defs) > 1 {
		switch domain {
		case "type", "global", "event":
			for i := 1; i < len(defs); i++ {
				if defs[i].Path == defs[i-1].Path {
					return Location{}, false
				}
			}

		default:
			return Location{}, false
		}
	}

	return defs[len(defs)-1], true
}

// Definitions lists authored declarations in ascending priority.
//
// For a keyed overlay the last declaration has priority.
// Fields may be inherited.
func (p *Project) Definitions(domain, name string) []Location {
	return slices.Clone(p.symbols().defs[symbolKey{domain, name}])
}

// References lists authored uses, including those shadowed by later overlays.
// For the file domain, pass the resolved mission path.
func (p *Project) References(domain, name string) []Location {
	return slices.Clone(p.symbols().refs[symbolKey{domain, name}])
}

// Names returns sorted unique declarations for completion in a binding domain.
func (p *Project) Names(domain string) []string {
	var names []string

	for key := range p.symbols().defs {
		if key.domain == domain {
			names = append(names, key.name)
		}
	}

	slices.Sort(names)

	return names
}

// indexSymbols visits each physical source once at its last merge position.
func (p *Project) indexSymbols() symbolIndex {
	index := symbolIndex{
		rows: make(map[string][]Symbol),
		defs: make(map[symbolKey][]Location),
		refs: make(map[symbolKey][]Location),
	}

	// File links include their enclosing CE folder or mission base.
	// Keep one physical occurrence even if a nested core was expanded twice.
	seen := make(map[Location]bool)

	for _, edge := range p.edges {
		from := edge.From
		if seen[from] {
			continue
		}

		seen[from] = true
		if edge.Target.Kind == KindTerritories && strings.HasPrefix(from.Pointer, "/territories/file/") {
			// Several profiles may use one registration.
			// Distinct paths with the same stem remain ambiguous for Definition.
			base := path.Base(edge.Target.Path)
			key := symbolKey{"territory", strings.TrimSuffix(base, path.Ext(base))}
			target := Location{Path: edge.Target.Path}

			if !slices.Contains(index.defs[key], target) {
				index.defs[key] = append(index.defs[key], target)
			}
		}

		index.rows[from.Path] = append(index.rows[from.Path], Symbol{
			Name: edge.Target.Path, Pointer: from.Pointer, Span: from.Span,
			Binding: Binding{Domain: "file"},
		})
	}

	order := append(slices.Clone(p.order), p.result.Sources...)
	last := make(map[string]int, len(p.order))

	for i, src := range order {
		last[src.Path] = i
	}

	for i, src := range order {
		if last[src.Path] != i {
			continue
		}

		f := p.files[src.Path]
		doc := f.doc

		if doc == nil {
			// Completed tokens before an XML syntax error still have reliable byte positions.
			// Never expose a partial document for editing.
			doc = f.partial
			if doc == nil || len(doc.source.nodes) == 0 {
				continue
			}

			root := doc.source.xmlRoot()
			if string(root.local(root.name())) != doc.format.XMLRoot {
				continue
			}
		} else {
			key := symbolKey{"file", src.Path}
			index.defs[key] = []Location{{Path: src.Path, Span: Span{End: len(doc.source.data)}}}
		}

		if src.Kind == KindEnvironment {
			for _, sym := range doc.Symbols() {
				if sym.Binding.Domain == "territory" {
					index.rows[src.Path] = append(index.rows[src.Path], sym)
				}
			}
		}

		if src.Kind == KindEconomyCore || src.Kind == KindGameplay || src.Kind == KindEnvironment {
			slices.SortFunc(index.rows[src.Path], func(a, b Symbol) int {
				return cmp.Compare(a.Span.Start, b.Span.Start)
			})
		} else {
			index.rows[src.Path] = doc.Symbols()
		}

		for _, sym := range index.rows[src.Path] {
			key := symbolKey{sym.Binding.Domain, sym.Name}
			loc := Location{Path: src.Path, Pointer: sym.Pointer, Span: sym.Span}
			target := index.refs

			if sym.Binding.Definition {
				target = index.defs
			}

			target[key] = append(target[key], loc)
		}
	}

	return index
}

// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package project

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"

	"github.com/woozymasta/dzce"
	"github.com/woozymasta/dzce/diagnostic"
	"github.com/woozymasta/dzce/editor"
	"github.com/woozymasta/dzce/internal/revision"
	"github.com/woozymasta/dzce/internal/source"
	"github.com/woozymasta/dzce/internal/xmlindex"
	"github.com/woozymasta/dzce/model"
)

// MergeSource describes one included file consumed during merge.
type MergeSource struct {
	// Kind selects the CE decoder.
	Kind dzce.Kind `json:"kind"`

	// Path is mission-relative in projects and absolute in disk-only merges.
	Path string `json:"path"`
}

// MergeOptions configures economycore include processing behavior.
type MergeOptions struct {
	// RelaxedIncludeTypes allows include `type` values outside strict wiki set.
	//
	// When enabled, include kind resolution fallback order is:
	//  1. strict wiki mapping
	//     (`types`, `spawnabletypes`, `globals`, `economy`, `events`, `messages`, plus `economycore`)
	//  2. direct kind names known to registry
	//     (`undergroundtriggers`, `gameplay`, `effectarea`, and so on)
	//  3. kind detection from include file name/path (`DetectKind`)
	RelaxedIncludeTypes bool
}

// MergedConfig contains merged CE payload grouped by kind.
type MergedConfig struct {
	// Values stores merged payload by CE kind.
	Values map[dzce.Kind]any
	// Sources stores consumed include sources in load order.
	Sources []MergeSource
}

// projectLoader owns the file provider only for the duration of a load.
type projectLoader struct {
	ctx      context.Context      // ctx cancels traversal between inputs.
	fs       fs.FS                // fs provides files absent from drafts.
	project  *Project             // project accumulates the snapshot.
	analysis *economyCoreAnalysis // analysis is nil for fail-fast merges.
	stack    map[string]bool      // stack tracks the active core chain.
	drafts   map[string][]byte    // drafts contains normalized caller paths.
	worlds   *editor.Document     // worlds supplies effective gameplay world references.
	player   *editor.Document     // player supplies effective gameplay gear references.
	root     string               // root is the resolved directory for local path checks.
	options  MergeOptions         // options selects the include dialect.
	diskOnly bool                 // diskOnly retains absolute paths for the filesystem APIs.
	strict   bool                 // strict enables structural diagnostics for tree checks alone.
}

// economyCoreDocumentError identifies a failure inside a referenced file.
type economyCoreDocumentError struct {
	error              // error retains the decoder or merge context.
	file  *projectFile // file supplies the source index and conversion status.
}

// Get returns merged payload for requested kind.
func (config *MergedConfig) Get(kind dzce.Kind) (any, bool) {
	if config == nil || config.Values == nil {
		return nil, false
	}

	value, ok := config.Values[kind]

	return value, ok
}

// LoadMergedEconomyCore loads economycore tree and merges included CE files.
//
// Input path can be any economycore XML file name.
// Include entries are resolved relative to each currently processed economycore file
// and its `<ce folder=...>` value.
// Include type is resolved only from `<file type="...">`
// and must match wiki-compatible include set (plus recursive `economycore`).
func LoadMergedEconomyCore(path string) (*MergedConfig, error) {
	return LoadMergedEconomyCoreWithOptions(path, MergeOptions{})
}

// LoadMergedEconomyCoreWithOptions loads economycore tree with custom options.
func LoadMergedEconomyCoreWithOptions(
	path string,
	options MergeOptions,
) (*MergedConfig, error) {
	loader := newProjectLoader(context.Background(), options)
	if err := loader.loadDisk(path); err != nil {
		return nil, err
	}

	return &loader.project.result, nil
}

// Unwrap preserves decoder and merge errors.
func (e *economyCoreDocumentError) Unwrap() error { return e.error }

// newProjectLoader creates a single cache shared by the baseline and all includes.
func newProjectLoader(ctx context.Context, options MergeOptions) *projectLoader {
	return &projectLoader{
		ctx:     ctx,
		options: options,
		stack:   make(map[string]bool),
		project: &Project{
			files:      make(map[string]*projectFile),
			incomplete: make(map[dzce.Kind]error),
			origins:    make(originIndex),
			result:     MergedConfig{Values: make(map[dzce.Kind]any)},
		},
	}
}

// loadDisk keeps the disk-only APIs rooted at the resolved entry point.
func (l *projectLoader) loadDisk(name string) error {
	abs, err := filepath.Abs(name)
	if err != nil {
		return fmt.Errorf("resolve economycore %q: %w", name, err)
	}

	target, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return fmt.Errorf("resolve economycore %q: %w", name, err)
	}

	root, err := l.openRoot(filepath.Dir(target))
	if err != nil {
		return err
	}

	defer func() { _ = root.Close() }()

	l.diskOnly = true

	return l.walk(filepath.Base(target))
}

// openRoot confines all local reads even if a link changes during traversal.
func (l *projectLoader) openRoot(dir string) (*os.Root, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("open mission %q: %w", dir, err)
	}

	l.root = dir
	l.fs = root.FS()

	return root, nil
}

// label preserves the absolute paths used by the standalone disk APIs.
func (l *projectLoader) label(name string) string {
	if l.diskOnly {
		return filepath.Join(l.root, name)
	}

	return name
}

// read records the first result for a path, including missing files.
func (l *projectLoader) read(name string, kind dzce.Kind) (*projectFile, error) {
	if err := l.ctx.Err(); err != nil {
		return nil, err
	}

	if f, ok := l.project.files[name]; ok {
		if kind != dzce.KindUnknown && f.kind != kind {
			return nil, fmt.Errorf("%w: %q declared as %s and %s", ErrMergeConflict, name, f.kind, kind)
		}

		return f, f.err
	}

	f := &projectFile{kind: kind}
	l.project.files[name] = f
	label := l.label(name)

	if data, ok := l.drafts[name]; ok {
		f.data = data
		f.draft = true
	} else if l.fs == nil {
		f.err = fs.ErrNotExist
	} else {
		if l.root != "" {
			f.err = ensureEconomyCoreIncludeWithinRoot(l.root, filepath.Join(l.root, name))
		}

		if f.err == nil {
			f.data, f.err = fs.ReadFile(l.fs, name)
		}
	}

	if f.kind == dzce.KindUnknown {
		f.kind = dzce.DetectContent(name, f.data)
	}

	l.project.order = append(l.project.order, MergeSource{Path: name, Kind: f.kind})

	if f.err != nil {
		f.data = nil
		f.err = fmt.Errorf("read %q: %w", label, f.err)

		return f, f.err
	}

	format, known := f.kind.Format()
	if !known {
		f.err = fmt.Errorf("%w: %s", dzce.ErrUnknownFileKind, label)

		return f, f.err
	}

	if format.Schema != "" && l.analysis != nil {
		doc, err := editor.Parse(f.kind, label, f.data)
		f.data = nil // The revision owns a copy, including for drafts.

		if err != nil {
			if partial, ok := errors.AsType[*editor.ParseError](err); ok {
				snapshot := *partial
				f.partial = &snapshot
			}
		}

		if l.strict {
			var findings []diagnostic.Finding

			if doc != nil {
				findings = (*revision.Snapshot)(doc).Findings(true)
			} else if f.partial != nil {
				findings = f.partial.Findings(true)
			}

			diagnostic.Sort(findings)

			l.analysis.diagnostics = append(l.analysis.diagnostics, findings...)
		}

		if err != nil {
			f.err = &economyCoreDocumentError{error: fmt.Errorf("read %q: %w", label, err), file: f}

			return f, f.err
		}

		f.doc = doc
	}

	return f, nil
}

// walk expands every include occurrence, even when its file is already cached.
func (l *projectLoader) walk(name string) error {
	if l.stack[name] {
		return fmt.Errorf("%w: %s", ErrEconomyCoreCycle, l.label(name))
	}

	l.stack[name] = true

	defer delete(l.stack, name)

	f, err := l.read(name, dzce.KindEconomyCore)
	if err != nil {
		return err
	}

	value, err := f.decode()
	if err != nil {
		return fmt.Errorf("decode economycore %q: %w", l.label(name), err)
	}

	core := value.(*model.EconomyCoreFile)

	var root xmlindex.Element

	if f.doc != nil {
		root = (*revision.Snapshot)(f.doc).Root()
	}

	for i, group := range root.Records("ce", len(core.CE)) {
		ce := &core.CE[i]
		for j, row := range group.Records("file", len(ce.Files)) {
			if err := l.ctx.Err(); err != nil {
				return err
			}

			include := ce.Files[j]

			target, err := resolveMissionPath(path.Dir(name), ce.Folder, include.Name)
			kind := resolveIncludeKind(include.Type, include.Name, l.options)

			if err == nil {
				err = l.include(name, target, kind, include, row)
			}

			if err != nil {
				if l.analysis == nil {
					return err
				}

				field := "@name"
				if errors.Is(err, dzce.ErrUnknownFileKind) {
					field = "@type"
				}

				l.fail(kind, row.Location(l.label(name), field), target, err)
			}
		}
	}

	return nil
}

// include records the declaration before descending, including unresolved targets.
func (l *projectLoader) include(
	parent, name string,
	kind dzce.Kind,
	include model.EconomyCoreCEFile,
	row xmlindex.Element,
) error {
	if !l.diskOnly {
		loc := row.Location(parent, "@name")
		l.project.edges = append(l.project.edges, Dependency{
			From: Location{
				Path:    parent,
				Pointer: loc.Pointer,
				Span:    editor.Span{Start: loc.Start.Offset, End: loc.End.Offset},
			},
			Target: MergeSource{Kind: kind, Path: name},
		})
	}

	switch kind {
	case dzce.KindUnknown:
		return fmt.Errorf(
			"%w: type=%q file=%q in %q",
			dzce.ErrUnknownFileKind, include.Type, include.Name, l.label(parent),
		)

	case dzce.KindEconomyCore:
		return l.walk(name)

	default:
		return l.merge(name, kind)
	}
}

// resolveIncludeKind resolves include kind according to selected mode.
func resolveIncludeKind(
	includeType string,
	includePath string,
	options MergeOptions,
) dzce.Kind {
	kind := dzce.KindFromEconomyCoreType(includeType)
	if kind != dzce.KindUnknown {
		return kind
	}

	if !options.RelaxedIncludeTypes {
		return dzce.KindUnknown
	}

	if kind = dzce.ParseKind(includeType); kind != dzce.KindUnknown {
		return kind
	}

	return dzce.DetectKind(includePath)
}

// decode retains the first failure for subsequent references.
func (f *projectFile) decode() (any, error) {
	if f.err != nil {
		return nil, f.err
	}

	var (
		value any
		err   error
	)

	if f.doc != nil {
		value, err = (*revision.Snapshot)(f.doc).Decoded()
	} else {
		value, err = f.kind.Decode(f.data)
	}

	if err != nil {
		f.err = &economyCoreDocumentError{error: err, file: f}

		return nil, f.err
	}

	return value, nil
}

// merge decodes a private value for each occurrence because merge policies
// may mutate nested pointers and append to slices in earlier contributions.
func (l *projectLoader) merge(name string, kind dzce.Kind) error {
	f, err := l.read(name, kind)
	if err != nil {
		return err
	}

	kind = f.kind
	if kind == dzce.KindEconomyCore {
		return fmt.Errorf("%w: use Core for %q", dzce.ErrUnsupportedKind, name)
	}

	p := l.project
	label := l.label(name)
	current := p.result.Values[kind]

	value, err := f.decodeInclude(current)
	if err != nil {
		f.err = &economyCoreDocumentError{
			error: fmt.Errorf("decode %q as %q: %w", label, kind, err),
			file:  f,
		}

		return f.err
	}

	merged, err := mergeKindValue(kind, current, value)
	if err != nil {
		return &economyCoreDocumentError{
			error: fmt.Errorf("merge %q as %q: %w", label, kind, err),
			file:  f,
		}
	}

	if l.analysis != nil && f.doc != nil {
		root := (*revision.Snapshot)(f.doc).Root()

		switch file := value.(type) {
		case *model.TypesFile:
			l.analysis.recordTypes(label, root, file)

		case *model.EventsFile:
			l.analysis.recordEvents(f.doc, file, merged.(*model.EventsFile), p.origins)

		case *model.GameplayFile:
			if file.WorldsData != nil {
				l.worlds = f.doc
			}

			if file.PlayerData != nil {
				l.player = f.doc
			}
		}

		if !l.diskOnly || kind == dzce.KindTypes {
			p.origins.record(f.doc, value, merged)
		}
	}

	p.result.Values[kind] = merged
	p.result.Sources = append(p.result.Sources, MergeSource{Kind: kind, Path: label})

	return nil
}

// fail blocks only merges that the failed input could have changed.
func (l *projectLoader) fail(kind dzce.Kind, ref source.Location, target string, err error) {
	incomplete := l.project.incomplete
	if kind == dzce.KindEconomyCore || kind == dzce.KindUnknown {
		// A missing subtree can contain any include allowed by the dialect.
		for _, c := range dzce.Formats() {
			k := c.Kind
			if (l.options.RelaxedIncludeTypes || c.IncludeType != "") && incomplete[k] == nil {
				incomplete[k] = err
			}
		}
	} else if incomplete[kind] == nil {
		incomplete[kind] = err
	}

	l.analysis.recordFailure(ref, l.label(target), err)
}

// decodeInclude seeds only weather switches.
// Present sections still replace whole branches.
func (f *projectFile) decodeInclude(current any) (any, error) {
	if previous, ok := current.(*model.WeatherFile); f.kind == dzce.KindWeather &&
		ok && previous != nil {
		raw := f.data
		if f.doc != nil {
			raw = f.doc.Bytes()
		}

		return model.DecodeXMLWithDefaults(raw, model.WeatherFile{
			Reset:  previous.Reset,
			Enable: previous.Enable,
		})
	}

	if f.doc != nil {
		return f.doc.Decode()
	}

	return f.kind.Decode(f.data)
}

// followGameplay expands only the winning branches.
// Referenced files are independent inputs, not overlays of one another.
func (l *projectLoader) followGameplay() {
	value, ok := l.project.result.Values[dzce.KindGameplay].(*model.GameplayFile)
	if !ok {
		return
	}

	if w := value.WorldsData; w != nil {
		l.followFiles(
			l.worlds,
			"/WorldsData/objectSpawnersArr",
			w.ObjectSpawnersArr,
			dzce.KindObjectSpawner,
		)
		l.followFiles(
			l.worlds,
			"/WorldsData/playerRestrictedAreaFiles",
			w.PlayerRestrictedAreaFiles,
			dzce.KindPlayerRestrictedArea,
		)
	}

	if player := value.PlayerData; player != nil {
		l.followFiles(
			l.player,
			"/PlayerData/spawnGearPresetFiles",
			player.SpawnGearPresetFiles,
			dzce.KindGameplayGearPresets,
		)
	}
}

// followFiles uses the final decoded list and original JSON token ranges.
func (l *projectLoader) followFiles(doc *editor.Document, prefix string, names []string, kind dzce.Kind) {
	if doc == nil || len(names) == 0 {
		return
	}

	links := make([]diagnostic.Finding, len(names))
	for i := range links {
		links[i].Path = doc.Path()
		links[i].Pointer = fmt.Sprintf("%s/%d", prefix, i)
	}

	indexJSON := (*revision.Snapshot)(doc).JSON()
	indexJSON.LocateFields(doc.Path(), links, nil)

	for i, name := range names {
		if l.ctx.Err() != nil {
			return
		}

		link := &links[i]
		start, end := link.Start, link.End

		if end.Offset > start.Offset+1 {
			start.Offset++
			start.Column++
			end.Offset--
			end.Column--
		}

		l.followDependency(source.Location{
			Path:    doc.Path(),
			Pointer: link.Pointer,
			Start:   start,
			End:     end,
		}, name, kind)
	}
}

// followEnvironment visits both registered files and direct profile paths.
// Usable identifiers are resolved against registrations by the symbol index.
func (l *projectLoader) followEnvironment() {
	for _, src := range l.project.order {
		if src.Kind != dzce.KindEnvironment {
			continue
		}

		doc := l.project.files[src.Path].doc
		if doc == nil {
			continue
		}

		for _, sym := range doc.Symbols() {
			if l.ctx.Err() != nil {
				return
			}

			if sym.Binding.Domain == "file" {
				l.followDependency(source.Location{
					Path:    doc.Path(),
					Pointer: sym.Pointer,
					Start:   doc.Position(sym.Span.Start),
					End:     doc.Position(sym.Span.End),
				}, sym.Name, dzce.KindTerritories)
			}
		}
	}
}

// followDependency indexes a standalone mission file without merging it.
func (l *projectLoader) followDependency(ref source.Location, name string, kind dzce.Kind) {
	target, err := missionPath(name)
	if err == nil {
		l.project.edges = append(l.project.edges, Dependency{
			From: Location{
				Path:    ref.Path,
				Pointer: ref.Pointer,
				Span:    editor.Span{Start: ref.Start.Offset, End: ref.End.Offset},
			},
			Target: MergeSource{Kind: kind, Path: target},
		})

		var f *projectFile

		f, err = l.read(target, kind)
		if err == nil {
			_, err = f.decode()
		}
	}

	if err != nil {
		l.analysis.recordFailure(ref, target, err)
	}
}

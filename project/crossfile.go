// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package project

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/woozymasta/dzce"
	"github.com/woozymasta/dzce/diagnostic"
	"github.com/woozymasta/dzce/internal/limits"
	"github.com/woozymasta/dzce/internal/source"
	"github.com/woozymasta/dzce/internal/xmlindex"
	"github.com/woozymasta/dzce/model"
	"github.com/woozymasta/dzce/validate"
)

// economyCoreAnalysis collects findings without changing the loader's merge order.
type economyCoreAnalysis struct {
	events      map[eventLink]source.Location // events tracks the winning definition of each merged reference.
	typeSources map[string][]source.Location  // typeSources lists distinct files in order of last inclusion.
	failures    map[includeFailure]struct{}   // failures suppresses repeated reports through shared branches.

	diagnostics []diagnostic.Finding // diagnostics collects findings in traversal order.
}

// includeFailure identifies a failed operation at its diagnostic location.
type includeFailure struct {
	path    string // path identifies the failed target.
	message string // message distinguishes different references in the same file.
}

// ValidateEconomyCore checks includes, overrides, merged limits and event references.
//
// Strict also checks XML structure once per path and kind.
// Per-file semantic checks are separate.
// A failed merge skips only checks that depend on the missing data.
func ValidateEconomyCore(path string, m validate.Mode) []diagnostic.Finding {
	rootPath := strings.TrimSpace(path)
	if rootPath == "" {
		return nil
	}

	loader := newProjectLoader(context.Background(), MergeOptions{})
	loader.analysis = newCoreAnalysis()
	loader.strict = m&validate.StrictXML != 0

	if err := loader.loadDisk(rootPath); err != nil {
		loader.analysis.recordFailure(source.Location{Path: rootPath}, rootPath, err)
	}

	return loader.analysis.finish(loader.project)
}

// newCoreAnalysis shares the same include diagnostics across both entry points.
func newCoreAnalysis() *economyCoreAnalysis {
	return &economyCoreAnalysis{
		events:      make(map[eventLink]source.Location),
		typeSources: make(map[string][]source.Location),
		failures:    make(map[includeFailure]struct{}),
	}
}

// finish evaluates references only after every override has been applied.
func (analysis *economyCoreAnalysis) finish(p *Project) []diagnostic.Finding {
	diagnostics := analysis.diagnostics
	for _, name := range analysis.overrideNames() {
		sources := analysis.typeSources[name]
		last := len(sources) - 1
		d := sources[last].Diagnostic(
			diagnostic.MergeDuplicateTypeOverride,
			fmt.Sprintf(
				"type %q appears in %d include files and uses override merge semantics",
				name, len(sources),
			),
		)

		for _, source := range sources[:last] {
			d.RelatedLocations = append(d.RelatedLocations, diagnostic.RelatedLocation{
				Pointer: source.Pointer,
				Path:    source.Path,
				Start:   source.Start,
				End:     source.End,
				Message: "Earlier type definition",
			})
		}

		diagnostics = append(diagnostics, d)
	}

	diagnostics = append(diagnostics, p.mergedLimits()...)
	if p.incomplete[dzce.KindEvents] == nil {
		diagnostics = append(diagnostics, analysis.analyzeMergedCrossRefs(p)...)
	}

	return diagnostics
}

// recordFailure points to the declaring reference unless the target itself is invalid.
func (analysis *economyCoreAnalysis) recordFailure(ref source.Location, target string, err error) {
	code := diagnostic.MergeLoadFailed
	doc, inDocument := errors.AsType[*economyCoreDocumentError](err)

	var format dzce.Format

	if inDocument {
		format, _ = doc.file.kind.Format()
	}

	switch {
	case errors.Is(err, ErrEconomyCoreCycle):
		code = diagnostic.MergeIncludeCycle

	case errors.Is(err, os.ErrNotExist):
		code = diagnostic.MergeMissingIncludeFile

	case errors.Is(err, ErrEconomyCoreIncludeEscape):
		code = diagnostic.MergeIncludePathEscape

	case errors.Is(err, dzce.ErrUnknownFileKind):
		code = diagnostic.MergeUnknownIncludeType

	case inDocument && format.Encoding == "json":
		code = diagnostic.ParseInvalidJSON

	case inDocument && format.Encoding != "xml":
		code = diagnostic.ParseInvalidContent

	case inDocument && !errors.Is(err, ErrMergeConflict):
		code = diagnostic.ParseInvalidXML
	}

	// Shared branches can encounter the same failed target more than once.
	key := includeFailure{path: target, message: err.Error()}
	if code == diagnostic.MergeIncludePathEscape || code == diagnostic.MergeUnknownIncludeType {
		key.path = ref.Path
	}

	if _, seen := analysis.failures[key]; seen {
		return
	}

	analysis.failures[key] = struct{}{}

	var d diagnostic.Finding

	if inDocument {
		d = doc.diagnostic(target, code, key.message)
	} else {
		d = ref.Diagnostic(code, key.message)
	}

	analysis.diagnostics = append(analysis.diagnostics, d)
}

// recordTypes captures source names before later includes modify the merged document.
func (analysis *economyCoreAnalysis) recordTypes(path string, root xmlindex.Element, file *model.TypesFile) {
	for i, row := range root.Records("type", len(file.Types)) {
		name := limits.EntityName(file.Types[i].Name)
		if name == "" {
			continue
		}

		// Re-including a file restores its priority without adding another source.
		sources := analysis.typeSources[name]
		previous := slices.IndexFunc(sources, func(src source.Location) bool { return src.Path == path })

		if previous >= 0 {
			sources = slices.Delete(sources, previous, previous+1)
		}

		analysis.typeSources[name] = append(sources, row.Location(path, "@name"))
	}
}

// overrideNames orders only the names defined by multiple files.
func (analysis *economyCoreAnalysis) overrideNames() []string {
	var names []string

	for name, sources := range analysis.typeSources {
		if len(sources) > 1 {
			names = append(names, name)
		}
	}

	slices.Sort(names)

	return names
}

// analyzeMergedCrossRefs runs reference checks on merged CE payload.
func (analysis *economyCoreAnalysis) analyzeMergedCrossRefs(p *Project) []diagnostic.Finding {
	eventsFile, _ := p.result.Values[dzce.KindEvents].(*model.EventsFile)
	if eventsFile == nil {
		return nil
	}

	var diagnostics []diagnostic.Finding

	// Missing types invalidate child references but not secondary events.
	var typeSet map[string]struct{}

	if types, _ := p.result.Values[dzce.KindTypes].(*model.TypesFile); types != nil &&
		p.incomplete[dzce.KindTypes] == nil {
		typeSet = make(map[string]struct{}, len(types.Types))
		for i := range types.Types {
			if name := limits.EntityName(types.Types[i].Name); name != "" {
				typeSet[name] = struct{}{}
			}
		}
	}

	eventSet := make(map[string]struct{}, len(eventsFile.Events))
	for index := range eventsFile.Events {
		nameKey := limits.EntityName(eventsFile.Events[index].Name)
		if nameKey == "" {
			continue
		}

		eventSet[nameKey] = struct{}{}
	}

	for eventIndex := range eventsFile.Events {
		event := eventsFile.Events[eventIndex]
		if event.Secondary != nil {
			secondary := limits.EntityName(*event.Secondary)
			if secondary != "" {
				if _, ok := eventSet[secondary]; !ok {
					source := analysis.events[eventLink{event: eventIndex, child: -1}]
					diagnostics = append(diagnostics, source.Diagnostic(
						diagnostic.CrossRefMissingEvent,
						fmt.Sprintf(
							"event %q references unknown secondary event %q",
							event.Name,
							*event.Secondary,
						),
					))
				}
			}
		}

		if typeSet == nil || event.Children == nil {
			continue
		}

		for childIndex := range event.Children.Children {
			childType := limits.EntityName(event.Children.Children[childIndex].Type)
			if childType == "" {
				continue
			}

			if _, ok := typeSet[childType]; ok {
				continue
			}

			source := analysis.events[eventLink{event: eventIndex, child: childIndex}]
			diagnostics = append(diagnostics, source.Diagnostic(
				diagnostic.CrossRefMissingType,
				fmt.Sprintf(
					"event %q child references unknown type %q",
					event.Name,
					event.Children.Children[childIndex].Type,
				),
			))
		}
	}

	return diagnostics
}

// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
)

// economyCoreAnalysis collects findings without changing the loader's merge order.
type economyCoreAnalysis struct {
	events      map[eventLink]sourceLocation // events tracks the winning definition of each merged reference.
	typeSources map[string][]sourceLocation  // typeSources lists distinct files in order of last inclusion.
	failures    map[includeFailure]struct{}  // failures suppresses repeated reports through shared branches.

	diagnostics []Finding // diagnostics collects findings in traversal order.
}

// includeFailure identifies a failed operation at its diagnostic location.
type includeFailure struct {
	path    string // path identifies the failed target.
	message string // message distinguishes different references in the same file.
}

// ValidateEconomyCore checks includes, overrides and event references.
//
// Strict also checks XML structure once per path and kind.
// Per-file semantic checks are separate.
// A failed merge skips reference checks.
func (m ValidationMode) ValidateEconomyCore(path string) []Finding {
	rootPath := strings.TrimSpace(path)
	if rootPath == "" {
		return nil
	}

	loader := newProjectLoader(context.Background(), MergeOptions{})
	loader.analysis = newCoreAnalysis()
	loader.strict = m&StrictXML != 0

	if err := loader.loadDisk(rootPath); err != nil {
		loader.analysis.recordFailure(sourceLocation{path: rootPath}, rootPath, err)
	}

	return loader.analysis.finish(&loader.project.result)
}

// newCoreAnalysis shares the same include diagnostics across both entry points.
func newCoreAnalysis() *economyCoreAnalysis {
	return &economyCoreAnalysis{
		events:      make(map[eventLink]sourceLocation),
		typeSources: make(map[string][]sourceLocation),
		failures:    make(map[includeFailure]struct{}),
	}
}

// finish evaluates references only after every override has been applied.
func (analysis *economyCoreAnalysis) finish(merged *MergedConfig) []Finding {
	diagnostics := analysis.diagnostics
	for _, name := range analysis.overrideNames() {
		sources := analysis.typeSources[name]
		last := len(sources) - 1
		d := sources[last].diagnostic(
			CodeMergeDuplicateTypeOverride,
			fmt.Sprintf(
				"type %q appears in %d include files and uses override merge semantics",
				name, len(sources),
			),
		)

		for _, source := range sources[:last] {
			d.RelatedLocations = append(d.RelatedLocations, RelatedLocation{
				Pointer: source.pointer,
				Path:    source.path,
				Start:   source.start,
				End:     source.end,
				Message: "Earlier type definition",
			})
		}

		diagnostics = append(diagnostics, d)
	}

	if len(analysis.failures) == 0 {
		diagnostics = append(diagnostics, analysis.analyzeMergedCrossRefs(merged)...)
	}

	return diagnostics
}

// recordFailure points to the declaring reference unless the target itself is invalid.
func (analysis *economyCoreAnalysis) recordFailure(ref sourceLocation, target string, err error) {
	code := CodeMergeLoadFailed
	doc, inDocument := errors.AsType[*economyCoreDocumentError](err)

	switch {
	case errors.Is(err, ErrEconomyCoreCycle):
		code = CodeMergeIncludeCycle

	case errors.Is(err, os.ErrNotExist):
		code = CodeMergeMissingIncludeFile

	case errors.Is(err, ErrEconomyCoreIncludeEscape):
		code = CodeMergeIncludePathEscape

	case errors.Is(err, ErrUnknownFileKind):
		code = CodeMergeUnknownIncludeType

	case inDocument && formats[doc.file.kind].Encoding == "json":
		code = CodeParseInvalidJSON

	case inDocument && formats[doc.file.kind].xml == nil:
		code = CodeParseInvalidContent

	case inDocument && !errors.Is(err, ErrMergeConflict):
		code = CodeParseInvalidXML
	}

	// Shared branches can encounter the same failed target more than once.
	key := includeFailure{path: target, message: err.Error()}
	if code == CodeMergeIncludePathEscape || code == CodeMergeUnknownIncludeType {
		key.path = ref.path
	}

	if _, seen := analysis.failures[key]; seen {
		return
	}

	analysis.failures[key] = struct{}{}

	var d Finding

	if inDocument {
		d = doc.diagnostic(target, code, key.message)
	} else {
		d = ref.diagnostic(code, key.message)
	}

	analysis.diagnostics = append(analysis.diagnostics, d)
}

// recordTypes captures source names before later includes modify the merged document.
func (analysis *economyCoreAnalysis) recordTypes(path string, root xmlRef, file *TypesFile) {
	for i, row := range root.records("type", len(file.Types)) {
		name := lintEntityName(file.Types[i].Name)
		if name == "" {
			continue
		}

		// Re-including a file restores its priority without adding another source.
		sources := analysis.typeSources[name]
		previous := slices.IndexFunc(sources, func(src sourceLocation) bool { return src.path == path })

		if previous >= 0 {
			sources = slices.Delete(sources, previous, previous+1)
		}

		analysis.typeSources[name] = append(sources, row.location(path, "@name"))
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
func (analysis *economyCoreAnalysis) analyzeMergedCrossRefs(merged *MergedConfig) []Finding {
	if merged == nil {
		return nil
	}

	diagnostics := make([]Finding, 0, 16)

	eventsValue, ok := merged.Get(KindEvents)
	if !ok {
		return diagnostics
	}

	eventsFile, ok := castValue[EventsFile](eventsValue)
	if !ok || eventsFile == nil {
		return diagnostics
	}

	// An absent types include provides no baseline for checking event children.
	var typeSet map[string]struct{}

	if typesValue, exists := merged.Get(KindTypes); exists {
		typesFile, valid := castValue[TypesFile](typesValue)
		if valid && typesFile != nil {
			typeSet = make(map[string]struct{}, len(typesFile.Types))
			for index := range typesFile.Types {
				name := lintEntityName(typesFile.Types[index].Name)
				if name != "" {
					typeSet[name] = struct{}{}
				}
			}
		}
	}

	eventSet := make(map[string]struct{}, len(eventsFile.Events))
	for index := range eventsFile.Events {
		nameKey := lintEntityName(eventsFile.Events[index].Name)
		if nameKey == "" {
			continue
		}

		eventSet[nameKey] = struct{}{}
	}

	for eventIndex := range eventsFile.Events {
		event := eventsFile.Events[eventIndex]
		if event.Secondary != nil {
			secondary := lintEntityName(*event.Secondary)
			if secondary != "" {
				if _, ok = eventSet[secondary]; !ok {
					source := analysis.events[eventLink{event: eventIndex, child: -1}]
					diagnostics = append(diagnostics, source.diagnostic(
						CodeCrossRefMissingEvent,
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
			childType := lintEntityName(event.Children.Children[childIndex].Type)
			if childType == "" {
				continue
			}

			if _, ok = typeSet[childType]; ok {
				continue
			}

			source := analysis.events[eventLink{event: eventIndex, child: childIndex}]
			diagnostics = append(diagnostics, source.diagnostic(
				CodeCrossRefMissingType,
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

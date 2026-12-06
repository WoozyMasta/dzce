// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/woozymasta/lintkit/lint"
)

// economyCoreAnalysis collects findings without changing the loader's merge order.
type economyCoreAnalysis struct {
	events      map[eventLink]xmlLocation   // events tracks the winning definition of each merged reference.
	typeSources map[string][]xmlLocation    // typeSources lists distinct files in order of last inclusion.
	failures    map[includeFailure]struct{} // failures suppresses repeated reports through shared branches.
	checked     map[MergeSource]struct{}    // checked tracks XML reports by path and kind, or is nil in default mode.
	diagnostics []lint.Diagnostic           // diagnostics collects findings in traversal order.
}

// includeFailure identifies a failed operation at its diagnostic location.
type includeFailure struct {
	path    string // path identifies the failed target.
	message string // message distinguishes different references in the same file.
}

// AnalyzeLintEconomyCoreTree checks includes and overrides across the entire tree.
// It continues after failed includes and checks cross-references only after a complete merge.
func AnalyzeLintEconomyCoreTree(path string) []lint.Diagnostic {
	return ValidationOptions{}.AnalyzeLintEconomyCoreTree(path)
}

// AnalyzeLintEconomyCoreTree applies [AnalyzeLintEconomyCoreTree] checks.
//
// StrictXML adds structural checks once per XML path and kind,
// including the root and nested cores.
// Per-file semantic checks remain separate.
func (o ValidationOptions) AnalyzeLintEconomyCoreTree(path string) []lint.Diagnostic {
	rootPath := strings.TrimSpace(path)
	if rootPath == "" {
		return nil
	}

	analysis := economyCoreAnalysis{
		events:      make(map[eventLink]xmlLocation),
		typeSources: make(map[string][]xmlLocation),
		failures:    make(map[includeFailure]struct{}),
	}
	if o.StrictXML {
		analysis.checked = make(map[MergeSource]struct{})
	}

	loader := economyCoreLoader{analysis: &analysis}

	merged, err := loader.load(rootPath)
	if err != nil {
		analysis.recordFailure(rootPath, rootPath, xmlRef{}, err)
	}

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
			d.RelatedLocations = append(d.RelatedLocations, lint.RelatedLocation{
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
func (analysis *economyCoreAnalysis) recordFailure(parent, target string, ref xmlRef, err error) {
	code := CodeMergeLoadFailed
	field := "@name"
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
		field = "@type"

	case inDocument && !errors.Is(err, ErrMergeConflict):
		code = CodeParseInvalidXML
	}

	// Shared branches can encounter the same failed target more than once.
	key := includeFailure{path: target, message: err.Error()}
	if code == CodeMergeIncludePathEscape || code == CodeMergeUnknownIncludeType {
		key.path = parent
	}

	if _, seen := analysis.failures[key]; seen {
		return
	}

	analysis.failures[key] = struct{}{}

	var d lint.Diagnostic

	if inDocument {
		d = analysis.documentDiagnostic(doc, target, code, key.message)
	} else {
		d = ref.diagnostic(field, code, parent, key.message)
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
		previous := slices.IndexFunc(sources, func(src xmlLocation) bool { return src.path == path })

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
func (analysis *economyCoreAnalysis) analyzeMergedCrossRefs(merged *MergedConfig) []lint.Diagnostic {
	if merged == nil {
		return nil
	}

	diagnostics := make([]lint.Diagnostic, 0, 16)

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

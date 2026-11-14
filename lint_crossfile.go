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
	typeSources map[string][]string         // typeSources lists distinct files in order of last inclusion.
	failures    map[includeFailure]struct{} // failures suppresses repeated reports through shared branches.
	diagnostics []lint.Diagnostic           // diagnostics contains the first report of each failure.
}

// includeFailure identifies a failed operation at its diagnostic location.
type includeFailure struct {
	path    string // path identifies the file to correct.
	message string // message distinguishes different references in the same file.
}

// AnalyzeLintEconomyCoreTree checks includes and overrides across the entire tree.
// It continues after failed includes and checks cross-references only after a complete merge.
func AnalyzeLintEconomyCoreTree(path string) []lint.Diagnostic {
	rootPath := strings.TrimSpace(path)
	if rootPath == "" {
		return nil
	}

	analysis := economyCoreAnalysis{
		typeSources: make(map[string][]string),
		failures:    make(map[includeFailure]struct{}),
	}
	loader := economyCoreLoader{
		onError: analysis.recordFailure,
		onTypes: analysis.recordTypes,
	}

	merged, err := loader.load(rootPath)
	if err != nil {
		analysis.recordFailure(rootPath, rootPath, err)
	}

	diagnostics := analysis.diagnostics
	for _, name := range analysis.overrideNames() {
		sources := analysis.typeSources[name]
		last := len(sources) - 1
		d := newDiagnostic(
			CodeMergeDuplicateTypeOverride,
			sources[last],
			fmt.Sprintf(
				"type %q appears in %d include files and uses override merge semantics",
				name, len(sources),
			),
		)

		for _, path := range sources[:last] {
			d.RelatedLocations = append(d.RelatedLocations, lint.RelatedLocation{
				Path:    path,
				Message: "Earlier type definition",
			})
		}

		diagnostics = append(diagnostics, d)
	}

	if len(analysis.failures) == 0 {
		diagnostics = append(diagnostics, analyzeMergedCrossRefs(rootPath, merged)...)
	}

	return diagnostics
}

// recordFailure attributes invalid references to the declaring file and content errors to the target.
func (analysis *economyCoreAnalysis) recordFailure(parent, target string, err error) {
	var decodeErr *economyCoreDecodeError

	code := CodeMergeLoadFailed

	switch {
	case errors.Is(err, ErrEconomyCoreCycle):
		code = CodeMergeIncludeCycle

	case errors.Is(err, os.ErrNotExist):
		code = CodeMergeMissingIncludeFile

	case errors.Is(err, ErrEconomyCoreIncludeEscape):
		code = CodeMergeIncludePathEscape
		target = parent

	case errors.Is(err, ErrUnknownFileKind):
		code = CodeMergeUnknownIncludeType
		target = parent

	case errors.As(err, &decodeErr):
		code = CodeParseInvalidXML
	}

	key := includeFailure{path: target, message: err.Error()}
	if _, seen := analysis.failures[key]; seen {
		return
	}

	analysis.failures[key] = struct{}{}
	analysis.diagnostics = append(analysis.diagnostics, newDiagnostic(code, target, key.message))
}

// recordTypes captures source names before later includes modify the merged document.
func (analysis *economyCoreAnalysis) recordTypes(path string, file *TypesFile) {
	for i := range file.Types {
		name := lintEntityName(file.Types[i].Name)
		if name == "" {
			continue
		}

		// Re-including a file restores its priority without adding another source.
		sources := analysis.typeSources[name]
		if previous := slices.Index(sources, path); previous >= 0 {
			sources = slices.Delete(sources, previous, previous+1)
		}

		analysis.typeSources[name] = append(sources, path)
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
func analyzeMergedCrossRefs(path string, merged *MergedConfig) []lint.Diagnostic {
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
					diagnostics = append(diagnostics, newDiagnostic(
						CodeCrossRefMissingEvent,
						path,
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

			diagnostics = append(diagnostics, newDiagnostic(
				CodeCrossRefMissingType,
				path,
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

// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"errors"
	"fmt"

	"github.com/woozymasta/lintkit/lint"
)

// eventLink identifies a reference in the merged slices, including duplicate names.
type eventLink struct {
	event int // event is the merged event index.
	child int // child is the merged child index, or -1 for secondary.
}

// scanXML uses the loader's snapshot and declared kind, even for custom names.
// Repeated includes still need fresh positions for their merge priority.
func (analysis *economyCoreAnalysis) scanXML(path string, kind Kind, raw []byte) (*validationSource, error) {
	format, _ := DefaultRegistry().Get(kind)
	model, ok := format.(xmlModel)

	if !ok {
		return nil, nil
	}

	src := validationSource{data: raw}
	key := MergeSource{Kind: kind, Path: path}

	if analysis.checked != nil {
		_, seen := analysis.checked[key]
		src.strictXML = !seen
	}

	findings, err := src.checkXMLDocument(path, model)
	if src.strictXML {
		analysis.checked[key] = struct{}{}

		sortSourceFindings(findings)

		analysis.diagnostics = append(analysis.diagnostics, findings...)
	}

	return &src, err
}

// documentRoot handles structural errors tolerated by the typed decoder.
// A failed scan leaves only the path available for merge diagnostics.
func (analysis *economyCoreAnalysis) documentRoot(path string, kind Kind, raw []byte) xmlRef {
	src, err := analysis.scanXML(path, kind, raw)
	if src == nil {
		return xmlRef{}
	}

	if err != nil {
		if src.strictXML {
			analysis.diagnostics = append(analysis.diagnostics, newDiagnostic(
				CodeParseInvalidXML, path, fmt.Sprintf("failed to parse XML payload: %v", err),
			))
			src.locate(analysis.diagnostics[len(analysis.diagnostics)-1:], src.token)
		}

		return xmlRef{}
	}

	return src.xmlRoot()
}

// indexIncludes pairs each declaration with its own group and occurrence.
func (analysis *economyCoreAnalysis) indexIncludes(
	path string, raw []byte, core *EconomyCoreFile,
) map[*EconomyCoreCEFile]xmlRef {
	root := analysis.documentRoot(path, KindEconomyCore, raw)
	refs := make(map[*EconomyCoreCEFile]xmlRef)

	for i, group := range root.records("ce", len(core.CE)) {
		files := core.CE[i].Files
		for j, row := range group.records("file", len(files)) {
			refs[&files[j]] = row
		}
	}

	return refs
}

// recordDocument saves only the fields needed after all includes have merged.
func (analysis *economyCoreAnalysis) recordDocument(path string, kind Kind, raw []byte, value, merged any) {
	if kind != KindTypes && kind != KindEvents && analysis.checked == nil {
		return
	}

	root := analysis.documentRoot(path, kind, raw)

	switch file := value.(type) {
	case *TypesFile:
		analysis.recordTypes(path, root, file)

	case *EventsFile:
		if result, ok := merged.(*EventsFile); ok {
			analysis.recordEvents(path, root, file, result)
		}
	}
}

// recordEvents follows the same first-match lookups as mergeEventDef.
// A patch supplying only children leaves the previous secondary source intact.
func (analysis *economyCoreAnalysis) recordEvents(path string, root xmlRef, file, merged *EventsFile) {
	for i, row := range root.records("event", len(file.Events)) {
		event := &file.Events[i]
		index := i

		if file != merged {
			index = findEventDefByName(merged.Events, event.Name)
		}

		if event.Secondary != nil {
			analysis.events[eventLink{event: index, child: -1}] = row.location(path, "secondary")
		}

		if event.Children == nil {
			continue
		}

		// Appended events retain their original slice, including any duplicates.
		children := merged.Events[index].Children
		items := event.Children.Children

		for j, child := range row.records("children/child", len(items)) {
			slot := j
			if children != event.Children {
				slot = findEventChildByType(children.Children, items[j].Type)
			}

			analysis.events[eventLink{event: index, child: slot}] = child.location(path, "@type")
		}
	}
}

// documentDiagnostic locates a loader failure without reporting the same parse error twice.
func (analysis *economyCoreAnalysis) documentDiagnostic(
	e *economyCoreDocumentError, path string, code lint.Code, message string,
) lint.Diagnostic {
	d := []lint.Diagnostic{newDiagnostic(code, path, message)}
	src, err := analysis.scanXML(path, e.kind, e.data)

	if src == nil {
		return d[0]
	}

	if err != nil {
		src.locate(d, src.token)
	} else if conflict, ok := errors.AsType[*globalTypeConflictError](e); ok {
		for i, row := range src.xmlRoot().records("var", conflict.index+1) {
			if i == conflict.index {
				return row.diagnostic("@type", code, path, message)
			}
		}
	} else {
		src.locateXMLError(d, e)
	}

	return d[0]
}

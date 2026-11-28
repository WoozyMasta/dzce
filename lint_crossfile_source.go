// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"errors"

	"github.com/woozymasta/lintkit/lint"
)

// eventLink identifies a reference in the merged slices, including duplicate names.
type eventLink struct {
	event int // event is the merged event index.
	child int // child is the merged child index, or -1 for secondary.
}

// documentRoot indexes only documents used by tree rules.
// A permissive typed decode can succeed on structurally invalid input.
// Keep the path in that case.
func documentRoot(path string, raw []byte, model xmlModel) xmlRef {
	src := validationSource{data: raw}
	if _, err := src.checkXMLDocument(path, model); err != nil {
		return xmlRef{}
	}

	return src.xmlRoot()
}

// indexIncludes pairs each declaration with its own group and occurrence.
func indexIncludes(path string, raw []byte, core *EconomyCoreFile) map[*EconomyCoreCEFile]xmlRef {
	root := documentRoot(path, raw, xmlFormat[EconomyCoreFile]{})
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
func (analysis *economyCoreAnalysis) recordDocument(path string, raw []byte, value, merged any) {
	switch file := value.(type) {
	case *TypesFile:
		analysis.recordTypes(path, documentRoot(path, raw, xmlFormat[TypesFile]{}), file)

	case *EventsFile:
		if result, ok := merged.(*EventsFile); ok {
			analysis.recordEvents(path, documentRoot(path, raw, xmlFormat[EventsFile]{}), file, result)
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

// diagnostic locates target errors using the exact bytes that failed to load.
func (e *economyCoreDocumentError) diagnostic(path string, code lint.Code, message string) lint.Diagnostic {
	d := []lint.Diagnostic{newDiagnostic(code, path, message)}
	format, _ := DefaultRegistry().Get(e.kind)
	model, ok := format.(xmlModel)

	if !ok {
		return d[0]
	}

	src := validationSource{data: e.data}
	if _, err := src.checkXMLDocument(path, model); err != nil {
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

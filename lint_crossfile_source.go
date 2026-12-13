// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"errors"
	"strconv"

	"github.com/woozymasta/lintkit/lint"
)

// eventLink identifies a reference in the merged slices, including duplicate names.
type eventLink struct {
	event int // event is the merged event index.
	child int // child is the merged child index, or -1 for secondary.
}

// recordEvents follows the same first-match lookups as mergeEventDef.
// A patch supplying only children leaves the previous secondary source intact.
func (analysis *economyCoreAnalysis) recordEvents(doc *Document, file, merged *EventsFile, origins originIndex) {
	path, root := doc.path, doc.source.xmlRoot()
	for i, row := range root.records("event", len(file.Events)) {
		event := &file.Events[i]
		index := i

		if file != merged {
			index = findEventDefByName(merged.Events, event.Name)
		}

		var key string

		if origins != nil {
			key = "/event/" + strconv.Itoa(index)
			origins.add(doc, key, row)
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

			if origins != nil {
				origins.add(doc, key+"/children/child/"+strconv.Itoa(slot), child)
			}

			analysis.events[eventLink{event: index, child: slot}] = child.location(path, "@type")
		}
	}
}

// diagnostic locates a loader failure in the already indexed revision.
func (e *economyCoreDocumentError) diagnostic(path string, code lint.Code, message string) Finding {
	d := []Finding{newDiagnostic(code, path, message)}

	if e.file.partial != nil {
		src := &e.file.partial.source
		if e.file.partial.format.xml != nil {
			src.locate(d, src.token)
		} else {
			src.locateJSONError(path, d, e, nil)
		}

		return d[0]
	}

	if e.file.doc == nil {
		return d[0]
	}

	src := &e.file.doc.source
	if src.json != nil {
		src.locateJSONError(path, d, e, nil)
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

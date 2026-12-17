// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package project

import (
	"errors"
	"strconv"

	"github.com/woozymasta/dzce/diagnostic"
	"github.com/woozymasta/dzce/editor"
	"github.com/woozymasta/dzce/internal/revision"
	"github.com/woozymasta/dzce/model"
)

// eventLink identifies a reference in the merged slices, including duplicate names.
type eventLink struct {
	event int // event is the merged event index.
	child int // child is the merged child index, or -1 for secondary.
}

// recordEvents follows the same first-match lookups as mergeEventDef.
// A patch supplying only children leaves the previous secondary source intact.
func (analysis *economyCoreAnalysis) recordEvents(
	doc *editor.Document,
	file, merged *model.EventsFile,
	origins originIndex,
) {
	path, root := doc.Path(), (*revision.Snapshot)(doc).Root()
	for i, row := range root.Records("event", len(file.Events)) {
		event := &file.Events[i]
		index := i

		if file != merged {
			index = findEventDefByName(merged.Events, event.Name)
		}

		key := "/event/" + strconv.Itoa(index)
		origins.add(doc, key, row)

		if event.Secondary != nil {
			analysis.events[eventLink{event: index, child: -1}] = row.Location(path, "secondary")
		}

		if event.Children == nil {
			continue
		}

		// Appended events retain their original slice, including any duplicates.
		children := merged.Events[index].Children
		items := event.Children.Children

		for j, child := range row.Records("children/child", len(items)) {
			slot := j
			if children != event.Children {
				slot = findEventChildByType(children.Children, items[j].Type)
			}

			origins.add(doc, key+"/children/child/"+strconv.Itoa(slot), child)

			analysis.events[eventLink{event: index, child: slot}] = child.Location(path, "@type")
		}
	}
}

// diagnostic locates a loader failure in the already indexed revision.
func (e *economyCoreDocumentError) diagnostic(
	path string,
	code diagnostic.Code,
	message string,
) diagnostic.Finding {
	if e.file.partial != nil {
		return e.file.partial.Diagnostic(code, message)
	}

	if e.file.doc == nil {
		return diagnostic.New(code, path, message)
	}

	if conflict, ok := errors.AsType[*globalTypeConflictError](e); ok {
		for i, row := range (*revision.Snapshot)(e.file.doc).
			Root().
			Records("var", conflict.index+1) {
			if i == conflict.index {
				return row.Diagnostic("@type", code, path, message)
			}
		}
	}

	return (*revision.Snapshot)(e.file.doc).Failure(e, false).Diagnostic(code, message)
}

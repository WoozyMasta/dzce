// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package project

import (
	"slices"
	"strconv"
	"strings"

	"github.com/woozymasta/dzce"
	"github.com/woozymasta/dzce/editor"
	"github.com/woozymasta/dzce/internal/revision"
	"github.com/woozymasta/dzce/internal/xmlindex"
	"github.com/woozymasta/dzce/model"
)

// originIndex keeps record contributions instead of an entry per scalar.
type originIndex map[dzce.Kind]map[string][]sourceRow

// sourceRow pairs an authored record with its immutable document.
type sourceRow struct {
	doc *editor.Document // doc owns the source path and index.
	row xmlindex.Element // row identifies the original record.
}

// Origin locates a merged field in its authored document.
//
// The returned pointer can differ from the merged pointer after keyed overlays or appends.
// Standard economy includes support field origins.
// For other formats only unambiguous single-source documents are resolved.
func (p *Project) Origin(kind dzce.Kind, pointer string) (Location, bool) {
	if p.incomplete[kind] != nil || pointer != "" && pointer[0] != '/' {
		return Location{}, false
	}

	records := p.origins[kind]
	if records == nil {
		var doc *editor.Document

		for _, src := range p.result.Sources {
			if src.Kind != kind {
				continue
			}

			if doc != nil {
				return Location{}, false
			}

			doc = p.files[src.Path].doc
		}

		if doc == nil {
			return Location{}, false
		}

		span, ok := doc.Span(pointer)
		if !ok {
			return Location{}, false
		}

		return Location{Path: doc.Path(), Pointer: pointer, Span: span}, true
	}

	// Children of an event merge independently of their containing record.
	key := pointer
	for {
		if rows := records[key]; len(rows) > 0 {
			return resolveOrigin(rows, pointer[len(key):])
		}

		split := strings.LastIndexByte(key, '/')
		if split < 0 {
			return Location{}, false
		}

		key = key[:split]
	}
}

// resolveOrigin stops at the last record replacing the requested branch.
// A shorter list must not expose entries left behind in an older source.
func resolveOrigin(rows []sourceRow, tail string) (Location, bool) {
	for _, src := range slices.Backward(rows) {
		spans := src.row.Spans(tail)
		if len(spans) == 1 {
			return Location{
				Path:    src.doc.Path(),
				Pointer: src.row.Pointer("") + tail,
				Span:    editor.Span(spans[0]),
			}, true
		}

		if len(spans) > 1 || tail == "" || src.doc.Kind() == dzce.KindGlobals {
			return Location{}, false
		}

		token, _, _ := strings.Cut(strings.TrimPrefix(tail, "/"), "/")
		ok, present := src.row.ChildField(token)

		if !ok {
			return Location{}, false
		}

		if src.doc.Kind() == dzce.KindSpawnableTypes &&
			(token == "hoarder" || token == "unique") {
			if len(src.row.Spans("/hoarder"))+
				len(src.row.Spans("/unique")) > 0 {
				return Location{}, false
			}
		}

		if present {
			return Location{}, false
		}
	}

	return Location{}, false
}

// record translates authored ordinals to merged record positions.
func (index originIndex) record(doc *editor.Document, value, merged any) {
	root := (*revision.Snapshot)(doc).Root()
	add := func(key string, row xmlindex.Element) { index.add(doc, key, row) }

	switch file := value.(type) {
	case *model.EconomyFile:
		add("", root)

	case *model.TypesFile:
		var indices map[string]int

		if value != merged {
			items := merged.(*model.TypesFile).Types
			indices = make(map[string]int, len(items))

			for i := range slices.Backward(items) {
				indices[items[i].Name] = i
			}
		}

		for i, row := range root.Records("type", len(file.Types)) {
			slot := i
			if value != merged {
				slot = indices[file.Types[i].Name]
			}

			add("/type/"+strconv.Itoa(slot), row)
		}

	case *model.GlobalsFile:
		for i, row := range root.Records("var", len(file.Vars)) {
			slot := i
			if value != merged {
				slot = findGlobalVarByName(merged.(*model.GlobalsFile).Vars, file.Vars[i].Name)
			}

			add("/var/"+strconv.Itoa(slot), row)
		}

	case *model.SpawnableTypesFile:
		for i, row := range root.Records("type", len(file.Types)) {
			slot := i
			if value != merged {
				slot = findSpawnableTypeDefByName(merged.(*model.SpawnableTypesFile).Types, file.Types[i].Name)
			}

			add("/type/"+strconv.Itoa(slot), row)
		}

	case *model.MessagesFile:
		offset := len(merged.(*model.MessagesFile).Messages) - len(file.Messages)
		for i, row := range root.Records("message", len(file.Messages)) {
			add("/message/"+strconv.Itoa(offset+i), row)
		}
	}
}

// add retains repeated contributions in their actual merge order.
func (index originIndex) add(doc *editor.Document, key string, row xmlindex.Element) {
	kind := doc.Kind()
	if index[kind] == nil {
		index[kind] = make(map[string][]sourceRow)
	}

	index[kind][key] = append(index[kind][key], sourceRow{doc: doc, row: row})
}

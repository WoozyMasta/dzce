// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package project

import (
	"slices"
	"strconv"

	"github.com/woozymasta/dzce"
	"github.com/woozymasta/dzce/diagnostic"
	"github.com/woozymasta/dzce/internal/limits"
	"github.com/woozymasta/dzce/model"
)

// mergedLimits checks the final values once, after all overlays have been applied.
func (p *Project) mergedLimits() []diagnostic.Finding {
	var out []diagnostic.Finding

	if types, _ := p.result.Values[dzce.KindTypes].(*model.TypesFile); types != nil &&
		p.incomplete[dzce.KindTypes] == nil {
		for i := range types.Types {
			for _, conflict := range limits.Type(&types.Types[i]) {
				rows := p.origins[dzce.KindTypes]["/type/"+strconv.Itoa(i)]
				out = appendMerged(conflict, out, rows)
			}
		}
	}

	if events, _ := p.result.Values[dzce.KindEvents].(*model.EventsFile); events != nil &&
		p.incomplete[dzce.KindEvents] == nil {
		for i := range events.Events {
			for _, conflict := range limits.Event(&events.Events[i]) {
				rows := p.origins[dzce.KindEvents]["/event/"+strconv.Itoa(i)]
				out = appendMerged(conflict, out, rows)
			}
		}
	}

	return out
}

// appendMerged leaves conflicts within one authored record to per-file validation.
func appendMerged(c limits.Conflict, out []diagnostic.Finding, rows []sourceRow) []diagnostic.Finding {
	if len(rows) < 2 {
		return out
	}

	field := scalarSource(rows, c.Field)
	other := scalarSource(rows, c.Other)

	if field.doc == nil || other.doc == nil || field == other {
		return out
	}

	d := field.row.Diagnostic(c.Field, c.Code, field.doc.Path(), c.Message)
	ref := other.row.Location(other.doc.Path(), c.Other)
	d.RelatedLocations = []diagnostic.RelatedLocation{{
		Path:    ref.Path,
		Pointer: ref.Pointer,
		Start:   ref.Start,
		End:     ref.End,
		Message: "Effective " + c.Other,
	}}

	return append(out, d)
}

// scalarSource finds the last contribution that supplied a direct scalar child.
func scalarSource(rows []sourceRow, name string) sourceRow {
	for _, src := range slices.Backward(rows) {
		for range src.row.Children(name) {
			return src
		}
	}

	return sourceRow{}
}

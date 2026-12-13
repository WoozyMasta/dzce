// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/woozymasta/lintkit/lint"
)

// limitConflict identifies both scalar fields so an overlay can point to each source.
type limitConflict struct {
	field   string    // field receives the same diagnostic as in a standalone file.
	other   string    // other supplies the comparison value.
	message string    // message describes the effective values.
	code    lint.Code // code identifies the CE rule.
}

// typeLimits checks relationships that can change when a type inherits one field.
func typeLimits(item *TypeDef) []limitConflict {
	var out []limitConflict

	low, nominal := item.Min, item.Nominal
	if low != nil && nominal != nil && *nominal > 0 && *low > *nominal {
		out = append(out, limitConflict{
			field: "min", other: "nominal", code: CodeTypesMinGreaterThanNominal,
			message: fmt.Sprintf("type %q has min=%d greater than nominal=%d", item.Name, *low, *nominal),
		})
	}

	low, high := item.QuantityMin, item.QuantityMax
	if low != nil && high != nil && *high >= 0 && *low > *high {
		out = append(out, limitConflict{
			field: "quantmin", other: "quantmax", code: CodeTypesQuantityRange,
			message: fmt.Sprintf("type %q has quantmin=%d greater than quantmax=%d", item.Name, *low, *high),
		})
	}

	return out
}

// eventLimits checks the two independent upper bounds on an event minimum.
func eventLimits(item *EventDef) []limitConflict {
	if item.Min == nil {
		return nil
	}

	var out []limitConflict

	if n := item.Nominal; n != nil && *n > 0 && *item.Min > *n {
		out = append(out, limitConflict{
			field: "min", other: "nominal", code: CodeEventsInvalidLimitWindow,
			message: fmt.Sprintf("event %q has min=%d greater than nominal=%d", item.Name, *item.Min, *n),
		})
	}

	if high := item.Max; high != nil && *high > 0 && *high < *item.Min {
		out = append(out, limitConflict{
			field: "max", other: "min", code: CodeEventsInvalidLimitWindow,
			message: fmt.Sprintf("event %q has max=%d less than min=%d", item.Name, *high, *item.Min),
		})
	}

	return out
}

// mergedLimits checks the final values once, after all overlays have been applied.
func (p *Project) mergedLimits() []Finding {
	var out []Finding

	if types, _ := p.result.Values[KindTypes].(*TypesFile); types != nil && p.incomplete[KindTypes] == nil {
		for i := range types.Types {
			for _, conflict := range typeLimits(&types.Types[i]) {
				rows := p.origins[KindTypes]["/type/"+strconv.Itoa(i)]
				out = conflict.appendMerged(out, rows)
			}
		}
	}

	if events, _ := p.result.Values[KindEvents].(*EventsFile); events != nil && p.incomplete[KindEvents] == nil {
		for i := range events.Events {
			for _, conflict := range eventLimits(&events.Events[i]) {
				rows := p.origins[KindEvents]["/event/"+strconv.Itoa(i)]
				out = conflict.appendMerged(out, rows)
			}
		}
	}

	return out
}

// appendMerged leaves conflicts within one authored record to per-file validation.
func (c limitConflict) appendMerged(out []Finding, rows []sourceRow) []Finding {
	if len(rows) < 2 {
		return out
	}

	field := scalarSource(rows, c.field)
	other := scalarSource(rows, c.other)

	if field.doc == nil || other.doc == nil || field == other {
		return out
	}

	d := field.row.diagnostic(c.field, c.code, field.doc.path, c.message)
	ref := other.row.location(other.doc.path, c.other)
	d.RelatedLocations = []RelatedLocation{{
		Path: ref.path, Pointer: ref.pointer, Start: ref.start, End: ref.end,
		Message: "Effective " + c.other,
	}}

	return append(out, d)
}

// scalarSource finds the last contribution that supplied a direct scalar child.
func scalarSource(rows []sourceRow, name string) sourceRow {
	for _, src := range slices.Backward(rows) {
		for range src.row.children(name) {
			return src
		}
	}

	return sourceRow{}
}

// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

// Package limits checks CE entity names and related numeric bounds.
package limits

import (
	"fmt"
	"strings"

	"github.com/woozymasta/dzce/diagnostic"
	"github.com/woozymasta/dzce/model"
)

// Conflict identifies both scalar fields so an overlay can point to each source.
type Conflict struct {
	Field   string          // field receives the same diagnostic as in a standalone file.
	Other   string          // other supplies the comparison value.
	Message string          // message describes the effective values.
	Code    diagnostic.Code // code identifies the CE rule.
}

// Type checks relationships that can change when a type inherits one field.
func Type(item *model.TypeDef) []Conflict {
	var out []Conflict

	low, nominal := item.Min, item.Nominal
	if low != nil && nominal != nil && *nominal > 0 && *low > *nominal {
		out = append(out, Conflict{
			Field: "min",
			Other: "nominal",
			Code:  diagnostic.TypesMinGreaterThanNominal,
			Message: fmt.Sprintf(
				"type %q has min=%d greater than nominal=%d",
				item.Name, *low, *nominal,
			),
		})
	}

	low, high := item.QuantityMin, item.QuantityMax
	if low != nil && high != nil && *high >= 0 && *low > *high {
		out = append(out, Conflict{
			Field: "quantmin",
			Other: "quantmax",
			Code:  diagnostic.TypesQuantityRange,
			Message: fmt.Sprintf(
				"type %q has quantmin=%d greater than quantmax=%d",
				item.Name, *low, *high,
			),
		})
	}

	return out
}

// Event checks the two independent upper bounds on an event minimum.
func Event(item *model.EventDef) []Conflict {
	if item.Min == nil {
		return nil
	}

	var out []Conflict

	if n := item.Nominal; n != nil && *n > 0 && *item.Min > *n {
		out = append(out, Conflict{
			Field: "min",
			Other: "nominal",
			Code:  diagnostic.EventsInvalidLimitWindow,
			Message: fmt.Sprintf(
				"event %q has min=%d greater than nominal=%d",
				item.Name, *item.Min, *n,
			),
		})
	}

	if high := item.Max; high != nil && *high > 0 && *high < *item.Min {
		out = append(out, Conflict{
			Field: "max",
			Other: "min",
			Code:  diagnostic.EventsInvalidLimitWindow,
			Message: fmt.Sprintf(
				"event %q has max=%d less than min=%d",
				item.Name, *high, *item.Min,
			),
		})
	}

	return out
}

// EntityName preserves the exact merge key for classes and events.
// Ignore blank names here so required-attribute checks can report them separately.
func EntityName(name string) string {
	if strings.TrimSpace(name) == "" {
		return ""
	}

	return name
}

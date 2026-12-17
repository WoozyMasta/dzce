// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package validate

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/woozymasta/dzce"
	"github.com/woozymasta/dzce/diagnostic"
	"github.com/woozymasta/dzce/internal/jsonindex"
	"github.com/woozymasta/dzce/internal/source"
	"github.com/woozymasta/dzce/model"
	"github.com/woozymasta/dzce/schemas"
	"github.com/woozymasta/schemadoc/constraints"
)

// structuralKeywords excludes type errors handled by the decoder and strict object policies.
var structuralKeywords = constraints.Only(
	constraints.Minimum, constraints.Maximum,
	constraints.Enum,
	constraints.MinLength, constraints.MaxLength,
	constraints.MinItems, constraints.MaxItems,
)

// schemasByKind compiles each embedded schema on demand, including under concurrent first use.
var schemasByKind sync.Map

// jsonCheck holds the compiled rules and the model projection used for checks.
type jsonCheck struct {
	validator  *constraints.Validator       // validator checks model data before generation.
	fields     map[string]constraints.Field // fields supplies rule details for native diagnostics.
	projection *jsonindex.Shape             // projection selects only constrained fields.
	strict     *jsonindex.Shape             // strict includes all typed JSON keys.
}

// schemaFor caches by canonical kind. Formats come from the immutable catalog.
func schemaFor(f dzce.Format) *jsonCheck {
	load, ok := schemasByKind.Load(f.Kind)
	if !ok {
		load, _ = schemasByKind.LoadOrStore(f.Kind, sync.OnceValue(func() *jsonCheck {
			raw, err := schemas.Read(f.Schema)
			if err != nil {
				panic(err)
			}

			v, err := constraints.Compile(raw)
			if err != nil {
				panic(fmt.Errorf("compile embedded schema %s: %w", f.Schema, err))
			}

			check := &jsonCheck{validator: v}
			if f.Encoding == "json" {
				check.fields = v.Index(structuralKeywords)
				check.projection = jsonindex.Bind(
					f.Model,
					"$",
					func(path string) bool { _, ok := check.fields[path]; return ok },
				)
				check.strict = jsonindex.Describe(f.Model)
			}

			return check
		}))
	}

	return load.(func() *jsonCheck)()
}

// analyzeJSON keeps decoding, CE exceptions and source locations independent of schema validation.
func analyzeJSON(s *jsonindex.Index, path string, value any, check *jsonCheck) []diagnostic.Finding {
	if len(check.fields) == 0 {
		return nil
	}

	var empty map[string]bool

	if file, ok := value.(*model.BunkerBroadcastFile); ok && file.SchedulerSettings != nil {
		// Duplicate schedules are normalized only in this validation call.
		local, settings := *file, *file.SchedulerSettings
		local.SchedulerSettings = &settings
		value = &local
		empty = broadcastPeriods(s, &settings)
	}

	instance := check.projection.Project(reflect.ValueOf(value), "$", empty)

	violations, err := check.validator.Validate(instance, structuralKeywords)
	if err != nil {
		return []diagnostic.Finding{diagnostic.New(diagnostic.ParseInvalidContent, path, err.Error())}
	}

	var findings []diagnostic.Finding

	for i := range violations {
		f := &violations[i]
		pattern := f.InstancePath.Pattern()

		if pattern == "$.Objects[].ypr" && f.Size == 0 {
			continue
		}

		findings = append(findings, structuralFinding(path, f, check.fields[pattern]))
	}

	switch file := value.(type) {
	case *model.PlayerRestrictedAreaFile:
		for i, polygon := range file.PRAPolygons {
			if len(polygon) < 3 {
				d := diagnostic.New(
					diagnostic.ValidateInvalidLength,
					path,
					fmt.Sprintf("$.PRAPolygons[%d]: requires at least three points", i),
				)
				d.Pointer = fmt.Sprintf("/PRAPolygons/%d", i)
				findings = append(findings, d)
			}
		}

	case *model.BunkerBroadcastFile:
		if settings := file.SchedulerSettings; settings != nil {
			for i, period := range settings.Periods {
				findings = append(findings, checkBroadcastTime(path, i, "startTime", period.StartTime)...)
				findings = append(findings, checkBroadcastTime(path, i, "endTime", period.EndTime)...)
			}
		}
	}

	return findings
}

// structuralFinding maps a schema failure to the established CE message and code.
func structuralFinding(path string, f *constraints.Violation, rules constraints.Field) diagnostic.Finding {
	field := f.InstancePath.String()
	code := diagnostic.ValidateInvalidLength

	var detail string

	switch f.Keyword {
	case constraints.Minimum, constraints.Maximum:
		code = diagnostic.ValidateNumericRange
		actual := string(f.Actual)

		if rules.Literal(constraints.Type) == `"integer"` {
			code = diagnostic.ValidateInvalidIntRange
		} else if number, err := strconv.ParseFloat(actual, 64); err == nil {
			// Match the original %v formatting, including exponent notation.
			actual = strconv.FormatFloat(number, 'g', -1, 64)
		}

		low, high := rules.Literal(constraints.Minimum), rules.Literal(constraints.Maximum)
		// If allOf repeats a bound, report the specific failed assertion.
		if f.Keyword == constraints.Minimum {
			low = string(f.Expected)
		} else {
			high = string(f.Expected)
		}

		bounds := low + ".." + high

		if high == "" {
			bounds = "at least " + low
		} else if low == "" {
			bounds = "at most " + high
		}

		detail = fmt.Sprintf("%s is outside allowed range %s", actual, bounds)

	case constraints.Enum:
		code = diagnostic.ValidateUnknownEnum
		detail = fmt.Sprintf(
			"%s is not one of %s",
			f.Actual, strings.ReplaceAll(string(f.Expected), ",", " "),
		)

	case constraints.MinLength, constraints.MaxLength:
		detail = fmt.Sprintf("has %d characters, want %s", f.Size, f.Expected)

	case constraints.MinItems, constraints.MaxItems:
		pattern := f.InstancePath.Pattern()
		switch {
		case pattern == "$.PRABoxes[]":
			detail = "requires size, rotation and position"

		case pattern == "$.Objects[].ypr":
			detail = fmt.Sprintf("has %d values, want 0 or exactly %s", f.Size, f.Expected)

		case strings.HasSuffix(pattern, "[]"):
			detail = fmt.Sprintf("has %d coordinates, want %s", f.Size, f.Expected)

		default:
			detail = fmt.Sprintf("has %d values, want exactly %s", f.Size, f.Expected)
		}
	}

	d := diagnostic.New(code, path, field+": "+detail)
	d.Pointer = f.InstancePath.Pointer()

	return d
}

// checkBroadcastTime leaves length failures to the schema. Periods may cross midnight.
func checkBroadcastTime(path string, index int, field, value string) []diagnostic.Finding {
	const layout = "1504"

	if utf8.RuneCountInString(value) != len(layout) {
		return nil
	}

	if _, err := time.Parse(layout, value); err == nil {
		return nil
	}

	d := diagnostic.New(diagnostic.ValidateBroadcastTime, path, fmt.Sprintf(
		"$.schedulerSettings.periods[%d].%s: %q is not a valid HHMM time",
		index, field, value,
	))
	d.Pointer = fmt.Sprintf("/schedulerSettings/periods/%d/%s", index, field)

	return []diagnostic.Finding{d}
}

// broadcastPeriods distinguishes explicit empty times from omitted fields.
//
// A repeated array replaces its predecessor, even if encoding/json reused
// the previous slice entries for missing fields in the new records.
func broadcastPeriods(s *jsonindex.Index, settings *model.BunkerBroadcastSchedulerSettings) map[string]bool {
	if settings == nil || len(settings.Periods) == 0 {
		return nil
	}

	var (
		last           source.Span
		repeated       bool
		empty, pending map[string]bool
	)

	// Walk visits each array after its children.
	s.Walk("", nil, func(path, _ []byte, span source.Span) {
		const periods = "$.schedulersettings.periods"

		key := strings.ToLower(string(path))
		if key == periods {
			repeated = last.End != 0
			last = span
			empty, pending = pending, nil
		} else if strings.HasPrefix(key, periods+"[") && string(s.Data[span.Start:span.End]) == `""` {
			if pending == nil {
				pending = make(map[string]bool)
			}

			pending[key] = true
		}
	})

	if repeated {
		var fresh []model.BunkerBroadcastPeriod

		if err := json.Unmarshal(s.Data[last.Start:last.End], &fresh); err == nil {
			settings.Periods = fresh
		}
	}

	return empty
}

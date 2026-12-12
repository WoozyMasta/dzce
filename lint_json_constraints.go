// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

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

// jsonCheck shares immutable validation and message metadata across files.
type jsonCheck struct {
	validator  *constraints.Validator       // validator checks the decoded CE representation.
	fields     map[string]constraints.Field // fields retain structural rules and their ancestors.
	projection *jsonProjection              // projection binds the schema to this kind's Go model.
	strict     func() *jsonProjection       // strict lazily binds every field, including unconstrained properties.
}

// jsonSchema treats an invalid embedded schema as a build defect.
func jsonSchema[T any](name string) func() *jsonCheck {
	return sync.OnceValue(func() *jsonCheck {
		raw, err := schemas.Read(name)
		if err != nil {
			panic(err)
		}

		v, err := constraints.Compile(raw)
		if err != nil {
			panic(fmt.Errorf("compile embedded schema %s: %w", name, err))
		}

		fields := v.Index(structuralKeywords)

		return &jsonCheck{
			validator:  v,
			fields:     fields,
			projection: bindJSON(reflect.TypeFor[T](), "$", fields),
			strict: sync.OnceValue(func() *jsonProjection {
				return bindJSON(reflect.TypeFor[T](), "$", v.Index(nil))
			}),
		}
	})
}

// analyzeJSON keeps decoding, CE exceptions and source locations independent of schema validation.
func (s *validationSource) analyzeJSON(path string, value any, check *jsonCheck) []Finding {
	if len(check.fields) == 0 {
		return nil
	}

	var empty map[string]bool

	if file, ok := value.(*BunkerBroadcastFile); ok && file.SchedulerSettings != nil {
		// Duplicate schedules are normalized only in this validation call.
		local, settings := *file, *file.SchedulerSettings
		local.SchedulerSettings = &settings
		value = &local
		empty = s.broadcastPeriods(&settings)
	}

	instance := check.projection.project(reflect.ValueOf(value), "$", empty)

	violations, err := check.validator.Validate(instance, structuralKeywords)
	if err != nil {
		return []Finding{newDiagnostic(CodeParseInvalidContent, path, err.Error())}
	}

	var findings []Finding

	for i := range violations {
		f := &violations[i]
		pattern := f.InstancePath.Pattern()

		if pattern == "$.Objects[].ypr" && f.Size == 0 {
			continue
		}

		findings = append(findings, structuralFinding(path, f, check.fields[pattern]))
	}

	switch file := value.(type) {
	case *PlayerRestrictedAreaFile:
		for i, polygon := range file.PRAPolygons {
			if len(polygon) < 3 {
				d := newDiagnostic(
					CodeValidateInvalidLength,
					path,
					fmt.Sprintf("$.PRAPolygons[%d]: requires at least three points", i),
				)
				d.Pointer = fmt.Sprintf("/PRAPolygons/%d", i)
				findings = append(findings, d)
			}
		}

	case *BunkerBroadcastFile:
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
func structuralFinding(path string, f *constraints.Violation, rules constraints.Field) Finding {
	field := f.InstancePath.String()
	code := CodeValidateInvalidLength

	var detail string

	switch f.Keyword {
	case constraints.Minimum, constraints.Maximum:
		code = CodeValidateNumericRange
		actual := string(f.Actual)

		if rules.Literal(constraints.Type) == `"integer"` {
			code = CodeValidateInvalidIntRange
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
		code = CodeValidateUnknownEnum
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

	d := newDiagnostic(code, path, field+": "+detail)
	d.Pointer = f.InstancePath.Pointer()

	return d
}

// checkBroadcastTime leaves length failures to the schema. Periods may cross midnight.
func checkBroadcastTime(path string, index int, field, value string) []Finding {
	const layout = "1504"

	if utf8.RuneCountInString(value) != len(layout) {
		return nil
	}

	if _, err := time.Parse(layout, value); err == nil {
		return nil
	}

	d := newDiagnostic(CodeValidateBroadcastTime, path, fmt.Sprintf(
		"$.schedulerSettings.periods[%d].%s: %q is not a valid HHMM time",
		index, field, value,
	))
	d.Pointer = fmt.Sprintf("/schedulerSettings/periods/%d/%s", index, field)

	return []Finding{d}
}

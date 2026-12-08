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
	"github.com/woozymasta/lintkit/lint"
	"github.com/woozymasta/schemadoc/constraints"
)

// structuralKeywords excludes type errors handled by the decoder and strict object policies.
var structuralKeywords = constraints.Only(
	constraints.Minimum, constraints.Maximum,
	constraints.Enum,
	constraints.MinLength, constraints.MaxLength,
	constraints.MinItems, constraints.MaxItems,
)

// jsonModel supplies validation metadata for the registered decoder type.
type jsonModel interface {
	jsonConstraints() *jsonCheck
}

// jsonCheck shares immutable validation and message metadata across files.
type jsonCheck struct {
	validator  *constraints.Validator       // validator checks the decoded CE representation.
	fields     map[string]constraints.Field // fields retain structural rules and their ancestors.
	projection *jsonProjection              // projection binds the schema to this kind's Go model.
	strict     func() *jsonProjection       // strict lazily binds every field, including unconstrained properties.
}

// jsonConstraints shares the lazy schema binding across calls to the same codec.
func (f *jsonFormat[T]) jsonConstraints() *jsonCheck { return f.load() }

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
func (s *validationSource) analyzeJSON(path string, value any, check *jsonCheck) []lint.Diagnostic {
	if len(check.fields) == 0 {
		return nil
	}

	var empty map[string]bool

	if file, ok := value.(*BunkerBroadcastFile); ok {
		empty = s.broadcastPeriods(file.SchedulerSettings)
	}

	instance := check.projection.project(reflect.ValueOf(value), "$", empty)

	violations, err := check.validator.Validate(instance, structuralKeywords)
	if err != nil {
		return []lint.Diagnostic{newDiagnostic(CodeParseInvalidContent, path, err.Error())}
	}

	var findings []lint.Diagnostic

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
				findings = append(findings, newDiagnostic(CodeValidateInvalidLength, path,
					fmt.Sprintf("$.PRAPolygons[%d]: requires at least three points", i)))
			}
		}

	case *BunkerBroadcastFile:
		if settings := file.SchedulerSettings; settings != nil {
			for i, period := range settings.Periods {
				prefix := fmt.Sprintf("$.schedulerSettings.periods[%d].", i)
				findings = append(findings, checkBroadcastTime(path, prefix+"startTime", period.StartTime)...)
				findings = append(findings, checkBroadcastTime(path, prefix+"endTime", period.EndTime)...)
			}
		}
	}

	return findings
}

// structuralFinding maps a schema failure to the established CE message and code.
func structuralFinding(path string, f *constraints.Violation, rules constraints.Field) lint.Diagnostic {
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

	return newDiagnostic(code, path, field+": "+detail)
}

// checkBroadcastTime leaves length failures to the schema. Periods may cross midnight.
func checkBroadcastTime(path, field, value string) []lint.Diagnostic {
	const layout = "1504"

	if utf8.RuneCountInString(value) != len(layout) {
		return nil
	}

	if _, err := time.Parse(layout, value); err == nil {
		return nil
	}

	return []lint.Diagnostic{newDiagnostic(CodeValidateBroadcastTime, path,
		fmt.Sprintf("%s: %q is not a valid HHMM time", field, value))}
}

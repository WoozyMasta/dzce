// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"encoding/json"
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

// jsonChecks compiles each embedded schema once, only when its kind is analyzed.
var jsonChecks = map[Kind]func() *jsonCheck{
	KindBunkerBroadcast:      jsonSchema("bunker-broadcast"),
	KindEffectArea:           jsonSchema("effect-area"),
	KindExternalLocks:        jsonSchema("external-locks"),
	KindGameplay:             jsonSchema("gameplay"),
	KindGameplayGearPresets:  jsonSchema("gameplay-gear-presets"),
	KindObjectSpawner:        jsonSchema("object-spawner"),
	KindPlayerRestrictedArea: jsonSchema("player-restricted-area"),
	KindUndergroundTriggers:  jsonSchema("underground-triggers"),
}

// structuralKeywords excludes type errors handled by the decoder and strict object policies.
var structuralKeywords = constraints.Only(
	constraints.Minimum, constraints.Maximum, constraints.Enum,
	constraints.MinLength, constraints.MaxLength, constraints.MinItems, constraints.MaxItems,
)

// jsonCheck shares immutable validation and message metadata across files.
type jsonCheck struct {
	validator *constraints.Validator                    // validator checks the decoded CE representation.
	fields    map[string]map[constraints.Keyword]string // fields indexes keyword literals by canonical pattern.
}

// jsonSchema treats an invalid embedded schema as a build defect.
func jsonSchema(name string) func() *jsonCheck {
	return sync.OnceValue(func() *jsonCheck {
		raw, err := schemas.Read(name)
		if err != nil {
			panic(err)
		}

		v, err := constraints.Compile(raw)
		if err != nil {
			panic(fmt.Errorf("compile embedded schema %s: %w", name, err))
		}

		fields := make(map[string]map[constraints.Keyword]string)
		for field := range v.Fields() {
			rules := make(map[constraints.Keyword]string)

			for _, r := range field.Rules {
				if structuralKeywords(r.Keyword) || r.Keyword == constraints.Type {
					rules[r.Keyword] = string(r.Value)
				}
			}

			// Skip unrelated subtrees when projecting large mission files.
			if len(rules) == 0 || len(rules) == 1 && rules[constraints.Type] != "" {
				continue
			}

			fields[field.Path] = rules
			for parent := field.Path; parent != "$"; {
				parent = parent[:strings.LastIndexAny(parent, ".[")]
				if _, exists := fields[parent]; exists {
					break
				}

				fields[parent] = nil
			}
		}

		return &jsonCheck{validator: v, fields: fields}
	})
}

// analyzeJSON keeps decoding, CE exceptions and source locations independent of schema validation.
func (s *validationSource) analyzeJSON(path string, value any, check *jsonCheck) []lint.Diagnostic {
	if len(check.fields) == 0 {
		return nil
	}

	var empty map[string]bool

	if _, ok := value.(*BunkerBroadcastFile); ok {
		empty = s.emptyJSONStrings()
	}

	instance := check.project(reflect.ValueOf(value), "$", "$", empty)

	raw, err := json.Marshal(instance)
	if err != nil {
		return []lint.Diagnostic{newDiagnostic(CodeParseInvalidContent, path, err.Error())}
	}

	violations, err := check.validator.ValidateJSON(raw, structuralKeywords)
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

// project preserves encoding/json's case folding and repeated key semantics.
// Ordinary marshaling loses present empty arrays to omitempty. A null coordinate
// row counts as an empty vector, while a null optional property is absent.
func (c *jsonCheck) project(v reflect.Value, pattern, path string, empty map[string]bool) any {
	v = reflect.Indirect(v)
	switch v.Kind() {
	case reflect.Struct:
		obj := make(map[string]any)
		typ := v.Type()

		for i := range v.NumField() {
			name, _, _ := strings.Cut(typ.Field(i).Tag.Get("json"), ",")
			child := pattern + "." + name

			if _, known := c.fields[child]; !known || !v.Field(i).CanInterface() {
				continue
			}

			field := v.Field(i)
			if field.IsZero() && (field.Kind() != reflect.String || !empty[strings.ToLower(path+"."+name)]) {
				continue
			}

			obj[name] = c.project(field, child, path+"."+name, empty)
		}

		return obj

	case reflect.Slice:
		if v.Type().Elem().Kind() != reflect.Struct && v.Type().Elem().Kind() != reflect.Slice {
			if v.IsNil() {
				return []any{}
			}

			return v.Interface()
		}

		items := make([]any, v.Len())
		for i := range items {
			items[i] = c.project(v.Index(i), pattern+"[]", fmt.Sprintf("%s[%d]", path, i), empty)
		}

		return items

	default:
		return v.Interface()
	}
}

// structuralFinding maps a schema failure to the established CE message and code.
func structuralFinding(path string, f *constraints.Violation, rules map[constraints.Keyword]string) lint.Diagnostic {
	field := f.InstancePath.String()
	code := CodeValidateInvalidLength

	var detail string

	switch f.Keyword {
	case constraints.Minimum, constraints.Maximum:
		code = CodeValidateNumericRange
		actual := string(f.Actual)

		if rules[constraints.Type] == `"integer"` {
			code = CodeValidateInvalidIntRange
		} else if number, err := strconv.ParseFloat(actual, 64); err == nil {
			// Match the original %v formatting, including exponent notation.
			actual = strconv.FormatFloat(number, 'g', -1, 64)
		}

		low, high := rules[constraints.Minimum], rules[constraints.Maximum]
		bounds := low + ".." + high

		if high == "" {
			bounds = "at least " + low
		} else if low == "" {
			bounds = "at most " + high
		}

		detail = fmt.Sprintf("%s is outside allowed range %s", actual, bounds)

	case constraints.Enum:
		code = CodeValidateUnknownEnum
		detail = fmt.Sprintf("%s is not one of %s", f.Actual, strings.ReplaceAll(string(f.Expected), ",", " "))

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

// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package schemas_test

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/woozymasta/dzce"
	"github.com/woozymasta/dzce/schemas"
	"github.com/woozymasta/lintkit/lint"
)

// TestJSONValidationBoundaries compares the embedded constraints with the CE
// diagnostics. Counts guard against silently skipping a schema or nested path.
func TestJSONValidationBoundaries(t *testing.T) {
	tests := []struct {
		name        string
		kind        dzce.Kind
		constraints int
	}{
		{name: "bunker-broadcast", kind: dzce.KindBunkerBroadcast, constraints: 29},
		{name: "effect-area", kind: dzce.KindEffectArea, constraints: 4},
		{name: "external-locks", kind: dzce.KindExternalLocks, constraints: 0},
		{name: "gameplay", kind: dzce.KindGameplay, constraints: 17},
		{name: "gameplay-gear-presets", kind: dzce.KindGameplayGearPresets, constraints: 6},
		{name: "object-spawner", kind: dzce.KindObjectSpawner, constraints: 4},
		{name: "player-restricted-area", kind: dzce.KindPlayerRestrictedArea, constraints: 10},
		{name: "underground-triggers", kind: dzce.KindUndergroundTriggers, constraints: 16},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fields, err := schemas.NestedFieldsForTest(test.name)
			if err != nil {
				t.Fatal(err)
			}

			count := 0

			for _, field := range fields {
				path := field.Path
				for node := &field.FieldSchema; node != nil; node = node.Items {
					count += checkJSONBoundaries(t, test.kind, path, node)
					path += "[]"
				}
			}

			if count != test.constraints {
				t.Errorf("checked %d constraints, want %d", count, test.constraints)
			}
		})
	}
}

// checkJSONBoundaries exercises both sides of each inclusive limit and every allowed enum value.
func checkJSONBoundaries(t *testing.T, kind dzce.Kind, path string, node *schemas.FieldSchema) int {
	t.Helper()

	count := 0
	check := func(keyword string, valid, invalid any, code lint.Code) {
		count++

		t.Run(path+"/"+keyword, func(t *testing.T) {
			checkJSONValue(t, kind, path, valid, "")
			checkJSONValue(t, kind, path, invalid, lint.ApplyCodePrefix("DZCE", code))
		})
	}

	rangeCode := dzce.CodeValidateNumericRange
	if node.Type == "integer" {
		rangeCode = dzce.CodeValidateInvalidIntRange
	}

	if kind == dzce.KindUndergroundTriggers && path == "$.Triggers[].ParentNetworkId[]" {
		checkNetworkIDBounds(t, kind, path, node)

		count += 2
	} else {
		if lower := node.Minimum; lower != nil {
			check("minimum", *lower, *lower-1, rangeCode)
		}

		if upper := node.Maximum; upper != nil {
			check("maximum", *upper, *upper+1, rangeCode)
		}
	}

	if len(node.Enum) > 0 {
		count++

		t.Run(path+"/enum", func(t *testing.T) {
			for _, value := range node.Enum {
				checkJSONValue(t, kind, path, value, "")
			}

			unknown := float64(0)
			for slices.Contains(node.Enum, any(unknown)) {
				unknown++
			}

			checkJSONValue(t, kind, path, unknown, lint.ApplyCodePrefix("DZCE", dzce.CodeValidateUnknownEnum))
		})
	}

	if lower := node.MinLength; lower != nil && *lower > 0 {
		value := boundaryString(*lower)
		check("minLength", value, value[1:], dzce.CodeValidateInvalidLength)
	}

	if upper := node.MaxLength; upper != nil {
		value := boundaryString(*upper)
		check("maxLength", value, value+"0", dzce.CodeValidateInvalidLength)
	}

	if lower := node.MinItems; lower != nil && *lower > 0 {
		value := boundaryArray(node, *lower)
		check("minItems", value, value[1:], dzce.CodeValidateInvalidLength)
	}

	if upper := node.MaxItems; upper != nil {
		value := boundaryArray(node, *upper+1)
		check("maxItems", value[:*upper], value, dzce.CodeValidateInvalidLength)
	}

	return count
}

// checkNetworkIDBounds distinguishes decoder overflow from CE range warnings.
func checkNetworkIDBounds(t *testing.T, kind dzce.Kind, path string, node *schemas.FieldSchema) {
	t.Helper()

	lower, upper := node.NumericBounds()
	if lower != "-9223372036854775808" || upper != "9223372036854775807" {
		t.Fatalf("unexpected int64 limits %s..%s", lower, upper)
	}

	for _, test := range []struct {
		keyword  string
		valid    json.Number
		overflow json.Number
	}{
		{"minimum", lower, "-9223372036854775809"},
		{"maximum", upper, "9223372036854775808"},
	} {
		t.Run(path+"/"+test.keyword, func(t *testing.T) {
			checkJSONValue(t, kind, path, test.valid, "")
			checkJSONValue(t, kind, path, test.overflow, lint.ApplyCodePrefix("DZCE", dzce.CodeParseInvalidJSON))
		})
	}
}

// boundaryString uses zero digits so valid broadcast times also satisfy HHMM syntax.
func boundaryString(length uint64) string {
	var value strings.Builder

	for range length {
		value.WriteByte('0')
	}

	return value.String()
}

// boundaryArray fills coordinate arrays with valid rows to isolate the outer length check.
func boundaryArray(node *schemas.FieldSchema, length uint64) []any {
	values := make([]any, length)
	for i := range values {
		values[i] = 0
		if node.Items != nil && node.Items.MinItems != nil {
			values[i] = boundaryArray(node.Items, *node.Items.MinItems)
		}
	}

	return values
}

// checkJSONValue expects a clean result, one CE warning or a decoder overflow.
func checkJSONValue(t *testing.T, kind dzce.Kind, path string, value any, want string) {
	t.Helper()

	data, err := json.Marshal(boundaryDocument(path, value))
	if err != nil {
		t.Fatal(err)
	}

	result := dzce.Default.Validate(kind, "probe.json", data)
	status, errorCount, severity := dzce.AnalysisStatusOK, 0, lint.SeverityWarning

	if want == lint.ApplyCodePrefix("DZCE", dzce.CodeParseInvalidJSON) {
		status, errorCount, severity = dzce.AnalysisStatusInvalid, 1, lint.SeverityError
	}

	if result.Status != status || result.ErrorCount != errorCount {
		t.Fatalf("%s %s: unexpected validation failure: %+v", path, data, result)
	}

	findings := result.Diagnostics
	if want == "" {
		if len(findings) != 0 {
			t.Errorf("%s %s: unexpected diagnostics: %+v", path, data, findings)
		}

		return
	}

	if len(findings) != 1 || lint.ApplyCodePrefix("DZCE", findings[0].Code) != want ||
		findings[0].Severity != severity {
		t.Fatalf("%s %s: want one %s finding, got %+v", path, data, want, findings)
	}

	finding := findings[0]
	prefix := strings.ReplaceAll(path, "[]", "[0]") + ": "

	if !strings.HasPrefix(finding.Message, prefix) {
		t.Errorf("want property path %q, got %q", prefix, finding.Message)
	}

	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}

	start, end := finding.Start.Offset, finding.End.Offset
	if start < 0 || start >= end || end > len(data) || !bytes.Equal(data[start:end], raw) {
		t.Errorf("%s: expected range for %s in %s, got [%d,%d)", path, raw, data, start, end)
	}
}

// boundaryDocument wraps one value in its parent objects and arrays.
// Restricted areas need complete boxes and polygons even when probing a single point.
func boundaryDocument(path string, value any) any {
	switch path {
	case "$.PRABoxes[][]":
		return map[string]any{"PRABoxes": []any{[]any{value, [3]int{}, [3]int{}}}}

	case "$.PRAPolygons[][]":
		return map[string]any{"PRAPolygons": []any{[]any{value, [2]int{}, [2]int{}}}}
	}

	for _, name := range slices.Backward(strings.Split(path, ".")) {
		for strings.HasSuffix(name, "[]") {
			value = []any{value}
			name = strings.TrimSuffix(name, "[]")
		}

		if name != "$" {
			value = map[string]any{name: value}
		}
	}

	return value
}

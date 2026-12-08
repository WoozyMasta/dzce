// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/woozymasta/dzce/schemas"
	"github.com/woozymasta/lintkit/lint"
	"github.com/woozymasta/schemadoc/constraints"
)

// TestXMLSchemaParity keeps schema checks off the runtime XML path.
func TestXMLSchemaParity(t *testing.T) {
	t.Parallel()

	names := map[Kind]string{
		KindTypes:                "types",
		KindEvents:               "events",
		KindEconomy:              "economy",
		KindGlobals:              "globals",
		KindMessages:             "messages",
		KindSpawnableTypes:       "spawnable-types",
		KindRandomPresets:        "random-presets",
		KindEconomyCore:          "economy-core",
		KindEnvironment:          "environment",
		KindEventSpawns:          "event-spawns",
		KindEventGroups:          "event-groups",
		KindPlayerSpawnPoints:    "player-spawn-points",
		KindWeather:              "weather",
		KindLimitsDefinition:     "limits-definition",
		KindLimitsDefinitionUser: "limits-definition-user",
		KindIgnoreList:           "ignore-list",
		KindTerritories:          "territory",
		KindMapGroupProto:        "map-group-proto",
		KindMapClusterProto:      "map-cluster-proto",
		KindMapGroupPos:          "map-group-pos",
		KindMapGroupDirt:         "map-group-dirt",
		KindMapGroupCluster:      "map-group-cluster",
		KindCEProjectConfig:      "ce-project-config",
	}

	for kind, format := range defaultRegistry.formats {
		model, ok := format.(xmlModel)
		if !ok {
			continue
		}

		name := names[kind]
		if name == "" {
			t.Fatalf("missing schema for %s", kind)
		}

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			raw, err := schemas.Read(name)
			if err != nil {
				t.Fatal(err)
			}

			validator, err := constraints.Compile(raw)
			if err != nil {
				t.Fatal(err)
			}

			checkXMLRequired(t, model.xmlRoot(), "$", validator.Index(nil))

			for path, field := range validator.Index(structuralKeywords) {
				if field.Literal(constraints.Enum) == "" && field.Literal(constraints.Minimum) == "" {
					continue
				}

				if kind == KindWeather && (path == "$.enable" || path == "$.reset") {
					// The XML codec rejects unsupported switches before projection.
					continue
				}

				checkXMLBoundary(t, kind, validator, path, field)
			}
		})
	}
}

// checkXMLRequired compares model presence rules up to each recursive reference.
func checkXMLRequired(t *testing.T, model *xmlElement, path string, fields map[string]constraints.Field) {
	t.Helper()

	if model == nil || fields[path].Recursive {
		return
	}

	for key, prop := range model.properties {
		child := path + "." + key
		field, ok := fields[child]

		if !ok {
			// Punctuated keys such as territory-type-list use bracket notation.
			child = fmt.Sprintf("%s[%q]", path, key)
			field, ok = fields[child]
		}

		if !ok {
			t.Errorf("missing schema property %s", child)

			continue
		}

		required := prop.attr && slices.Contains(model.required, prop.name)
		// An omitted folder resolves relative to the including core.
		// A weather overlay can inherit the previous document's switches.
		switch child {
		case "$.ce[].folder", "$.enable", "$.reset":
			if !field.Required || required {
				t.Errorf("unexpected optional XML contract at %s", child)
			}

		default:
			if field.Required != required {
				t.Errorf("%s: schema required=%v, XML required=%v", child, field.Required, required)
			}
		}

		if prop.typ.Kind() == reflect.Slice {
			child += "[]"
		}

		if !prop.attr {
			checkXMLRequired(t, model.children[prop.name], child, fields)
		}
	}
}

// checkXMLBoundary compares the same field in XML and its decoded JSON representation.
func checkXMLBoundary(t *testing.T, kind Kind, validator *constraints.Validator, path string, field constraints.Field) {
	t.Helper()

	parts := strings.Split(path, ".")
	name := parts[len(parts)-1]
	good, bad := "1", "3"

	if field.Literal(constraints.Minimum) != "" {
		bad = "-1"
	}

	var pattern string

	switch kind {
	case KindMessages:
		pattern = "<messages><message><" + name + ">%s</" + name + "></message></messages>"

	case KindTypes:
		pattern = `<types><type name="A"><flags ` + name + `="%s"/></type></types>`

	case KindEvents:
		pattern = `<events><event name="A"><flags ` + name + `="%s"/></event></events>`
		if name == "active" {
			pattern = `<events><event name="A"><active>%s</active></event></events>`
		}

	case KindSpawnableTypes, KindRandomPresets:
		pattern = chanceXMLPattern(kind, parts[1:len(parts)-1])

	case KindGlobals:
		pattern = `<variables><var name="A" value="1" type="%s"/></variables>`

	case KindEconomy:
		pattern = "<economy><" + parts[1] + " " + name + `="%s"/></economy>`

	case KindEconomyCore:
		good, bad = "yes", "bad"
		if name == "act" {
			good = "car"
		}

		pattern = `<economycore><classes><rootclass name="A" ` + name + `="%s"/></classes></economycore>`

	default:
		t.Fatalf("missing XML boundary case for %s", path)
	}

	var baseline int

	for i, value := range []string{good, bad} {
		data := fmt.Appendf(nil, pattern, value)

		decoded, err := Decode(kind, data)
		if err != nil {
			t.Fatal(err)
		}

		raw, err := json.Marshal(decoded)
		if err != nil {
			t.Fatal(err)
		}

		violations, err := validator.ValidateJSON(raw, structuralKeywords)
		if err != nil || len(violations) != i || i == 1 && violations[0].InstancePath.Pattern() != path {
			t.Fatalf("%s: %v, %v", data, violations, err)
		}

		ds := ValidateContentAs(kind, "input.xml", data).Diagnostics
		if i == 0 {
			baseline = len(ds)

			continue
		}

		found := slices.ContainsFunc(ds, func(d lint.Diagnostic) bool {
			return string(data[d.Start.Offset:d.End.Offset]) == bad
		})
		if len(ds) != baseline+1 || !found {
			t.Errorf("%s: expected one additional XML diagnostic, got %+v", data, ds)
		}
	}
}

// chanceXMLPattern builds a single branch through recursive cargo and attachments.
func chanceXMLPattern(kind Kind, parts []string) string {
	root := "spawnabletypes"
	if kind == KindRandomPresets {
		root = "randompresets"
	}

	body := ""

	for i, part := range slices.Backward(parts) {
		tag := strings.TrimSuffix(part, "[]")
		attrs := ""

		if i == 0 || tag == "item" {
			attrs = ` name="A"`
		}

		if i == len(parts)-1 {
			attrs += ` chance="%s"`
		}

		body = "<" + tag + attrs + ">" + body + "</" + tag + ">"
	}

	return "<" + root + ">" + body + "</" + root + ">"
}

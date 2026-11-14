// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/woozymasta/lintkit/lint"
)

const (
	// AnalysisStatusOK means the content was checked without error-severity findings.
	AnalysisStatusOK AnalysisStatus = "ok"

	// AnalysisStatusInvalid means parsing or checks produced an error-severity finding.
	AnalysisStatusInvalid AnalysisStatus = "invalid"

	// AnalysisStatusUnsupported means the content kind could not be identified.
	AnalysisStatusUnsupported AnalysisStatus = "unsupported"
)

const (
	// globalsVarLootDamageMin stores globals.xml key name.
	globalsVarLootDamageMin = "lootdamagemin"

	// globalsVarLootDamageMax stores globals.xml key name.
	globalsVarLootDamageMax = "lootdamagemax"

	// globalsVarTimeLogin stores globals.xml key name.
	globalsVarTimeLogin = "timelogin"

	// globalsVarTimeLogout stores globals.xml key name.
	globalsVarTimeLogout = "timelogout"

	// globalsVarInitialSpawn stores globals.xml key name.
	globalsVarInitialSpawn = "initialspawn"

	// globalsVarRestartSpawn stores globals.xml key name.
	globalsVarRestartSpawn = "restartspawn"

	// globalsVarAnimalMaxCount stores globals.xml key name.
	globalsVarAnimalMaxCount = "animalmaxcount"

	// globalsVarZombieMaxCount stores globals.xml key name.
	globalsVarZombieMaxCount = "zombiemaxcount"

	// globalsVarRespawnLimit stores globals.xml key name.
	globalsVarRespawnLimit = "respawnlimit"

	// globalsVarRespawnTypes stores globals.xml key name.
	globalsVarRespawnTypes = "respawntypes"

	// economyCoreDefaultBackupPeriod stores defaults key.
	economyCoreDefaultBackupPeriod = "backup_period"

	// economyCoreDefaultBackupCount stores defaults key.
	economyCoreDefaultBackupCount = "backup_count"

	// economyCoreDefaultWorldSegments stores defaults key.
	economyCoreDefaultWorldSegments = "world_segments"

	// economyCoreDefaultDynRadius stores defaults key.
	economyCoreDefaultDynRadius = "dyn_radius"

	// economyCoreDefaultDynSMin stores defaults key.
	economyCoreDefaultDynSMin = "dyn_smin"

	// economyCoreDefaultDynSMax stores defaults key.
	economyCoreDefaultDynSMax = "dyn_smax"

	// economyCoreDefaultDynDMin stores defaults key.
	economyCoreDefaultDynDMin = "dyn_dmin"

	// economyCoreDefaultDynDMax stores defaults key.
	economyCoreDefaultDynDMax = "dyn_dmax"
)

var (
	// globalsRangeBaseline stores known range checks by lower-cased key.
	globalsRangeBaseline = map[string]globalsRangeSpec{
		globalsVarLootDamageMin: {
			min:    0,
			max:    1,
			hasMin: true,
			hasMax: true,
		},
		globalsVarLootDamageMax: {
			min:    0,
			max:    1,
			hasMin: true,
			hasMax: true,
		},
		globalsVarTimeLogin: {
			min:    0,
			max:    65536,
			hasMin: true,
			hasMax: true,
		},
		globalsVarTimeLogout: {
			min:    0,
			max:    65536,
			hasMin: true,
			hasMax: true,
		},
		globalsVarInitialSpawn: {
			min:    0,
			max:    100,
			hasMin: true,
			hasMax: true,
		},
		globalsVarRestartSpawn: {
			min:    0,
			max:    100,
			hasMin: true,
			hasMax: true,
		},
		globalsVarAnimalMaxCount: {
			min:    0,
			hasMin: true,
		},
		globalsVarZombieMaxCount: {
			min:    0,
			hasMin: true,
		},
		globalsVarRespawnLimit: {
			min:    0,
			hasMin: true,
		},
		globalsVarRespawnTypes: {
			min:    0,
			hasMin: true,
		},
	}

	// eventsPositionValues stores supported events.xml position values.
	eventsPositionValues = map[string]struct{}{
		"fixed":   {},
		"player":  {},
		"uniform": {},
	}

	// eventsLimitValues stores supported events.xml limit values.
	eventsLimitValues = map[string]struct{}{
		"child":  {},
		"custom": {},
		"mixed":  {},
		"parent": {},
	}

	// economyCoreBoolDefaults stores known bool-like economycore defaults.
	economyCoreBoolDefaults = map[string]struct{}{
		"log_ce_startup":      {},
		"save_events_startup": {},
		"save_types_startup":  {},
	}
)

// AnalysisStatus reports whether content was recognized and passed CE checks.
type AnalysisStatus string

// AnalysisResult contains the status, error count, and diagnostics for CE content.
type AnalysisResult struct {
	// Status reports whether the content was recognized and passed checks.
	Status AnalysisStatus `json:"status"`

	// Diagnostics contains parse, structural, and semantic findings.
	Diagnostics []lint.Diagnostic `json:"diagnostics"`

	// ErrorCount is the number of diagnostics with error severity.
	ErrorCount int `json:"errorCount"`
}

// globalsRangeSpec stores baseline range constraints for one globals key.
type globalsRangeSpec struct {
	min    float64 // min stores minimum accepted value.
	max    float64 // max stores maximum accepted value.
	hasMin bool    // hasMin reports whether minimum bound is enabled.
	hasMax bool    // hasMax reports whether maximum bound is enabled.
}

// ValidateContent decodes one CE file and runs its structural and semantic checks.
// XML must be well formed and have one root.
// JSON decodes into its Go model without strict unknown-field or generated JSON Schema validation.
// Parse and check failures appear in the returned result;
// unsupported kinds have status [AnalysisStatusUnsupported].
func ValidateContent(path string, data []byte) AnalysisResult {
	normalizedPath := strings.TrimSpace(path)
	kind := DetectKind(normalizedPath)

	if kind == KindUnknown {
		kind = detectKindByContent(normalizedPath, data)
	}

	if kind == KindUnknown {
		diagnostics := analyzeUnknownKindXML(normalizedPath, data)
		result := makeAnalysisResult(diagnostics)

		for i := range diagnostics {
			if diagnostics[i].Code == lint.ApplyCodePrefix("DZCE", CodeParseInvalidXML) {
				return result
			}
		}

		result.Status = AnalysisStatusUnsupported

		return result
	}

	diagnostics := make([]lint.Diagnostic, 0, 16)

	if isXMLKind(kind) {
		var err error

		diagnostics, err = checkRequiredAttributes(normalizedPath, kind, data)
		if err != nil {
			diagnostics = append(diagnostics, newDiagnostic(
				CodeParseInvalidXML,
				normalizedPath,
				fmt.Sprintf("failed to decode XML kind %s: %v", kind, err),
			))

			return makeAnalysisResult(diagnostics)
		}
	}

	value, err := Decode(kind, data)
	if err != nil {
		switch {
		case isJSONKind(kind):
			diagnostics = append(diagnostics, newDiagnostic(
				CodeParseInvalidJSON,
				normalizedPath,
				fmt.Sprintf("failed to decode JSON kind %s: %v", kind, err),
			))

		case isXMLKind(kind):
			diagnostics = append(diagnostics, newDiagnostic(
				CodeParseInvalidXML,
				normalizedPath,
				fmt.Sprintf("failed to decode XML kind %s: %v", kind, err),
			))

		default:
			diagnostics = append(diagnostics, newDiagnostic(
				CodeParseInvalidContent,
				normalizedPath,
				fmt.Sprintf("failed to decode content kind %s: %v", kind, err),
			))
		}

		return makeAnalysisResult(diagnostics)
	}

	diagnostics = append(diagnostics, analyzeDecodedValue(normalizedPath, value)...)

	return makeAnalysisResult(diagnostics)
}

// ValidateFile reads and validates one CE file.
func ValidateFile(path string) (AnalysisResult, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return AnalysisResult{}, fmt.Errorf("read CE file %q: %w", path, err)
	}

	return ValidateContent(path, data), nil
}

// AnalyzeLintContent returns the complete analysis result for CE content.
func AnalyzeLintContent(path string, data []byte) AnalysisResult {
	return ValidateContent(path, data)
}

// makeAnalysisResult derives the result status and error count from lintkit severities.
func makeAnalysisResult(diagnostics []lint.Diagnostic) AnalysisResult {
	result := AnalysisResult{
		Status:      AnalysisStatusOK,
		Diagnostics: diagnostics,
	}

	for i := range diagnostics {
		if diagnostics[i].Severity == lint.SeverityError {
			result.ErrorCount++
		}
	}

	if result.ErrorCount > 0 {
		result.Status = AnalysisStatusInvalid
	}

	return result
}

// analyzeDecodedValue applies the existing kind-specific CE checks.
func analyzeDecodedValue(path string, value any) []lint.Diagnostic {
	diagnostics := make([]lint.Diagnostic, 0, 16)

	switch typed := value.(type) {
	case *TypesFile:
		diagnostics = append(diagnostics, analyzeTypesFile(path, typed)...)

	case *EventsFile:
		diagnostics = append(diagnostics, analyzeEventsFile(path, typed)...)

	case *MessagesFile:
		diagnostics = append(diagnostics, analyzeMessagesFile(path, typed)...)

	case *GlobalsFile:
		diagnostics = append(diagnostics, analyzeGlobalsFile(path, typed)...)

	case *EconomyCoreFile:
		diagnostics = append(diagnostics, analyzeEconomyCoreFile(path, typed)...)
		diagnostics = append(diagnostics, analyzeEconomyCoreEnums(path, typed)...)

	case *EconomyFile:
		diagnostics = append(diagnostics, analyzeEconomyFile(path, typed)...)

	case *SpawnableTypesFile:
		diagnostics = append(diagnostics, analyzeSpawnableTypesFile(path, typed)...)

	case *RandomPresetsFile:
		diagnostics = append(diagnostics, analyzeRandomPresetsFile(path, typed)...)

	case *GameplayFile:
		diagnostics = append(diagnostics, analyzeGameplayFile(path, typed)...)

	case *BunkerBroadcastFile:
		diagnostics = append(diagnostics, analyzeBunkerBroadcastFile(path, typed)...)

	case *EffectAreaFile:
		diagnostics = append(diagnostics, analyzeEffectAreaFile(path, typed)...)

	case *PlayerRestrictedAreaFile:
		diagnostics = append(diagnostics, analyzePlayerRestrictedAreaFile(path, typed)...)

	case *UndergroundTriggersFile:
		diagnostics = append(diagnostics, analyzeUndergroundTriggersFile(path, typed)...)

	case *ObjectSpawnerFile:
		diagnostics = append(diagnostics, analyzeObjectSpawnerFile(path, typed)...)

	case *GameplayGearPresetsFile:
		diagnostics = append(diagnostics, analyzeGameplayGearPresetsFile(path, typed)...)

	default:
		return diagnostics
	}

	return diagnostics
}

// analyzeUnknownKindXML tries to classify unknown XML payload parse issues.
func analyzeUnknownKindXML(path string, data []byte) []lint.Diagnostic {
	if strings.ToLower(strings.TrimSpace(fileExt(path))) != ".xml" {
		return nil
	}

	var root xml.Name

	if err := xml.Unmarshal(data, &root); err != nil {
		return []lint.Diagnostic{
			newDiagnostic(
				CodeParseInvalidXML,
				path,
				fmt.Sprintf("failed to parse XML payload: %v", err),
			),
		}
	}

	return []lint.Diagnostic{
		newDiagnostic(
			CodeParseUnknownRoot,
			path,
			fmt.Sprintf("unsupported XML root <%s>", root.Local),
		),
	}
}

// lintEntityName preserves the exact merge key for classes and events.
// Ignore blank names here so required-attribute checks can report them separately.
func lintEntityName(name string) string {
	if strings.TrimSpace(name) == "" {
		return ""
	}

	return name
}

// analyzeTypesFile runs types.xml semantic checks.
func analyzeTypesFile(path string, file *TypesFile) []lint.Diagnostic {
	if file == nil {
		return nil
	}

	seen := make(map[string]struct{}, len(file.Types))
	diagnostics := make([]lint.Diagnostic, 0, 16)

	for index := range file.Types {
		item := file.Types[index]
		nameKey := lintEntityName(item.Name)

		if nameKey != "" {
			if _, exists := seen[nameKey]; exists {
				diagnostics = append(diagnostics, newDiagnostic(
					CodeTypesDuplicateName,
					path,
					fmt.Sprintf("types.xml has duplicate type name %q", item.Name),
				))
			} else {
				seen[nameKey] = struct{}{}
			}
		}

		if item.Nominal != nil && *item.Nominal < 0 {
			diagnostics = append(diagnostics, newDiagnostic(
				CodeTypesNominalNegative,
				path,
				fmt.Sprintf("type %q has negative nominal=%d", item.Name, *item.Nominal),
			))
		}

		if item.Min != nil && *item.Min < 0 {
			diagnostics = append(diagnostics, newDiagnostic(
				CodeValidateInvalidIntRange,
				path,
				fmt.Sprintf("type %q has min=%d outside expected range", item.Name, *item.Min),
			))
		}

		if item.Min != nil && item.Nominal != nil &&
			*item.Nominal > 0 && *item.Min > *item.Nominal {
			diagnostics = append(diagnostics, newDiagnostic(
				CodeTypesMinGreaterThanNominal,
				path,
				fmt.Sprintf(
					"type %q has min=%d greater than nominal=%d",
					item.Name,
					*item.Min,
					*item.Nominal,
				),
			))
		}

		if item.Flags != nil {
			if isTypeFlagsIncomplete(item.Flags) {
				diagnostics = append(diagnostics, newDiagnostic(
					CodeTypesFlagsIncomplete,
					path,
					fmt.Sprintf("type %q has incomplete flags block", item.Name),
				))
			}

			diagnostics = append(
				diagnostics,
				checkTypeFlag(path, item.Name, "count_in_cargo", item.Flags.CountInCargo)...,
			)
			diagnostics = append(
				diagnostics,
				checkTypeFlag(path, item.Name, "count_in_hoarder", item.Flags.CountInHoarder)...,
			)
			diagnostics = append(
				diagnostics,
				checkTypeFlag(path, item.Name, "count_in_map", item.Flags.CountInMap)...,
			)
			diagnostics = append(
				diagnostics,
				checkTypeFlag(path, item.Name, "count_in_player", item.Flags.CountInPlayer)...,
			)
			diagnostics = append(
				diagnostics,
				checkTypeFlag(path, item.Name, "crafted", item.Flags.Crafted)...,
			)
			diagnostics = append(
				diagnostics,
				checkTypeFlag(path, item.Name, "deloot", item.Flags.Deloot)...,
			)
		}

		diagnostics = append(
			diagnostics,
			checkTypeQuantity(path, item.Name, item.QuantityMin, item.QuantityMax)...,
		)
	}

	return diagnostics
}

// checkTypeQuantity validates quantmin/quantmax constraints.
func checkTypeQuantity(
	path string,
	typeName string,
	quantityMin *int,
	quantityMax *int,
) []lint.Diagnostic {
	diagnostics := make([]lint.Diagnostic, 0, 2)

	if quantityMin != nil && !isValidQuantityValue(*quantityMin) {
		diagnostics = append(diagnostics, newDiagnostic(
			CodeTypesQuantityRange,
			path,
			fmt.Sprintf("type %q has invalid quantmin=%d", typeName, *quantityMin),
		))
	}

	if quantityMax != nil && !isValidQuantityValue(*quantityMax) {
		diagnostics = append(diagnostics, newDiagnostic(
			CodeTypesQuantityRange,
			path,
			fmt.Sprintf("type %q has invalid quantmax=%d", typeName, *quantityMax),
		))
	}

	if quantityMin != nil &&
		quantityMax != nil &&
		*quantityMin >= 0 &&
		*quantityMax >= 0 &&
		*quantityMin > *quantityMax {
		diagnostics = append(diagnostics, newDiagnostic(
			CodeTypesQuantityRange,
			path,
			fmt.Sprintf(
				"type %q has quantmin=%d greater than quantmax=%d",
				typeName,
				*quantityMin,
				*quantityMax,
			),
		))
	}

	return diagnostics
}

// analyzeEventsFile runs events.xml semantic checks.
func analyzeEventsFile(path string, file *EventsFile) []lint.Diagnostic {
	if file == nil {
		return nil
	}

	seen := make(map[string]struct{}, len(file.Events))
	diagnostics := make([]lint.Diagnostic, 0, 16)

	for index := range file.Events {
		item := file.Events[index]
		nameKey := lintEntityName(item.Name)

		if nameKey != "" {
			if _, exists := seen[nameKey]; exists {
				diagnostics = append(diagnostics, newDiagnostic(
					CodeEventsDuplicateName,
					path,
					fmt.Sprintf("events.xml has duplicate event name %q", item.Name),
				))
			} else {
				seen[nameKey] = struct{}{}
			}
		}

		if item.Active != nil && !isCanonicalBool(*item.Active) {
			diagnostics = append(diagnostics, newDiagnostic(
				CodeEventsFlagNonCanonical,
				path,
				fmt.Sprintf("event %q has non-canonical active=%d", item.Name, *item.Active),
			))
		}

		if item.Flags != nil {
			diagnostics = append(
				diagnostics,
				checkEventFlag(path, item.Name, "deletable", item.Flags.Deletable)...,
			)
			diagnostics = append(
				diagnostics,
				checkEventFlag(path, item.Name, "init_random", item.Flags.InitRandom)...,
			)
			diagnostics = append(
				diagnostics,
				checkEventFlag(path, item.Name, "remove_damaged", item.Flags.RemoveDamaged)...,
			)
		}

		if item.Position != nil {
			value := strings.ToLower(strings.TrimSpace(*item.Position))
			if value != "" {
				if _, ok := eventsPositionValues[value]; !ok {
					diagnostics = append(diagnostics, newDiagnostic(
						CodeEventsUnknownPosition,
						path,
						fmt.Sprintf("event %q has unknown position=%q", item.Name, *item.Position),
					))
				}
			}
		}

		if item.Limit != nil {
			value := strings.ToLower(strings.TrimSpace(*item.Limit))
			if value != "" {
				if _, ok := eventsLimitValues[value]; !ok {
					diagnostics = append(diagnostics, newDiagnostic(
						CodeEventsUnknownLimit,
						path,
						fmt.Sprintf("event %q has unknown limit=%q", item.Name, *item.Limit),
					))
				}
			}
		}

		if item.Min != nil && item.Nominal != nil &&
			*item.Nominal > 0 && *item.Min > *item.Nominal {
			diagnostics = append(diagnostics, newDiagnostic(
				CodeEventsInvalidLimitWindow,
				path,
				fmt.Sprintf(
					"event %q has min=%d greater than nominal=%d",
					item.Name,
					*item.Min,
					*item.Nominal,
				),
			))
		}

		if item.Min != nil && item.Max != nil &&
			*item.Max > 0 && *item.Max < *item.Min {
			diagnostics = append(diagnostics, newDiagnostic(
				CodeEventsInvalidLimitWindow,
				path,
				fmt.Sprintf(
					"event %q has max=%d less than min=%d",
					item.Name,
					*item.Max,
					*item.Min,
				),
			))
		}
	}

	return diagnostics
}

// checkEventFlag validates one event flags integer value.
func checkEventFlag(
	path string,
	eventName string,
	flagName string,
	value *int,
) []lint.Diagnostic {
	if value == nil || isCanonicalBool(*value) {
		return nil
	}

	return []lint.Diagnostic{
		newDiagnostic(
			CodeEventsFlagNonCanonical,
			path,
			fmt.Sprintf(
				"event %q has non-canonical flags.%s=%d",
				eventName,
				flagName,
				*value,
			),
		),
	}
}

// analyzeGlobalsFile runs globals.xml semantic checks.
func analyzeGlobalsFile(path string, file *GlobalsFile) []lint.Diagnostic {
	if file == nil {
		return nil
	}

	diagnostics := make([]lint.Diagnostic, 0, 16)

	for index := range file.Vars {
		item := file.Vars[index]
		nameKey := strings.ToLower(strings.TrimSpace(item.Name))
		rawValue := strings.TrimSpace(item.Value)

		switch item.Type {
		case VariableTypeInt:
			parsed, err := strconv.Atoi(rawValue)
			if err != nil {
				diagnostics = append(diagnostics, newDiagnostic(
					CodeGlobalsValueTypeMismatch,
					path,
					fmt.Sprintf(
						"globals var %q has type=0 but value %q is not int",
						item.Name,
						item.Value,
					),
				))

				continue
			}

			diagnostics = append(
				diagnostics,
				checkGlobalsRange(path, item.Name, nameKey, float64(parsed))...,
			)

		case VariableTypeFloat:
			parsed, err := strconv.ParseFloat(rawValue, 64)
			if err != nil || !isFiniteFloat64(parsed) {
				diagnostics = append(diagnostics, newDiagnostic(
					CodeGlobalsValueTypeMismatch,
					path,
					fmt.Sprintf(
						"globals var %q has type=1 but value %q is not a finite float",
						item.Name,
						item.Value,
					),
				))

				continue
			}

			diagnostics = append(
				diagnostics,
				checkGlobalsRange(path, item.Name, nameKey, parsed)...,
			)

		case VariableTypeString:
			continue

		default:
			diagnostics = append(diagnostics, newDiagnostic(
				CodeGlobalsInvalidTypeTag,
				path,
				fmt.Sprintf(
					"globals var %q has unsupported type=%d",
					item.Name,
					item.Type,
				),
			))
		}
	}

	return diagnostics
}

// analyzeSpawnableTypesFile runs cfgspawnabletypes.xml semantic checks.
func analyzeSpawnableTypesFile(
	path string,
	file *SpawnableTypesFile,
) []lint.Diagnostic {
	if file == nil {
		return nil
	}

	diagnostics := make([]lint.Diagnostic, 0, 16)

	for index := range file.Types {
		item := file.Types[index]

		if item.Damage != nil {
			diagnostics = append(
				diagnostics,
				checkSpawnableMinMax(path, item.Name, "damage", item.Damage)...,
			)
		}

		for cargoIndex := range item.Cargo {
			if item.Cargo[cargoIndex].Chance != nil {
				diagnostics = append(diagnostics, checkSpawnableChance(
					path,
					item.Name,
					"cargo",
					*item.Cargo[cargoIndex].Chance,
				)...)
			}

			diagnostics = append(
				diagnostics,
				checkSpawnableDuplicateItems(
					path,
					item.Name,
					"cargo",
					item.Cargo[cargoIndex].Items,
				)...,
			)
			diagnostics = append(
				diagnostics,
				checkSpawnableItemChances(
					path,
					item.Name,
					"cargo",
					item.Cargo[cargoIndex].Items,
				)...,
			)
			diagnostics = append(diagnostics, checkNestedSpawnableChances(
				path,
				item.Name,
				item.Cargo[cargoIndex].Items,
			)...)
		}

		for attachmentIndex := range item.Attachments {
			if item.Attachments[attachmentIndex].Chance != nil {
				diagnostics = append(diagnostics, checkSpawnableChance(
					path,
					item.Name,
					"attachments",
					*item.Attachments[attachmentIndex].Chance,
				)...)
			}

			diagnostics = append(
				diagnostics,
				checkSpawnableDuplicateItems(
					path,
					item.Name,
					"attachments",
					item.Attachments[attachmentIndex].Items,
				)...,
			)

			diagnostics = append(
				diagnostics,
				checkSpawnableItemChances(
					path,
					item.Name,
					"attachments",
					item.Attachments[attachmentIndex].Items,
				)...,
			)
			diagnostics = append(diagnostics, checkNestedSpawnableChances(
				path,
				item.Name,
				item.Attachments[attachmentIndex].Items,
			)...)
		}
	}

	return diagnostics
}

// analyzeRandomPresetsFile runs cfgrandompresets.xml semantic checks.
func analyzeRandomPresetsFile(path string, file *RandomPresetsFile) []lint.Diagnostic {
	if file == nil {
		return nil
	}

	diagnostics := make([]lint.Diagnostic, 0, 8)
	diagnostics = append(
		diagnostics,
		checkRandomPresetGroup(path, "cargo", file.Cargo)...,
	)
	diagnostics = append(
		diagnostics,
		checkRandomPresetGroup(path, "attachments", file.Attachments)...,
	)

	return diagnostics
}

// checkRandomPresetGroup validates one random preset group.
func checkRandomPresetGroup(
	path string,
	group string,
	presets []RandomPreset,
) []lint.Diagnostic {
	seen := make(map[string]struct{}, len(presets))
	diagnostics := make([]lint.Diagnostic, 0, 4)

	for index := range presets {
		preset := &presets[index]
		nameKey := strings.ToLower(strings.TrimSpace(preset.Name))

		if nameKey != "" {
			if _, exists := seen[nameKey]; exists {
				diagnostics = append(diagnostics, newDiagnostic(
					CodeRandomPresetsDuplicateName,
					path,
					fmt.Sprintf(
						"randompresets %s has duplicate preset name %q",
						group,
						preset.Name,
					),
				))
			} else {
				seen[nameKey] = struct{}{}
			}
		}

		if preset.Chance != nil &&
			(!isFiniteFloat64(*preset.Chance) || *preset.Chance < 0 || *preset.Chance > 1) {
			diagnostics = append(diagnostics, newDiagnostic(
				CodeSpawnableChanceRange,
				path,
				fmt.Sprintf(
					"randompresets %s preset %q chance=%v outside finite range 0..1",
					group,
					preset.Name,
					*preset.Chance,
				),
			))
		}

		if len(preset.Items) == 0 {
			diagnostics = append(diagnostics, newDiagnostic(
				CodeRandomPresetsEmptyItems,
				path,
				fmt.Sprintf(
					"randompresets %s preset %q has no items",
					group,
					preset.Name,
				),
			))
		}

		diagnostics = append(diagnostics, checkRandomPresetItemChances(
			path,
			group,
			preset.Name,
			preset.Items,
		)...)
	}

	return diagnostics
}

// checkSpawnableMinMax validates spawnable min/max in 0..1 interval.
func checkSpawnableMinMax(
	path string,
	typeName string,
	field string,
	value *SpawnableMinMax,
) []lint.Diagnostic {
	if value == nil {
		return nil
	}

	diagnostics := make([]lint.Diagnostic, 0, 3)
	if value.Min != nil &&
		(!isFiniteFloat64(*value.Min) || *value.Min < 0 || *value.Min > 1) {
		diagnostics = append(diagnostics, newDiagnostic(
			CodeSpawnableDamageRange,
			path,
			fmt.Sprintf(
				"type %q has %s.min=%v outside 0..1",
				typeName,
				field,
				*value.Min,
			),
		))
	}

	if value.Max != nil &&
		(!isFiniteFloat64(*value.Max) || *value.Max < 0 || *value.Max > 1) {
		diagnostics = append(diagnostics, newDiagnostic(
			CodeSpawnableDamageRange,
			path,
			fmt.Sprintf(
				"type %q has %s.max=%v outside 0..1",
				typeName,
				field,
				*value.Max,
			),
		))
	}

	if value.Min != nil && value.Max != nil && *value.Min > *value.Max {
		diagnostics = append(diagnostics, newDiagnostic(
			CodeSpawnableDamageRange,
			path,
			fmt.Sprintf(
				"type %q has %s.min=%v greater than %s.max=%v",
				typeName,
				field,
				*value.Min,
				field,
				*value.Max,
			),
		))
	}

	return diagnostics
}

// checkSpawnableChance validates a cargo or attachment group probability.
func checkSpawnableChance(
	path string,
	typeName string,
	field string,
	value float64,
) []lint.Diagnostic {
	if isFiniteFloat64(value) && value >= 0 && value <= 1 {
		return nil
	}

	return []lint.Diagnostic{
		newDiagnostic(
			CodeSpawnableChanceRange,
			path,
			fmt.Sprintf(
				"type %q has %s group chance=%v outside finite range 0..1",
				typeName,
				field,
				value,
			),
		),
	}
}

// checkSpawnableItemChances validates candidate probabilities or percentage weights.
func checkSpawnableItemChances(
	path string,
	typeName string,
	group string,
	items []SpawnableItem,
) []lint.Diagnostic {
	diagnostics := make([]lint.Diagnostic, 0, 2)
	percentWeights := false
	allChancesPresent := true
	invalidValue := false

	for index := range items {
		chance := items[index].Chance
		if chance == nil {
			allChancesPresent = false

			continue
		}

		value := *chance
		if !isFiniteFloat64(value) || value < 0 {
			diagnostics = append(diagnostics, newDiagnostic(
				CodeSpawnableChanceRange,
				path,
				fmt.Sprintf(
					"type %q has %s item %q chance=%v outside finite non-negative range",
					typeName,
					group,
					items[index].Name,
					value,
				),
			))
			invalidValue = true

			continue
		}

		if value > 1 {
			percentWeights = true
		}
	}

	if !percentWeights || invalidValue {
		return diagnostics
	}

	sum := 0.0
	weightCount := 0
	fractionalCount := 0

	for index := range items {
		chance := items[index].Chance
		if chance == nil {
			continue
		}

		sum += *chance
		if *chance > 1 {
			weightCount++
		} else if *chance > 0 {
			fractionalCount++
		}

		if *chance <= 100 {
			continue
		}

		diagnostics = append(diagnostics, newDiagnostic(
			CodeSpawnableChanceRange,
			path,
			fmt.Sprintf(
				"type %q has %s item %q weight=%v outside range 0..100",
				typeName,
				group,
				items[index].Name,
				*chance,
			),
		))
		invalidValue = true
	}

	if invalidValue || !allChancesPresent {
		return diagnostics
	}

	// TODO: Confirm this percentage-weight interpretation against the CE engine.
	// BI's mission-file docs omit item chance bounds; vanilla Sakhal groups use
	// values above 1 that sum to 100, while community references disagree.
	if math.Abs(sum-100) > 0.01 {
		diagnostics = append(diagnostics, newDiagnostic(
			CodeSpawnableChanceRange,
			path,
			fmt.Sprintf(
				"type %q has %s item chance weights summing to %v, want 100",
				typeName,
				group,
				sum,
			),
		))

		return diagnostics
	}

	// A group totaling 100 can still mix probability and percentage scales.
	// Ignore zero and exact-one values because they do not identify a scale.
	// TODO: This majority check is a heuristic; tiny percentage weights may be valid.
	if fractionalCount > weightCount {
		diagnostics = append(diagnostics, newDiagnostic(
			CodeSpawnableChanceRange,
			path,
			fmt.Sprintf(
				"type %q has %s item chances mixing probabilities and percentage weights",
				typeName,
				group,
			),
		))
	}

	return diagnostics
}

// checkGlobalsRange validates one parsed globals value against baseline range.
func checkGlobalsRange(
	path string,
	name string,
	nameKey string,
	value float64,
) []lint.Diagnostic {
	spec, ok := globalsRangeBaseline[nameKey]
	if !ok {
		return nil
	}

	if !isFiniteFloat64(value) {
		return []lint.Diagnostic{
			newDiagnostic(
				CodeGlobalsOutOfRange,
				path,
				fmt.Sprintf("globals var %q value %v is not finite", name, value),
			),
		}
	}

	if spec.hasMin && value < spec.min {
		return []lint.Diagnostic{
			newDiagnostic(
				CodeGlobalsOutOfRange,
				path,
				fmt.Sprintf(
					"globals var %q value %v is less than %v",
					name,
					value,
					spec.min,
				),
			),
		}
	}

	if spec.hasMax && value > spec.max {
		return []lint.Diagnostic{
			newDiagnostic(
				CodeGlobalsOutOfRange,
				path,
				fmt.Sprintf(
					"globals var %q value %v is greater than %v",
					name,
					value,
					spec.max,
				),
			),
		}
	}

	return nil
}

// analyzeEconomyCoreFile checks duplicate default names in economycore.
func analyzeEconomyCoreFile(path string, file *EconomyCoreFile) []lint.Diagnostic {
	if file == nil || file.Defaults == nil || len(file.Defaults.Defaults) == 0 {
		return nil
	}

	seen := make(map[string]struct{}, len(file.Defaults.Defaults))
	parsed := make(map[string]float64, len(file.Defaults.Defaults))
	diagnostics := make([]lint.Diagnostic, 0, 8)

	for index := range file.Defaults.Defaults {
		name := file.Defaults.Defaults[index].Name
		value := file.Defaults.Defaults[index].Value
		nameKey := strings.ToLower(strings.TrimSpace(name))

		if nameKey == "" {
			continue
		}

		if _, boolLike := economyCoreBoolDefaults[nameKey]; boolLike &&
			!isBoolToken(value) {
			diagnostics = append(diagnostics, newDiagnostic(
				CodeEconomyCoreDefaultInvalidBool,
				path,
				fmt.Sprintf(
					"cfgeconomycore default %q has invalid bool value %q",
					name,
					value,
				),
			))
		}

		if _, exists := seen[nameKey]; exists {
			diagnostics = append(diagnostics, newDiagnostic(
				CodeEconomyCoreDuplicateDefaultName,
				path,
				fmt.Sprintf(
					"cfgeconomycore duplicate default name %q",
					name,
				),
			))

			continue
		}

		seen[nameKey] = struct{}{}

		number, ok := parseEconomyCoreNumericDefault(nameKey, value)
		if !ok {
			continue
		}

		parsed[nameKey] = number
		diagnostics = append(
			diagnostics,
			checkEconomyCoreDefaultRange(path, nameKey, number)...,
		)
	}

	diagnostics = append(diagnostics, checkEconomyCoreDefaultWindow(path, parsed)...)

	return diagnostics
}

// parseEconomyCoreNumericDefault parses known numeric defaults as float64.
func parseEconomyCoreNumericDefault(nameKey string, value string) (float64, bool) {
	switch nameKey {
	case economyCoreDefaultBackupPeriod,
		economyCoreDefaultBackupCount,
		economyCoreDefaultWorldSegments,
		economyCoreDefaultDynRadius,
		economyCoreDefaultDynSMin,
		economyCoreDefaultDynSMax,
		economyCoreDefaultDynDMin,
		economyCoreDefaultDynDMax:
	default:
		return 0, false
	}

	parsed, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil {
		return 0, false
	}

	return parsed, true
}

// checkEconomyCoreDefaultRange validates one numeric default against baseline.
func checkEconomyCoreDefaultRange(
	path string,
	nameKey string,
	value float64,
) []lint.Diagnostic {
	if !isFiniteFloat64(value) {
		return []lint.Diagnostic{
			newDiagnostic(
				CodeEconomyCoreDefaultOutOfRange,
				path,
				fmt.Sprintf("%s=%v must be finite", nameKey, value),
			),
		}
	}

	switch nameKey {
	case economyCoreDefaultBackupPeriod:
		if value < 15 {
			return []lint.Diagnostic{
				newDiagnostic(
					CodeEconomyCoreDefaultOutOfRange,
					path,
					fmt.Sprintf("%s=%v must be >= 15", nameKey, value),
				),
			}
		}

	case economyCoreDefaultBackupCount, economyCoreDefaultWorldSegments:
		if value < 1 {
			return []lint.Diagnostic{
				newDiagnostic(
					CodeEconomyCoreDefaultOutOfRange,
					path,
					fmt.Sprintf("%s=%v must be >= 1", nameKey, value),
				),
			}
		}

	case economyCoreDefaultDynRadius:
		if value < 0 {
			return []lint.Diagnostic{
				newDiagnostic(
					CodeEconomyCoreDefaultOutOfRange,
					path,
					fmt.Sprintf("%s=%v must be >= 0", nameKey, value),
				),
			}
		}
	}

	return nil
}

// checkEconomyCoreDefaultWindow validates paired min/max defaults.
func checkEconomyCoreDefaultWindow(
	path string,
	parsed map[string]float64,
) []lint.Diagnostic {
	diagnostics := make([]lint.Diagnostic, 0, 2)

	if minValue, okMin := parsed[economyCoreDefaultDynSMin]; okMin {
		if maxValue, okMax := parsed[economyCoreDefaultDynSMax]; okMax && minValue > maxValue {
			diagnostics = append(diagnostics, newDiagnostic(
				CodeEconomyCoreDefaultOutOfRange,
				path,
				fmt.Sprintf(
					"%s=%v must be <= %s=%v",
					economyCoreDefaultDynSMin,
					minValue,
					economyCoreDefaultDynSMax,
					maxValue,
				),
			))
		}
	}

	if minValue, okMin := parsed[economyCoreDefaultDynDMin]; okMin {
		if maxValue, okMax := parsed[economyCoreDefaultDynDMax]; okMax && minValue > maxValue {
			diagnostics = append(diagnostics, newDiagnostic(
				CodeEconomyCoreDefaultOutOfRange,
				path,
				fmt.Sprintf(
					"%s=%v must be <= %s=%v",
					economyCoreDefaultDynDMin,
					minValue,
					economyCoreDefaultDynDMax,
					maxValue,
				),
			))
		}
	}

	return diagnostics
}

// analyzeEconomyFile checks required sections and canonical 0/1 section flags.
func analyzeEconomyFile(path string, file *EconomyFile) []lint.Diagnostic {
	if file == nil {
		return nil
	}

	sections := []struct {
		name string          // name stores XML section tag.
		item *EconomySection // item stores one economy section payload.
	}{
		{name: "dynamic", item: file.Dynamic},
		{name: "animals", item: file.Animals},
		{name: "zombies", item: file.Zombies},
		{name: "vehicles", item: file.Vehicles},
		{name: "randoms", item: file.Randoms},
		{name: "custom", item: file.Custom},
		{name: "building", item: file.Building},
		{name: "player", item: file.Player},
	}

	diagnostics := make([]lint.Diagnostic, 0, 8)

	for index := range sections {
		section := sections[index]
		if section.item == nil {
			diagnostics = append(diagnostics, newDiagnostic(
				CodeEconomyIncompleteSection,
				path,
				fmt.Sprintf("economy section <%s> is missing", section.name),
			))

			continue
		}

		diagnostics = append(
			diagnostics,
			checkEconomySectionFlags(path, section.name, section.item)...,
		)
	}

	return diagnostics
}

// checkEconomySectionFlags validates canonical section attrs for one section.
func checkEconomySectionFlags(
	path string,
	sectionName string,
	section *EconomySection,
) []lint.Diagnostic {
	if section == nil {
		return nil
	}

	flags := []struct {
		name  string // name stores XML attribute token.
		value *int   // value stores parsed numeric flag value.
	}{
		{name: "init", value: section.Init},
		{name: "load", value: section.Load},
		{name: "respawn", value: section.Respawn},
		{name: "save", value: section.Save},
	}

	diagnostics := make([]lint.Diagnostic, 0, 4)

	for index := range flags {
		item := flags[index]
		if item.value == nil {
			diagnostics = append(diagnostics, newDiagnostic(
				CodeEconomyIncompleteSection,
				path,
				fmt.Sprintf(
					"economy section <%s> is missing @%s",
					sectionName,
					item.name,
				),
			))

			continue
		}

		if *item.value == 0 || *item.value == 1 {
			continue
		}

		diagnostics = append(diagnostics, newDiagnostic(
			CodeEconomyIncompleteSection,
			path,
			fmt.Sprintf(
				"economy section <%s> has non-canonical @%s=%d",
				sectionName,
				item.name,
				*item.value,
			),
		))
	}

	return diagnostics
}

// checkRequiredAttributes validates XML document shape and required attributes.
func checkRequiredAttributes(path string, kind Kind, data []byte) ([]lint.Diagnostic, error) {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	diagnostics := make([]lint.Diagnostic, 0, 4)
	rootCount := 0
	depth := 0

	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}

		if err != nil {
			return diagnostics, err
		}

		switch element := token.(type) {
		case xml.StartElement:
			if depth == 0 {
				rootCount++
				if rootCount > 1 {
					return diagnostics, ErrXMLMultipleRootElements
				}
			}

			depth++

			required := requiredAttrsForElement(kind, strings.ToLower(element.Name.Local))
			if len(required) == 0 {
				continue
			}

			attributes := make(map[string]string, len(element.Attr))
			for index := range element.Attr {
				attributes[strings.ToLower(element.Attr[index].Name.Local)] = strings.TrimSpace(
					element.Attr[index].Value,
				)
			}

			for index := range required {
				value, exists := attributes[required[index]]
				if !exists {
					diagnostics = append(diagnostics, newDiagnostic(
						CodeValidateMissingRequiredAttr,
						path,
						fmt.Sprintf(
							"<%s> is missing required attribute @%s",
							element.Name.Local,
							required[index],
						),
					))

					continue
				}

				if value == "" {
					diagnostics = append(diagnostics, newDiagnostic(
						CodeValidateEmptyRequiredAttr,
						path,
						fmt.Sprintf(
							"<%s> has empty required attribute @%s",
							element.Name.Local,
							required[index],
						),
					))
				}
			}

		case xml.EndElement:
			depth--

		case xml.CharData:
			if depth == 0 && strings.TrimSpace(string(element)) != "" {
				return diagnostics, ErrXMLTextOutsideRoot
			}
		}
	}

	if rootCount != 1 {
		return diagnostics, ErrXMLRootCount
	}

	return diagnostics, nil
}

// requiredAttrsForElement returns required attributes for one kind/element.
func requiredAttrsForElement(kind Kind, element string) []string {
	switch kind {
	case KindTypes:
		if element == "type" {
			return []string{"name"}
		}

	case KindEvents:
		if element == "event" {
			return []string{"name"}
		}

	case KindGlobals:
		if element == "var" {
			return []string{"name", "type", "value"}
		}

	case KindSpawnableTypes:
		if element == "type" || element == "item" {
			return []string{"name"}
		}

	case KindRandomPresets:
		if element == "cargo" || element == "attachments" || element == "item" {
			return []string{"name"}
		}

	case KindEconomyCore:
		if element == "default" {
			return []string{"name", "value"}
		}

		if element == "file" {
			return []string{"name", "type"}
		}
	}

	return nil
}

// checkTypeFlag validates one `<flags />` value in types.xml.
func checkTypeFlag(
	path string,
	typeName string,
	flagName string,
	value *int,
) []lint.Diagnostic {
	if value == nil || isCanonicalBool(*value) {
		return nil
	}

	return []lint.Diagnostic{
		newDiagnostic(
			CodeValidateInvalidBool,
			path,
			fmt.Sprintf(
				"type %q has invalid bool flags.%s=%d",
				typeName,
				flagName,
				*value,
			),
		),
	}
}

// isTypeFlagsIncomplete reports whether at least one flags attr is missing.
func isTypeFlagsIncomplete(flags *TypeFlags) bool {
	if flags == nil {
		return false
	}

	return flags.CountInCargo == nil ||
		flags.CountInHoarder == nil ||
		flags.CountInMap == nil ||
		flags.CountInPlayer == nil ||
		flags.Crafted == nil ||
		flags.Deloot == nil
}

// checkSpawnableDuplicateItems finds duplicated item names in one child list.
func checkSpawnableDuplicateItems(
	path string,
	typeName string,
	branch string,
	items []SpawnableItem,
) []lint.Diagnostic {
	seen := make(map[string]struct{}, len(items))
	diagnostics := make([]lint.Diagnostic, 0, 2)

	for index := range items {
		nameKey := lintEntityName(items[index].Name)
		if nameKey == "" {
			continue
		}

		if _, exists := seen[nameKey]; exists {
			diagnostics = append(diagnostics, newDiagnostic(
				CodeSpawnableDuplicateChild,
				path,
				fmt.Sprintf(
					"type %q has duplicate %s item %q",
					typeName,
					branch,
					items[index].Name,
				),
			))

			continue
		}

		seen[nameKey] = struct{}{}
	}

	return diagnostics
}

// isBoolToken reports whether value is canonical bool string token.
func isBoolToken(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "0", "1", "true", "false":
		return true

	default:
		return false
	}
}

// isXMLKind reports whether one CE kind is XML-based.
func isXMLKind(kind Kind) bool {
	switch kind {
	case
		KindTypes,
		KindEvents,
		KindEconomy,
		KindGlobals,
		KindMessages,
		KindSpawnableTypes,
		KindRandomPresets,
		KindEconomyCore,
		KindEnvironment,
		KindEventSpawns,
		KindEventGroups,
		KindPlayerSpawnPoints,
		KindWeather,
		KindLimitsDefinition,
		KindLimitsDefinitionUser,
		KindIgnoreList,
		KindTerritories,
		KindCEProjectConfig,
		KindMapGroupProto,
		KindMapClusterProto,
		KindMapGroupPos,
		KindMapGroupDirt,
		KindMapGroupCluster:
		return true

	default:
		return false
	}
}

// isJSONKind reports whether one CE kind is JSON-based.
func isJSONKind(kind Kind) bool {
	switch kind {
	case
		KindUndergroundTriggers,
		KindEffectArea,
		KindGameplay,
		KindBunkerBroadcast,
		KindExternalLocks,
		KindGameplayGearPresets,
		KindObjectSpawner,
		KindPlayerRestrictedArea:
		return true

	default:
		return false
	}
}

// fileExt extracts file extension from path in lower-level helper style.
func fileExt(path string) string {
	for index := len(path) - 1; index >= 0; index-- {
		char := path[index]
		if char == '.' {
			return path[index:]
		}

		if char == '\\' || char == '/' {
			break
		}
	}

	return ""
}

// isValidQuantityValue reports whether quantity value is -1 sentinel or 0..100.
func isValidQuantityValue(value int) bool {
	return value == -1 || (value >= 0 && value <= 100)
}

// isCanonicalBool reports whether value is canonical numeric boolean.
func isCanonicalBool(value int) bool {
	return value == 0 || value == 1
}

// isFiniteFloat64 reports whether value is neither NaN nor infinite.
func isFiniteFloat64(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

// newDiagnostic builds one shared lint diagnostic for dzce code token.
func newDiagnostic(code lint.Code, path string, message string) lint.Diagnostic {
	diagnostic := lint.Diagnostic{
		Code:    lint.ApplyCodePrefix("DZCE", code),
		Path:    path,
		Message: strings.TrimSpace(message),
	}
	if spec, ok := DiagnosticByCode(code); ok {
		diagnostic.Severity = spec.Severity
	}

	return diagnostic
}

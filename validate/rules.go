// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package validate

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/woozymasta/dzce/diagnostic"
	"github.com/woozymasta/dzce/internal/limits"
	"github.com/woozymasta/dzce/internal/xmlindex"
	"github.com/woozymasta/dzce/model"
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

// globalsRangeSpec stores baseline range constraints for one globals key.
type globalsRangeSpec struct {
	min    float64 // min stores minimum accepted value.
	max    float64 // max stores maximum accepted value.
	hasMin bool    // hasMin reports whether minimum bound is enabled.
	hasMax bool    // hasMax reports whether maximum bound is enabled.
}

// analyzeDecodedValue applies the existing kind-specific CE checks.
func analyzeDecodedValue(root xmlindex.Element, path string, value any) []diagnostic.Finding {
	diagnostics := make([]diagnostic.Finding, 0, 16)

	switch typed := value.(type) {
	case *model.TypesFile:
		diagnostics = append(diagnostics, analyzeTypesFile(root, path, typed)...)

	case *model.EventsFile:
		diagnostics = append(diagnostics, analyzeEventsFile(root, path, typed)...)

	case *model.MessagesFile:
		diagnostics = append(diagnostics, analyzeMessagesFile(root, path, typed)...)

	case *model.GlobalsFile:
		diagnostics = append(diagnostics, analyzeGlobalsFile(root, path, typed)...)

	case *model.EconomyCoreFile:
		diagnostics = append(diagnostics, analyzeEconomyCoreFile(root, path, typed)...)
		diagnostics = append(diagnostics, analyzeEconomyCoreEnums(root, path, typed)...)

	case *model.EconomyFile:
		diagnostics = append(diagnostics, analyzeEconomyFile(root, path, typed)...)

	case *model.SpawnableTypesFile:
		diagnostics = append(diagnostics, analyzeSpawnableTypesFile(root, path, typed)...)

	case *model.RandomPresetsFile:
		diagnostics = append(diagnostics, analyzeRandomPresetsFile(root, path, typed)...)

	default:
		return diagnostics
	}

	return diagnostics
}

// analyzeTypesFile runs types.xml semantic checks.
func analyzeTypesFile(root xmlindex.Element, path string, file *model.TypesFile) []diagnostic.Finding {
	if file == nil {
		return nil
	}

	seen := make(map[string]struct{}, len(file.Types))
	diagnostics := make([]diagnostic.Finding, 0, 16)

	for index, row := range root.Records("type", len(file.Types)) {
		item := file.Types[index]
		nameKey := limits.EntityName(item.Name)

		if nameKey != "" {
			if _, exists := seen[nameKey]; exists {
				diagnostics = append(diagnostics, row.Diagnostic(
					"@name",
					diagnostic.TypesDuplicateName,
					path,
					fmt.Sprintf("types.xml has duplicate type name %q", item.Name),
				))
			} else {
				seen[nameKey] = struct{}{}
			}
		}

		if item.Nominal != nil && *item.Nominal < 0 {
			diagnostics = append(diagnostics, row.Diagnostic(
				"nominal",
				diagnostic.TypesNominalNegative,
				path,
				fmt.Sprintf("type %q has negative nominal=%d", item.Name, *item.Nominal),
			))
		}

		if item.Min != nil && *item.Min < 0 {
			diagnostics = append(diagnostics, row.Diagnostic(
				"min",
				diagnostic.ValidateInvalidIntRange,
				path,
				fmt.Sprintf("type %q has min=%d outside expected range", item.Name, *item.Min),
			))
		}

		for _, conflict := range limits.Type(&item) {
			diagnostics = append(diagnostics, row.Diagnostic(conflict.Field, conflict.Code, path, conflict.Message))
		}

		if item.Flags != nil {
			if isTypeFlagsIncomplete(item.Flags) {
				diagnostics = append(diagnostics, row.Diagnostic(
					"flags",
					diagnostic.TypesFlagsIncomplete,
					path,
					fmt.Sprintf("type %q has incomplete flags block", item.Name),
				))
			}

			diagnostics = append(
				diagnostics,
				checkTypeFlag(row, path, item.Name, "count_in_cargo", item.Flags.CountInCargo)...,
			)
			diagnostics = append(
				diagnostics,
				checkTypeFlag(row, path, item.Name, "count_in_hoarder", item.Flags.CountInHoarder)...,
			)
			diagnostics = append(
				diagnostics,
				checkTypeFlag(row, path, item.Name, "count_in_map", item.Flags.CountInMap)...,
			)
			diagnostics = append(
				diagnostics,
				checkTypeFlag(row, path, item.Name, "count_in_player", item.Flags.CountInPlayer)...,
			)
			diagnostics = append(
				diagnostics,
				checkTypeFlag(row, path, item.Name, "crafted", item.Flags.Crafted)...,
			)
			diagnostics = append(
				diagnostics,
				checkTypeFlag(row, path, item.Name, "deloot", item.Flags.Deloot)...,
			)
		}

		diagnostics = append(
			diagnostics,
			checkTypeQuantity(row, path, item.Name, item.QuantityMin, item.QuantityMax)...,
		)
	}

	return diagnostics
}

// checkTypeQuantity validates quantmin/quantmax constraints.
func checkTypeQuantity(
	r xmlindex.Element,
	path string,
	typeName string,
	quantityMin *int,
	quantityMax *int,
) []diagnostic.Finding {
	var diagnostics []diagnostic.Finding

	if quantityMin != nil && !isValidQuantityValue(*quantityMin) {
		diagnostics = append(diagnostics, r.Diagnostic(
			"quantmin", diagnostic.TypesQuantityRange, path,
			fmt.Sprintf("type %q has invalid quantmin=%d", typeName, *quantityMin),
		))
	}

	if quantityMax != nil && !isValidQuantityValue(*quantityMax) {
		diagnostics = append(diagnostics, r.Diagnostic(
			"quantmax", diagnostic.TypesQuantityRange, path,
			fmt.Sprintf("type %q has invalid quantmax=%d", typeName, *quantityMax),
		))
	}

	return diagnostics
}

// analyzeEventsFile runs events.xml semantic checks.
func analyzeEventsFile(root xmlindex.Element, path string, file *model.EventsFile) []diagnostic.Finding {
	if file == nil {
		return nil
	}

	seen := make(map[string]struct{}, len(file.Events))
	diagnostics := make([]diagnostic.Finding, 0, 16)

	for index, row := range root.Records("event", len(file.Events)) {
		item := file.Events[index]
		nameKey := limits.EntityName(item.Name)

		if nameKey != "" {
			if _, exists := seen[nameKey]; exists {
				diagnostics = append(diagnostics, row.Diagnostic(
					"@name", diagnostic.EventsDuplicateName, path,
					fmt.Sprintf("events.xml has duplicate event name %q", item.Name),
				))
			} else {
				seen[nameKey] = struct{}{}
			}
		}

		if item.Active != nil && !isCanonicalBool(*item.Active) {
			diagnostics = append(diagnostics, row.Diagnostic(
				"active", diagnostic.EventsFlagNonCanonical, path,
				fmt.Sprintf("event %q has non-canonical active=%d", item.Name, *item.Active),
			))
		}

		if item.Flags != nil {
			diagnostics = append(
				diagnostics,
				checkEventFlag(row, path, item.Name, "deletable", item.Flags.Deletable)...,
			)
			diagnostics = append(
				diagnostics,
				checkEventFlag(row, path, item.Name, "init_random", item.Flags.InitRandom)...,
			)
			diagnostics = append(
				diagnostics,
				checkEventFlag(row, path, item.Name, "remove_damaged", item.Flags.RemoveDamaged)...,
			)
		}

		if item.Position != nil {
			value := strings.ToLower(strings.TrimSpace(*item.Position))
			if value != "" {
				if _, ok := eventsPositionValues[value]; !ok {
					diagnostics = append(diagnostics, row.Diagnostic(
						"position", diagnostic.EventsUnknownPosition, path,
						fmt.Sprintf("event %q has unknown position=%q", item.Name, *item.Position),
					))
				}
			}
		}

		if item.Limit != nil {
			value := strings.ToLower(strings.TrimSpace(*item.Limit))
			if value != "" {
				if _, ok := eventsLimitValues[value]; !ok {
					diagnostics = append(diagnostics, row.Diagnostic(
						"limit", diagnostic.EventsUnknownLimit, path,
						fmt.Sprintf("event %q has unknown limit=%q", item.Name, *item.Limit),
					))
				}
			}
		}

		for _, conflict := range limits.Event(&item) {
			diagnostics = append(diagnostics, row.Diagnostic(conflict.Field, conflict.Code, path, conflict.Message))
		}
	}

	return diagnostics
}

// checkEventFlag validates one event flags integer value.
func checkEventFlag(
	r xmlindex.Element,
	path string,
	eventName string,
	flagName string,
	value *int,
) []diagnostic.Finding {
	if value == nil || isCanonicalBool(*value) {
		return nil
	}

	return []diagnostic.Finding{
		r.Diagnostic(
			"flags/@"+flagName, diagnostic.EventsFlagNonCanonical, path,
			fmt.Sprintf(
				"event %q has non-canonical flags.%s=%d",
				eventName, flagName, *value,
			),
		),
	}
}

// analyzeGlobalsFile runs globals.xml semantic checks.
func analyzeGlobalsFile(root xmlindex.Element, path string, file *model.GlobalsFile) []diagnostic.Finding {
	if file == nil {
		return nil
	}

	diagnostics := make([]diagnostic.Finding, 0, 16)

	for index, row := range root.Records("var", len(file.Vars)) {
		item := file.Vars[index]
		nameKey := strings.ToLower(strings.TrimSpace(item.Name))
		rawValue := strings.TrimSpace(item.Value)

		switch item.Type {
		case model.VariableTypeInt:
			parsed, err := strconv.Atoi(rawValue)
			if err != nil {
				diagnostics = append(diagnostics, row.Diagnostic(
					"@value", diagnostic.GlobalsValueTypeMismatch, path,
					fmt.Sprintf(
						"globals var %q has type=0 but value %q is not int",
						item.Name, item.Value,
					),
				))

				continue
			}

			diagnostics = append(
				diagnostics,
				checkGlobalsRange(row, path, item.Name, nameKey, float64(parsed))...,
			)

		case model.VariableTypeFloat:
			parsed, err := strconv.ParseFloat(rawValue, 64)
			if err != nil || !isFiniteFloat64(parsed) {
				diagnostics = append(diagnostics, row.Diagnostic(
					"@value", diagnostic.GlobalsValueTypeMismatch, path,
					fmt.Sprintf(
						"globals var %q has type=1 but value %q is not a finite float",
						item.Name, item.Value,
					),
				))

				continue
			}

			diagnostics = append(
				diagnostics,
				checkGlobalsRange(row, path, item.Name, nameKey, parsed)...,
			)

		case model.VariableTypeString:
			continue

		default:
			diagnostics = append(diagnostics, row.Diagnostic(
				"@type", diagnostic.GlobalsInvalidTypeTag, path,
				fmt.Sprintf(
					"globals var %q has unsupported type=%d",
					item.Name, item.Type,
				),
			))
		}
	}

	return diagnostics
}

// analyzeSpawnableTypesFile runs cfgspawnabletypes.xml semantic checks.
func analyzeSpawnableTypesFile(
	root xmlindex.Element,
	path string,
	file *model.SpawnableTypesFile,
) []diagnostic.Finding {
	if file == nil {
		return nil
	}

	diagnostics := make([]diagnostic.Finding, 0, 16)

	for index, row := range root.Records("type", len(file.Types)) {
		item := file.Types[index]

		if item.Damage != nil {
			owner := fmt.Sprintf("type %q", item.Name)
			diagnostics = append(diagnostics, checkSpawnableDamage(row, path, owner, item.Damage)...)
		}

		for cargoIndex, branch := range row.Records("cargo", len(item.Cargo)) {
			if item.Cargo[cargoIndex].Chance != nil {
				diagnostics = append(diagnostics, checkSpawnableChance(
					branch, path, item.Name, "cargo", *item.Cargo[cargoIndex].Chance,
				)...)
			}

			diagnostics = append(
				diagnostics,
				checkSpawnableDuplicateItems(
					branch, path, item.Name, "cargo", item.Cargo[cargoIndex].Items,
				)...,
			)
			diagnostics = append(
				diagnostics,
				checkSpawnableItemChances(
					branch, path, item.Name, "cargo", item.Cargo[cargoIndex].Items,
				)...,
			)
			diagnostics = append(diagnostics, checkNestedSpawnableItems(
				branch, path, item.Name, item.Cargo[cargoIndex].Items,
			)...)
		}

		for attachmentIndex, branch := range row.Records("attachments", len(item.Attachments)) {
			if item.Attachments[attachmentIndex].Chance != nil {
				diagnostics = append(diagnostics, checkSpawnableChance(
					branch, path, item.Name, "attachments", *item.Attachments[attachmentIndex].Chance,
				)...)
			}

			diagnostics = append(
				diagnostics,
				checkSpawnableDuplicateItems(
					branch, path, item.Name, "attachments", item.Attachments[attachmentIndex].Items,
				)...,
			)

			diagnostics = append(
				diagnostics,
				checkSpawnableItemChances(
					branch, path, item.Name, "attachments", item.Attachments[attachmentIndex].Items,
				)...,
			)
			diagnostics = append(diagnostics, checkNestedSpawnableItems(
				branch, path, item.Name, item.Attachments[attachmentIndex].Items,
			)...)
		}
	}

	return diagnostics
}

// analyzeRandomPresetsFile runs cfgrandompresets.xml semantic checks.
func analyzeRandomPresetsFile(root xmlindex.Element, path string, file *model.RandomPresetsFile) []diagnostic.Finding {
	if file == nil {
		return nil
	}

	diagnostics := make([]diagnostic.Finding, 0, 8)
	diagnostics = append(
		diagnostics,
		checkRandomPresetGroup(root, path, "cargo", file.Cargo)...,
	)
	diagnostics = append(
		diagnostics,
		checkRandomPresetGroup(root, path, "attachments", file.Attachments)...,
	)

	return diagnostics
}

// checkRandomPresetGroup validates one random preset group.
func checkRandomPresetGroup(
	root xmlindex.Element,
	path string,
	group string,
	presets []model.RandomPreset,
) []diagnostic.Finding {
	seen := make(map[string]struct{}, len(presets))
	diagnostics := make([]diagnostic.Finding, 0, 4)

	for index, row := range root.Records(group, len(presets)) {
		preset := &presets[index]
		nameKey := strings.ToLower(strings.TrimSpace(preset.Name))

		if nameKey != "" {
			if _, exists := seen[nameKey]; exists {
				diagnostics = append(diagnostics, row.Diagnostic(
					"@name", diagnostic.RandomPresetsDuplicateName, path,
					fmt.Sprintf("randompresets %s has duplicate preset name %q", group, preset.Name),
				))
			} else {
				seen[nameKey] = struct{}{}
			}
		}

		if preset.Chance != nil &&
			(!isFiniteFloat64(*preset.Chance) || *preset.Chance < 0 || *preset.Chance > 1) {
			diagnostics = append(diagnostics, row.Diagnostic(
				"@chance", diagnostic.SpawnableChanceRange, path,
				fmt.Sprintf(
					"randompresets %s preset %q chance=%v outside finite range 0..1",
					group, preset.Name, *preset.Chance,
				),
			))
		}

		if len(preset.Items) == 0 {
			diagnostics = append(diagnostics, row.Diagnostic(
				"", diagnostic.RandomPresetsEmptyItems, path,
				fmt.Sprintf("randompresets %s preset %q has no items", group, preset.Name),
			))
		}

		diagnostics = append(diagnostics, checkRandomPresetItems(
			row, path, group, preset.Name, preset.Items,
		)...)
	}

	return diagnostics
}

// checkSpawnableDamage validates the supplied bounds for a type or item candidate.
func checkSpawnableDamage(r xmlindex.Element, path, owner string, value *model.SpawnableMinMax) []diagnostic.Finding {
	var diagnostics []diagnostic.Finding

	if value.Min != nil &&
		(!isFiniteFloat64(*value.Min) || *value.Min < 0 || *value.Min > 1) {
		diagnostics = append(diagnostics, r.Diagnostic(
			"damage/@min", diagnostic.SpawnableDamageRange, path,
			fmt.Sprintf("%s has damage.min=%v outside 0..1", owner, *value.Min),
		))
	}

	if value.Max != nil &&
		(!isFiniteFloat64(*value.Max) || *value.Max < 0 || *value.Max > 1) {
		diagnostics = append(diagnostics, r.Diagnostic(
			"damage/@max", diagnostic.SpawnableDamageRange, path,
			fmt.Sprintf("%s has damage.max=%v outside 0..1", owner, *value.Max),
		))
	}

	if value.Min != nil && value.Max != nil && *value.Min > *value.Max {
		diagnostics = append(diagnostics, r.Diagnostic(
			"damage/@min", diagnostic.SpawnableDamageRange, path,
			fmt.Sprintf("%s has damage.min=%v greater than damage.max=%v", owner, *value.Min, *value.Max),
		))
	}

	return diagnostics
}

// checkSpawnableChance validates a cargo or attachment group probability.
func checkSpawnableChance(
	r xmlindex.Element,
	path string,
	typeName string,
	field string,
	value float64,
) []diagnostic.Finding {
	if isFiniteFloat64(value) && value >= 0 && value <= 1 {
		return nil
	}

	return []diagnostic.Finding{
		r.Diagnostic(
			"@chance", diagnostic.SpawnableChanceRange, path,
			fmt.Sprintf(
				"type %q has %s group chance=%v outside finite range 0..1",
				typeName, field, value,
			),
		),
	}
}

// checkSpawnableItemChances validates candidate probabilities or percentage weights.
func checkSpawnableItemChances(
	r xmlindex.Element,
	path string,
	typeName string,
	group string,
	items []model.SpawnableItem,
) []diagnostic.Finding {
	diagnostics := make([]diagnostic.Finding, 0, 2)
	percentWeights := false
	allChancesPresent := true
	invalidValue := false

	for index, row := range r.Records("item", len(items)) {
		chance := items[index].Chance
		if chance == nil {
			allChancesPresent = false

			continue
		}

		value := *chance
		if !isFiniteFloat64(value) || value < 0 {
			diagnostics = append(diagnostics, row.Diagnostic(
				"@chance", diagnostic.SpawnableChanceRange, path,
				fmt.Sprintf(
					"type %q has %s item %q chance=%v outside finite non-negative range",
					typeName, group, items[index].Name, value,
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

	for index, row := range r.Records("item", len(items)) {
		chance := items[index].Chance
		if chance == nil {
			continue
		}

		sum += *chance
		if *chance > 1 {
			weightCount++
		} else if *chance > 0 && *chance < 1 {
			fractionalCount++
		}

		if *chance <= 100 {
			continue
		}

		diagnostics = append(diagnostics, row.Diagnostic(
			"@chance", diagnostic.SpawnableChanceRange, path,
			fmt.Sprintf(
				"type %q has %s item %q weight=%v outside range 0..100",
				typeName, group, items[index].Name, *chance,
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
		diagnostics = append(diagnostics, r.Diagnostic(
			"", diagnostic.SpawnableChanceRange, path,
			fmt.Sprintf(
				"type %q has %s item chance weights summing to %v, want 100",
				typeName, group, sum,
			),
		))

		return diagnostics
	}

	// A group totaling 100 can still mix probability and percentage scales.
	// Ignore zero and exact-one values because they do not identify a scale.
	// TODO: This majority check is a heuristic; tiny percentage weights may be valid.
	if fractionalCount > weightCount {
		diagnostics = append(diagnostics, r.Diagnostic(
			"", diagnostic.SpawnableChanceRange, path,
			fmt.Sprintf(
				"type %q has %s item chances mixing probabilities and percentage weights",
				typeName, group,
			),
		))
	}

	return diagnostics
}

// checkGlobalsRange validates one parsed globals value against baseline range.
func checkGlobalsRange(
	r xmlindex.Element,
	path string,
	name string,
	nameKey string,
	value float64,
) []diagnostic.Finding {
	spec, ok := globalsRangeBaseline[nameKey]
	if !ok {
		return nil
	}

	if !isFiniteFloat64(value) {
		return []diagnostic.Finding{
			r.Diagnostic(
				"@value", diagnostic.GlobalsOutOfRange, path,
				fmt.Sprintf("globals var %q value %v is not finite", name, value),
			),
		}
	}

	if spec.hasMin && value < spec.min {
		return []diagnostic.Finding{
			r.Diagnostic(
				"@value", diagnostic.GlobalsOutOfRange, path,
				fmt.Sprintf("globals var %q value %v is less than %v", name, value, spec.min),
			),
		}
	}

	if spec.hasMax && value > spec.max {
		return []diagnostic.Finding{
			r.Diagnostic(
				"@value", diagnostic.GlobalsOutOfRange, path,
				fmt.Sprintf("globals var %q value %v is greater than %v", name, value, spec.max),
			),
		}
	}

	return nil
}

// analyzeEconomyCoreFile checks duplicate default names in economycore.
func analyzeEconomyCoreFile(root xmlindex.Element, path string, file *model.EconomyCoreFile) []diagnostic.Finding {
	if file == nil || file.Defaults == nil || len(file.Defaults.Defaults) == 0 {
		return nil
	}

	seen := make(map[string]struct{}, len(file.Defaults.Defaults))
	parsed := make(map[string]float64, len(file.Defaults.Defaults))
	sources := make(map[string]xmlindex.Element)
	diagnostics := make([]diagnostic.Finding, 0, 8)

	for index, row := range root.Records("defaults/default", len(file.Defaults.Defaults)) {
		name := file.Defaults.Defaults[index].Name
		value := file.Defaults.Defaults[index].Value
		nameKey := strings.ToLower(strings.TrimSpace(name))

		if nameKey == "" {
			continue
		}

		if _, boolLike := economyCoreBoolDefaults[nameKey]; boolLike &&
			!isBoolToken(value) {
			diagnostics = append(diagnostics, row.Diagnostic(
				"@value", diagnostic.EconomyCoreDefaultInvalidBool, path,
				fmt.Sprintf("cfgeconomycore default %q has invalid bool value %q", name, value),
			))
		}

		if _, exists := seen[nameKey]; exists {
			diagnostics = append(diagnostics, row.Diagnostic(
				"@name", diagnostic.EconomyCoreDuplicateDefaultName, path,
				fmt.Sprintf("cfgeconomycore duplicate default name %q", name),
			))

			continue
		}

		seen[nameKey] = struct{}{}

		if !isEconomyCoreNumericDefault(nameKey) || strings.TrimSpace(value) == "" {
			continue
		}

		number, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
		if err != nil || !isFiniteFloat64(number) {
			diagnostics = append(diagnostics, row.Diagnostic(
				"@value", diagnostic.EconomyCoreDefaultOutOfRange, path,
				fmt.Sprintf("%s=%q must be a finite number", nameKey, value),
			))

			continue
		}

		parsed[nameKey] = number
		sources[nameKey] = row
		diagnostics = append(
			diagnostics,
			checkEconomyCoreDefaultRange(row, path, nameKey, number)...,
		)
	}

	window := checkEconomyCoreDefaultWindow(path, parsed, sources)

	diagnostics = append(diagnostics, window...)

	return diagnostics
}

// isEconomyCoreNumericDefault leaves unknown and mod-defined defaults untyped.
func isEconomyCoreNumericDefault(nameKey string) bool {
	switch nameKey {
	case economyCoreDefaultBackupPeriod,
		economyCoreDefaultBackupCount,
		economyCoreDefaultWorldSegments,
		economyCoreDefaultDynRadius,
		economyCoreDefaultDynSMin,
		economyCoreDefaultDynSMax,
		economyCoreDefaultDynDMin,
		economyCoreDefaultDynDMax:
		return true

	default:
		return false
	}
}

// checkEconomyCoreDefaultRange validates one numeric default against baseline.
func checkEconomyCoreDefaultRange(
	r xmlindex.Element,
	path string,
	nameKey string,
	value float64,
) []diagnostic.Finding {
	switch nameKey {
	case economyCoreDefaultBackupPeriod:
		if value < 15 {
			return []diagnostic.Finding{
				r.Diagnostic(
					"@value", diagnostic.EconomyCoreDefaultOutOfRange, path,
					fmt.Sprintf("%s=%v must be >= 15", nameKey, value),
				),
			}
		}

	case economyCoreDefaultBackupCount, economyCoreDefaultWorldSegments:
		if value < 1 {
			return []diagnostic.Finding{
				r.Diagnostic(
					"@value", diagnostic.EconomyCoreDefaultOutOfRange, path,
					fmt.Sprintf("%s=%v must be >= 1", nameKey, value),
				),
			}
		}

	case economyCoreDefaultDynRadius:
		if value < 0 {
			return []diagnostic.Finding{
				r.Diagnostic(
					"@value", diagnostic.EconomyCoreDefaultOutOfRange, path,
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
	sources map[string]xmlindex.Element,
) []diagnostic.Finding {
	diagnostics := make([]diagnostic.Finding, 0, 2)

	if minValue, okMin := parsed[economyCoreDefaultDynSMin]; okMin {
		if maxValue, okMax := parsed[economyCoreDefaultDynSMax]; okMax && minValue > maxValue {
			diagnostics = append(diagnostics, sources[economyCoreDefaultDynSMin].Diagnostic(
				"@value", diagnostic.EconomyCoreDefaultOutOfRange, path,
				fmt.Sprintf(
					"%s=%v must be <= %s=%v",
					economyCoreDefaultDynSMin, minValue, economyCoreDefaultDynSMax, maxValue,
				),
			))
		}
	}

	if minValue, okMin := parsed[economyCoreDefaultDynDMin]; okMin {
		if maxValue, okMax := parsed[economyCoreDefaultDynDMax]; okMax && minValue > maxValue {
			diagnostics = append(diagnostics, sources[economyCoreDefaultDynDMin].Diagnostic(
				"@value", diagnostic.EconomyCoreDefaultOutOfRange, path,
				fmt.Sprintf(
					"%s=%v must be <= %s=%v",
					economyCoreDefaultDynDMin, minValue, economyCoreDefaultDynDMax, maxValue,
				),
			))
		}
	}

	return diagnostics
}

// analyzeEconomyFile checks required sections and canonical 0/1 section flags.
func analyzeEconomyFile(root xmlindex.Element, path string, file *model.EconomyFile) []diagnostic.Finding {
	if file == nil {
		return nil
	}

	sections := []struct {
		name string                // name stores XML section tag.
		item *model.EconomySection // item stores one economy section payload.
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

	diagnostics := make([]diagnostic.Finding, 0, 8)

	for index := range sections {
		section := sections[index]
		if section.item == nil {
			diagnostics = append(
				diagnostics,
				root.Diagnostic(
					"", diagnostic.EconomyIncompleteSection, path,
					fmt.Sprintf("economy section <%s> is missing", section.name),
				),
			)

			continue
		}

		flags := checkEconomySectionFlags(root, path, section.name, section.item)

		diagnostics = append(diagnostics, flags...)
	}

	return diagnostics
}

// checkEconomySectionFlags validates canonical section attrs for one section.
func checkEconomySectionFlags(
	r xmlindex.Element,
	path string,
	sectionName string,
	section *model.EconomySection,
) []diagnostic.Finding {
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

	diagnostics := make([]diagnostic.Finding, 0, 4)

	for index := range flags {
		item := flags[index]
		if item.value == nil {
			diagnostics = append(diagnostics, r.Diagnostic(
				sectionName, diagnostic.EconomyIncompleteSection, path,
				fmt.Sprintf("economy section <%s> is missing @%s", sectionName, item.name),
			))

			continue
		}

		if *item.value == 0 || *item.value == 1 {
			continue
		}

		diagnostics = append(diagnostics, r.Diagnostic(
			sectionName+"/@"+item.name, diagnostic.EconomyIncompleteSection, path,
			fmt.Sprintf(
				"economy section <%s> has non-canonical @%s=%d",
				sectionName, item.name, *item.value,
			),
		))
	}

	return diagnostics
}

// checkTypeFlag validates one `<flags />` value in types.xml.
func checkTypeFlag(
	r xmlindex.Element,
	path string,
	typeName string,
	flagName string,
	value *int,
) []diagnostic.Finding {
	if value == nil || isCanonicalBool(*value) {
		return nil
	}

	return []diagnostic.Finding{
		r.Diagnostic(
			"flags/@"+flagName, diagnostic.ValidateInvalidBool, path,
			fmt.Sprintf("type %q has invalid bool flags.%s=%d", typeName, flagName, *value),
		),
	}
}

// isTypeFlagsIncomplete reports whether at least one flags attr is missing.
func isTypeFlagsIncomplete(flags *model.TypeFlags) bool {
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
	r xmlindex.Element,
	path string,
	typeName string,
	branch string,
	items []model.SpawnableItem,
) []diagnostic.Finding {
	seen := make(map[string]struct{}, len(items))
	diagnostics := make([]diagnostic.Finding, 0, 2)

	for index, row := range r.Records("item", len(items)) {
		nameKey := limits.EntityName(items[index].Name)
		if nameKey == "" {
			continue
		}

		if _, exists := seen[nameKey]; exists {
			diagnostics = append(diagnostics, row.Diagnostic(
				"@name", diagnostic.SpawnableDuplicateChild, path,
				fmt.Sprintf(
					"type %q has duplicate %s item %q",
					typeName, branch, items[index].Name,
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

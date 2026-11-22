// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"fmt"
	"slices"

	"github.com/woozymasta/lintkit/lint"
)

// analyzeMessagesFile validates numeric and enum constraints for message entries.
func (s *validationSource) analyzeMessagesFile(path string, file *MessagesFile) []lint.Diagnostic {
	if file == nil {
		return nil
	}

	diagnostics := make([]lint.Diagnostic, 0, len(file.Messages))
	for index := range s.records("message", len(file.Messages), &diagnostics) {
		message := &file.Messages[index]
		fieldPrefix := fmt.Sprintf("message[%d]", index)
		diagnostics = append(diagnostics, checkIntRange(
			path, fieldPrefix+".deadline", message.Deadline, 0, 0, false,
		)...)
		diagnostics = append(diagnostics, checkIntEnum(
			path, fieldPrefix+".shutdown", message.Shutdown, 0, 1,
		)...)
		diagnostics = append(diagnostics, checkIntRange(
			path, fieldPrefix+".delay", message.Delay, 0, 0, false,
		)...)
		diagnostics = append(diagnostics, checkIntRange(
			path, fieldPrefix+".repeat", message.Repeat, 0, 0, false,
		)...)
		diagnostics = append(diagnostics, checkIntEnum(
			path, fieldPrefix+".onconnect", message.OnConnect, 0, 1,
		)...)
	}

	return diagnostics
}

// analyzeEconomyCoreEnums validates string enums declared by economycore models.
func (s *validationSource) analyzeEconomyCoreEnums(path string, file *EconomyCoreFile) []lint.Diagnostic {
	if file == nil || file.Classes == nil {
		return nil
	}

	diagnostics := make([]lint.Diagnostic, 0, len(file.Classes.RootClasses)*2)
	for index := range s.records("rootclass", len(file.Classes.RootClasses), &diagnostics) {
		class := &file.Classes.RootClasses[index]
		prefix := fmt.Sprintf("classes.rootclass[%d]", index)
		diagnostics = append(diagnostics, checkStringEnum(
			path, prefix+".reportMemoryLOD", class.ReportMemoryLOD, "yes", "no",
		)...)

		if class.Act != "" {
			diagnostics = append(diagnostics, checkStringEnum(
				path, prefix+".act", class.Act, "none", "character", "car",
			)...)
		}
	}

	return diagnostics
}

// checkRandomPresetItems checks damage and chance constraints throughout a preset tree.
func checkRandomPresetItems(
	path string,
	group string,
	presetName string,
	items []SpawnableItem,
) []lint.Diagnostic {
	diagnostics := make([]lint.Diagnostic, 0, len(items))
	for index := range items {
		item := &items[index]
		if item.Damage != nil {
			owner := fmt.Sprintf("randompresets %s preset %q item %q", group, presetName, item.Name)
			diagnostics = append(diagnostics, checkSpawnableDamage(path, owner, item.Damage)...)
		}

		if item.Chance != nil && (!isFiniteFloat64(*item.Chance) || *item.Chance < 0) {
			diagnostics = append(diagnostics, newDiagnostic(
				CodeSpawnableChanceRange,
				path,
				fmt.Sprintf(
					"randompresets %s preset %q item %q chance=%v outside finite non-negative range",
					group, presetName, item.Name, *item.Chance,
				),
			))
		}

		for cargoIndex := range item.Cargo {
			cargo := &item.Cargo[cargoIndex]
			if cargo.Chance != nil {
				diagnostics = append(diagnostics, checkSpawnableChance(
					path,
					fmt.Sprintf("randompresets %s preset %q item %q", group, presetName, item.Name),
					"nested cargo",
					*cargo.Chance,
				)...)
			}

			diagnostics = append(diagnostics, checkRandomPresetItems(
				path, group, presetName, cargo.Items,
			)...)
		}

		for attachmentIndex := range item.Attachments {
			attachment := &item.Attachments[attachmentIndex]
			if attachment.Chance != nil {
				diagnostics = append(diagnostics, checkSpawnableChance(
					path,
					fmt.Sprintf("randompresets %s preset %q item %q", group, presetName, item.Name),
					"nested attachment",
					*attachment.Chance,
				)...)
			}

			diagnostics = append(diagnostics, checkRandomPresetItems(
				path, group, presetName, attachment.Items,
			)...)
		}
	}

	return diagnostics
}

// checkNestedSpawnableItems checks damage and chance constraints below one spawnable group.
func checkNestedSpawnableItems(
	path string,
	typeName string,
	items []SpawnableItem,
) []lint.Diagnostic {
	diagnostics := make([]lint.Diagnostic, 0, len(items))
	for index := range items {
		item := &items[index]
		if item.Damage != nil {
			owner := fmt.Sprintf("type %q item %q", typeName, item.Name)
			diagnostics = append(diagnostics, checkSpawnableDamage(path, owner, item.Damage)...)
		}

		for cargoIndex := range item.Cargo {
			cargo := &item.Cargo[cargoIndex]
			if cargo.Chance != nil {
				diagnostics = append(diagnostics, checkSpawnableChance(
					path,
					typeName,
					"nested cargo",
					*cargo.Chance,
				)...)
			}

			diagnostics = append(diagnostics,
				checkSpawnableItemChances(path, typeName, "nested cargo", cargo.Items)...,
			)
			diagnostics = append(diagnostics,
				checkNestedSpawnableItems(path, typeName, cargo.Items)...,
			)
		}

		for attachmentIndex := range item.Attachments {
			attachment := &item.Attachments[attachmentIndex]
			if attachment.Chance != nil {
				diagnostics = append(diagnostics, checkSpawnableChance(
					path, typeName, "nested attachments", *attachment.Chance,
				)...)
			}

			diagnostics = append(diagnostics, checkSpawnableItemChances(
				path, typeName, "nested attachments", attachment.Items,
			)...)
			diagnostics = append(diagnostics, checkNestedSpawnableItems(
				path, typeName, attachment.Items,
			)...)
		}
	}

	return diagnostics
}

// checkIntRange reports an integer below its minimum or above an optional maximum.
func checkIntRange(
	path string,
	field string,
	value *int,
	minimum int,
	maximum int,
	hasMaximum bool,
) []lint.Diagnostic {
	if value == nil || *value >= minimum && (!hasMaximum || *value <= maximum) {
		return nil
	}

	constraint := ""
	if hasMaximum {
		constraint = fmt.Sprintf("%d..%d", minimum, maximum)
	} else {
		constraint = fmt.Sprintf("at least %d", minimum)
	}

	return []lint.Diagnostic{newDiagnostic(
		CodeValidateInvalidIntRange,
		path,
		fmt.Sprintf("%s: %d is outside allowed range %s", field, *value, constraint),
	)}
}

// checkIntEnum reports an integer outside the declared enum values.
func checkIntEnum(path string, field string, value *int, allowed ...int) []lint.Diagnostic {
	if value == nil {
		return nil
	}

	if slices.Contains(allowed, *value) {
		return nil
	}

	return []lint.Diagnostic{newDiagnostic(
		CodeValidateUnknownEnum,
		path,
		fmt.Sprintf("%s: %d is not one of %v", field, *value, allowed),
	)}
}

// checkStringEnum reports a string outside the declared enum values.
func checkStringEnum(path string, field string, value string, allowed ...string) []lint.Diagnostic {
	if value == "" || slices.Contains(allowed, value) {
		return nil
	}

	return []lint.Diagnostic{newDiagnostic(
		CodeValidateUnknownEnum,
		path,
		fmt.Sprintf("%s=%q is not one of %v", field, value, allowed),
	)}
}

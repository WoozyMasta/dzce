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
	for index, row := range s.xmlRoot().records("message", len(file.Messages)) {
		message := &file.Messages[index]
		fieldPrefix := fmt.Sprintf("message[%d]", index)
		diagnostics = append(diagnostics, row.checkIntRange(
			path, fieldPrefix, "deadline", message.Deadline, 0, 0, false,
		)...)
		diagnostics = append(diagnostics, row.checkIntEnum(
			path, fieldPrefix, "shutdown", message.Shutdown, 0, 1,
		)...)
		diagnostics = append(diagnostics, row.checkIntRange(
			path, fieldPrefix, "delay", message.Delay, 0, 0, false,
		)...)
		diagnostics = append(diagnostics, row.checkIntRange(
			path, fieldPrefix, "repeat", message.Repeat, 0, 0, false,
		)...)
		diagnostics = append(diagnostics, row.checkIntEnum(
			path, fieldPrefix, "onconnect", message.OnConnect, 0, 1,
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
	for index, row := range s.xmlRoot().records("classes/rootclass", len(file.Classes.RootClasses)) {
		class := &file.Classes.RootClasses[index]
		prefix := fmt.Sprintf("classes.rootclass[%d]", index)
		diagnostics = append(diagnostics, row.checkStringEnum(
			path, prefix, "reportMemoryLOD", class.ReportMemoryLOD, "yes", "no",
		)...)

		if class.Act != "" {
			diagnostics = append(diagnostics, row.checkStringEnum(
				path, prefix, "act", class.Act, "none", "character", "car",
			)...)
		}
	}

	return diagnostics
}

// checkRandomPresetItems checks damage and chance constraints throughout a preset tree.
func (r xmlRef) checkRandomPresetItems(
	path string,
	group string,
	presetName string,
	items []SpawnableItem,
) []lint.Diagnostic {
	diagnostics := make([]lint.Diagnostic, 0, len(items))
	for index, row := range r.records("item", len(items)) {
		item := &items[index]
		if item.Damage != nil {
			owner := fmt.Sprintf("randompresets %s preset %q item %q", group, presetName, item.Name)
			diagnostics = append(diagnostics, row.checkSpawnableDamage(path, owner, item.Damage)...)
		}

		if item.Chance != nil && (!isFiniteFloat64(*item.Chance) || *item.Chance < 0) {
			diagnostics = append(diagnostics, row.diagnostic("@chance",
				CodeSpawnableChanceRange,
				path,
				fmt.Sprintf(
					"randompresets %s preset %q item %q chance=%v outside finite non-negative range",
					group, presetName, item.Name, *item.Chance,
				),
			))
		}

		for cargoIndex, branch := range row.records("cargo", len(item.Cargo)) {
			cargo := &item.Cargo[cargoIndex]
			if cargo.Chance != nil {
				diagnostics = append(diagnostics, branch.checkSpawnableChance(
					path,
					fmt.Sprintf("randompresets %s preset %q item %q", group, presetName, item.Name),
					"nested cargo",
					*cargo.Chance,
				)...)
			}

			diagnostics = append(diagnostics, branch.checkRandomPresetItems(
				path, group, presetName, cargo.Items,
			)...)
		}

		for attachmentIndex, branch := range row.records("attachments", len(item.Attachments)) {
			attachment := &item.Attachments[attachmentIndex]
			if attachment.Chance != nil {
				diagnostics = append(diagnostics, branch.checkSpawnableChance(
					path,
					fmt.Sprintf("randompresets %s preset %q item %q", group, presetName, item.Name),
					"nested attachment",
					*attachment.Chance,
				)...)
			}

			diagnostics = append(diagnostics, branch.checkRandomPresetItems(
				path, group, presetName, attachment.Items,
			)...)
		}
	}

	return diagnostics
}

// checkNestedSpawnableItems checks damage and chance constraints below one spawnable group.
func (r xmlRef) checkNestedSpawnableItems(
	path string,
	typeName string,
	items []SpawnableItem,
) []lint.Diagnostic {
	diagnostics := make([]lint.Diagnostic, 0, len(items))
	for index, row := range r.records("item", len(items)) {
		item := &items[index]
		if item.Damage != nil {
			owner := fmt.Sprintf("type %q item %q", typeName, item.Name)
			diagnostics = append(diagnostics, row.checkSpawnableDamage(path, owner, item.Damage)...)
		}

		for cargoIndex, branch := range row.records("cargo", len(item.Cargo)) {
			cargo := &item.Cargo[cargoIndex]
			if cargo.Chance != nil {
				diagnostics = append(diagnostics, branch.checkSpawnableChance(
					path,
					typeName,
					"nested cargo",
					*cargo.Chance,
				)...)
			}

			diagnostics = append(diagnostics,
				branch.checkSpawnableItemChances(path, typeName, "nested cargo", cargo.Items)...,
			)
			diagnostics = append(diagnostics,
				branch.checkNestedSpawnableItems(path, typeName, cargo.Items)...,
			)
		}

		for attachmentIndex, branch := range row.records("attachments", len(item.Attachments)) {
			attachment := &item.Attachments[attachmentIndex]
			if attachment.Chance != nil {
				diagnostics = append(diagnostics, branch.checkSpawnableChance(
					path, typeName, "nested attachments", *attachment.Chance,
				)...)
			}

			diagnostics = append(diagnostics, branch.checkSpawnableItemChances(
				path, typeName, "nested attachments", attachment.Items,
			)...)
			diagnostics = append(diagnostics, branch.checkNestedSpawnableItems(
				path, typeName, attachment.Items,
			)...)
		}
	}

	return diagnostics
}

// checkIntRange reports an integer below its minimum or above an optional maximum.
func (r xmlRef) checkIntRange(
	path, prefix, field string,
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

	return []lint.Diagnostic{r.diagnostic(
		field,
		CodeValidateInvalidIntRange,
		path,
		fmt.Sprintf("%s: %d is outside allowed range %s", prefix+"."+field, *value, constraint),
	)}
}

// checkIntEnum reports an integer outside the declared enum values.
func (r xmlRef) checkIntEnum(path, prefix, field string, value *int, allowed ...int) []lint.Diagnostic {
	if value == nil {
		return nil
	}

	if slices.Contains(allowed, *value) {
		return nil
	}

	return []lint.Diagnostic{r.diagnostic(
		field,
		CodeValidateUnknownEnum,
		path,
		fmt.Sprintf("%s: %d is not one of %v", prefix+"."+field, *value, allowed),
	)}
}

// checkStringEnum reports a string outside the declared enum values.
func (r xmlRef) checkStringEnum(path, prefix, field string, value string, allowed ...string) []lint.Diagnostic {
	if value == "" || slices.Contains(allowed, value) {
		return nil
	}

	return []lint.Diagnostic{r.diagnostic(
		"@"+field,
		CodeValidateUnknownEnum,
		path,
		fmt.Sprintf("%s=%q is not one of %v", prefix+"."+field, value, allowed),
	)}
}

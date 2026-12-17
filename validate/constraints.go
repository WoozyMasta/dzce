// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package validate

import (
	"fmt"
	"slices"

	"github.com/woozymasta/dzce/diagnostic"
	"github.com/woozymasta/dzce/internal/xmlindex"
	"github.com/woozymasta/dzce/model"
)

// analyzeMessagesFile validates numeric and enum constraints for message entries.
func analyzeMessagesFile(root xmlindex.Element, path string, file *model.MessagesFile) []diagnostic.Finding {
	if file == nil {
		return nil
	}

	diagnostics := make([]diagnostic.Finding, 0, len(file.Messages))
	for index, row := range root.Records("message", len(file.Messages)) {
		message := &file.Messages[index]
		fieldPrefix := fmt.Sprintf("message[%d]", index)
		diagnostics = append(diagnostics, checkIntRange(
			row, path, fieldPrefix, "deadline", message.Deadline, 0, 0, false,
		)...)
		diagnostics = append(diagnostics, checkIntEnum(
			row, path, fieldPrefix, "shutdown", message.Shutdown, 0, 1,
		)...)
		diagnostics = append(diagnostics, checkIntRange(
			row, path, fieldPrefix, "delay", message.Delay, 0, 0, false,
		)...)
		diagnostics = append(diagnostics, checkIntRange(
			row, path, fieldPrefix, "repeat", message.Repeat, 0, 0, false,
		)...)
		diagnostics = append(diagnostics, checkIntEnum(
			row, path, fieldPrefix, "onconnect", message.OnConnect, 0, 1,
		)...)
	}

	return diagnostics
}

// analyzeEconomyCoreEnums validates string enums declared by economycore models.
func analyzeEconomyCoreEnums(root xmlindex.Element, path string, file *model.EconomyCoreFile) []diagnostic.Finding {
	if file == nil || file.Classes == nil {
		return nil
	}

	diagnostics := make([]diagnostic.Finding, 0, len(file.Classes.RootClasses)*2)
	for index, row := range root.Records("classes/rootclass", len(file.Classes.RootClasses)) {
		class := &file.Classes.RootClasses[index]
		prefix := fmt.Sprintf("classes.rootclass[%d]", index)
		diagnostics = append(diagnostics, checkStringEnum(
			row, path, prefix, "reportMemoryLOD", class.ReportMemoryLOD, "yes", "no",
		)...)

		if class.Act != "" {
			diagnostics = append(diagnostics, checkStringEnum(
				row, path, prefix, "act", class.Act, "none", "character", "car",
			)...)
		}
	}

	return diagnostics
}

// checkRandomPresetItems checks damage and chance constraints throughout a preset tree.
func checkRandomPresetItems(
	r xmlindex.Element,
	path string,
	group string,
	presetName string,
	items []model.SpawnableItem,
) []diagnostic.Finding {
	diagnostics := make([]diagnostic.Finding, 0, len(items))
	for index, row := range r.Records("item", len(items)) {
		item := &items[index]
		if item.Damage != nil {
			owner := fmt.Sprintf("randompresets %s preset %q item %q", group, presetName, item.Name)
			diagnostics = append(diagnostics, checkSpawnableDamage(row, path, owner, item.Damage)...)
		}

		if item.Chance != nil && (!isFiniteFloat64(*item.Chance) || *item.Chance < 0) {
			diagnostics = append(diagnostics, row.Diagnostic(
				"@chance",
				diagnostic.SpawnableChanceRange,
				path,
				fmt.Sprintf(
					"randompresets %s preset %q item %q chance=%v outside finite non-negative range",
					group, presetName, item.Name, *item.Chance,
				),
			))
		}

		for cargoIndex, branch := range row.Records("cargo", len(item.Cargo)) {
			cargo := &item.Cargo[cargoIndex]
			if cargo.Chance != nil {
				diagnostics = append(diagnostics, checkSpawnableChance(
					branch, path,
					fmt.Sprintf("randompresets %s preset %q item %q", group, presetName, item.Name),
					"nested cargo",
					*cargo.Chance,
				)...)
			}

			diagnostics = append(diagnostics, checkRandomPresetItems(
				branch, path, group, presetName, cargo.Items,
			)...)
		}

		for attachmentIndex, branch := range row.Records("attachments", len(item.Attachments)) {
			attachment := &item.Attachments[attachmentIndex]
			if attachment.Chance != nil {
				diagnostics = append(diagnostics, checkSpawnableChance(
					branch, path,
					fmt.Sprintf("randompresets %s preset %q item %q", group, presetName, item.Name),
					"nested attachment",
					*attachment.Chance,
				)...)
			}

			diagnostics = append(diagnostics, checkRandomPresetItems(
				branch, path, group, presetName, attachment.Items,
			)...)
		}
	}

	return diagnostics
}

// checkNestedSpawnableItems checks damage and chance constraints below one spawnable group.
func checkNestedSpawnableItems(
	r xmlindex.Element,
	path string,
	typeName string,
	items []model.SpawnableItem,
) []diagnostic.Finding {
	diagnostics := make([]diagnostic.Finding, 0, len(items))
	for index, row := range r.Records("item", len(items)) {
		item := &items[index]
		if item.Damage != nil {
			owner := fmt.Sprintf("type %q item %q", typeName, item.Name)
			diagnostics = append(diagnostics, checkSpawnableDamage(row, path, owner, item.Damage)...)
		}

		for cargoIndex, branch := range row.Records("cargo", len(item.Cargo)) {
			cargo := &item.Cargo[cargoIndex]
			if cargo.Chance != nil {
				diagnostics = append(diagnostics, checkSpawnableChance(
					branch, path, typeName, "nested cargo", *cargo.Chance,
				)...)
			}

			diagnostics = append(diagnostics,
				checkSpawnableItemChances(branch, path, typeName, "nested cargo", cargo.Items)...,
			)
			diagnostics = append(diagnostics,
				checkNestedSpawnableItems(branch, path, typeName, cargo.Items)...,
			)
		}

		for attachmentIndex, branch := range row.Records("attachments", len(item.Attachments)) {
			attachment := &item.Attachments[attachmentIndex]
			if attachment.Chance != nil {
				diagnostics = append(diagnostics, checkSpawnableChance(
					branch, path, typeName, "nested attachments", *attachment.Chance,
				)...)
			}

			diagnostics = append(diagnostics, checkSpawnableItemChances(
				branch, path, typeName, "nested attachments", attachment.Items,
			)...)
			diagnostics = append(diagnostics, checkNestedSpawnableItems(
				branch, path, typeName, attachment.Items,
			)...)
		}
	}

	return diagnostics
}

// checkIntRange reports an integer below its minimum or above an optional maximum.
func checkIntRange(
	r xmlindex.Element,
	path, prefix, field string,
	value *int,
	minimum int,
	maximum int,
	hasMaximum bool,
) []diagnostic.Finding {
	if value == nil || *value >= minimum && (!hasMaximum || *value <= maximum) {
		return nil
	}

	constraint := ""
	if hasMaximum {
		constraint = fmt.Sprintf("%d..%d", minimum, maximum)
	} else {
		constraint = fmt.Sprintf("at least %d", minimum)
	}

	return []diagnostic.Finding{r.Diagnostic(
		field, diagnostic.ValidateInvalidIntRange, path,
		fmt.Sprintf("%s: %d is outside allowed range %s", prefix+"."+field, *value, constraint),
	)}
}

// checkIntEnum reports an integer outside the declared enum values.
func checkIntEnum(r xmlindex.Element, path, prefix, field string, value *int, allowed ...int) []diagnostic.Finding {
	if value == nil {
		return nil
	}

	if slices.Contains(allowed, *value) {
		return nil
	}

	return []diagnostic.Finding{r.Diagnostic(
		field, diagnostic.ValidateUnknownEnum, path,
		fmt.Sprintf("%s: %d is not one of %v", prefix+"."+field, *value, allowed),
	)}
}

// checkStringEnum reports a string outside the declared enum values.
func checkStringEnum(
	r xmlindex.Element,
	path, prefix, field string,
	value string,
	allowed ...string,
) []diagnostic.Finding {
	if value == "" || slices.Contains(allowed, value) {
		return nil
	}

	return []diagnostic.Finding{r.Diagnostic(
		"@"+field, diagnostic.ValidateUnknownEnum, path,
		fmt.Sprintf("%s=%q is not one of %v", prefix+"."+field, value, allowed),
	)}
}

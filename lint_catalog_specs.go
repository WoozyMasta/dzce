// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import "github.com/woozymasta/lintkit/lint"

// diagnosticCatalog stores stable dzce diagnostics metadata table.
var diagnosticCatalog = []lint.CodeSpec{
	withDescription(
		lint.ErrorCodeSpec(
			CodeParseInvalidXML,
			ScopeParse,
			"invalid-xml",
			"xml decode failed",
		),
		"CE XML file is malformed and cannot be parsed. Check broken tags, invalid attributes, and XML syntax.",
	),
	withDescription(
		lint.ErrorCodeSpec(
			CodeParseUnknownRoot,
			ScopeParse,
			"unknown-root",
			"unsupported xml root",
		),
		"XML is valid, but root tag is not a supported CE file model for this check set. "+
			"Use a supported CE root or exclude this file from CE lint input.",
	),
	withDescription(
		lint.ErrorCodeSpec(
			CodeParseInvalidJSON,
			ScopeParse,
			"invalid-json",
			"json decode failed",
		),
		"CE JSON file is malformed and cannot be parsed. Check JSON syntax and field values.",
	),
	withDescription(
		lint.ErrorCodeSpec(
			CodeParseInvalidContent,
			ScopeParse,
			"invalid-content",
			"content decode failed",
		),
		"Recognized CE content is malformed and cannot be decoded.",
	),
	withDescription(
		lint.ErrorCodeSpec(
			CodeValidateMissingRequiredAttr,
			ScopeValidate,
			"missing-required-attr",
			"missing required attribute",
		),
		"Required XML attribute is missing. Add the attribute so CE can interpret this element deterministically.",
	),
	withDescription(
		lint.ErrorCodeSpec(
			CodeValidateEmptyRequiredAttr,
			ScopeValidate,
			"empty-required-attr",
			"empty required attribute",
		),
		"Required XML attribute is present but empty. Provide a non-empty value.",
	),
	withDescription(
		lint.WarningCodeSpec(
			CodeValidateInvalidBool,
			ScopeValidate,
			"invalid-bool",
			"invalid bool value",
		),
		"Boolean-like field uses a non-canonical value. Use 0 or 1 for CE XML boolean fields.",
	),
	withDescription(
		lint.WarningCodeSpec(
			CodeValidateInvalidIntRange,
			ScopeValidate,
			"invalid-int-range",
			"invalid integer range",
		),
		"Integer value is outside expected range for this field.",
	),
	withDescription(
		lint.WarningCodeSpec(
			CodeValidateUnknownEnum,
			ScopeValidate,
			"unknown-enum",
			"unknown enum value",
		),
		"Enum field contains unsupported token for this CE context.",
	),
	withDescription(
		lint.WarningCodeSpec(
			CodeValidateNumericRange,
			ScopeValidate,
			"numeric-range",
			"value outside allowed range",
		),
		"Numeric value is outside the inclusive bounds declared for this field.",
	),
	withDescription(
		lint.WarningCodeSpec(
			CodeValidateInvalidLength,
			ScopeValidate,
			"invalid-length",
			"value length is invalid",
		),
		"Array or string length does not match the constraint declared for its CE field.",
	),
	withDescription(
		lint.ErrorCodeSpec(
			CodeValidateXMLNameCase,
			ScopeValidate,
			"xml-name-case",
			"incorrect XML name casing",
		),
		"The XML decoder ignores an element or attribute whose name differs in case "+
			"from the expected CE field. Use the spelling shown in the diagnostic.",
	),
	withDescription(
		lint.WarningCodeSpec(
			CodeValidateBroadcastTime,
			ScopeValidate,
			"broadcast-time",
			"invalid broadcast time",
		),
		"Use four ASCII digits for startTime and endTime, with hours from 00 to 23 "+
			"and minutes from 00 to 59. Broadcast windows may cross midnight.",
	),
	withDescription(
		lint.ErrorCodeSpec(
			CodeValidateUnknownXMLElement,
			ScopeValidate,
			"unknown-xml-element",
			"unknown XML element",
		),
		"Strict XML validation found a child element the CE model ignores. "+
			"Check its spelling and parent. Only the outermost unknown element is reported.",
	),
	withDescription(
		lint.ErrorCodeSpec(
			CodeValidateUnknownXMLAttribute,
			ScopeValidate,
			"unknown-xml-attribute",
			"unknown XML attribute",
		),
		"Strict XML validation found an attribute the CE model ignores. "+
			"Check its spelling and whether it belongs on this element.",
	),
	withDescription(
		lint.ErrorCodeSpec(
			CodeValidateUnexpectedXMLText,
			ScopeValidate,
			"unexpected-xml-text",
			"unexpected XML text",
		),
		"Strict XML validation found text in a container that accepts only attributes and child elements. "+
			"Check for stray characters between tags.",
	),
	withDescription(
		lint.ErrorCodeSpec(
			CodeValidateUnknownJSONKey,
			ScopeValidate,
			"unknown-json-key",
			"unknown JSON key",
		),
		"The selected CE model ignores this key. Check its spelling and parent object.",
	),
	withDescription(
		lint.ErrorCodeSpec(
			CodeValidateJSONKeyCase,
			ScopeValidate,
			"json-key-case",
			"incorrect JSON key casing",
		),
		"Use the exact spelling from the schema even when the decoder accepts a case variant.",
	),
	withDescription(
		lint.ErrorCodeSpec(
			CodeValidateDuplicateJSONKey,
			ScopeValidate,
			"duplicate-json-key",
			"duplicate JSON key",
		),
		"Keep one occurrence per object. Case variants of a modeled key target the same field.",
	),
	withDescription(
		lint.ErrorCodeSpec(
			CodeValidateJSONNull,
			ScopeValidate,
			"json-null",
			"unexpected JSON null",
		),
		"Supply a typed value or omit the optional property. Array items must have the declared type.",
	),
	withDescription(
		lint.ErrorCodeSpec(
			CodeValidateDuplicateXMLElement,
			ScopeValidate,
			"duplicate-xml-element",
			"repeated XML element",
		),
		"Strict XML validation found multiple occurrences of a single field. "+
			"Combine them into one element to avoid implicit replacement or merging.",
	),
	withDescription(
		lint.ErrorCodeSpec(
			CodeValidateEmptyXMLNumber,
			ScopeValidate,
			"empty-xml-number",
			"empty XML number",
		),
		"Strict XML validation found an empty numeric field. Supply a number or omit the optional field.",
	),
	withDescription(
		lint.WarningCodeSpec(
			CodeTypesDuplicateName,
			ScopeSemantic,
			"types-duplicate-name",
			"duplicate type name",
		),
		"`types.xml` contains multiple `<type>` entries with the same name. "+
			"Keep one canonical CE type definition, or verify override order is intentional.",
	),
	withDescription(
		lint.WarningCodeSpec(
			CodeTypesNominalNegative,
			ScopeSemantic,
			"types-nominal-negative",
			"type nominal is negative",
		),
		"`types.xml` has `<nominal>` below zero. In CE this value is usually expected to be 0 or greater.",
	),
	withDescription(
		lint.NoticeCodeSpec(
			CodeTypesMinGreaterThanNominal,
			ScopeSemantic,
			"types-min-greater-than-nominal",
			"type min is greater than nominal",
		),
		"`types.xml` has `<min>` larger than `<nominal>`. "+
			"This can be intentional in some setups, but often indicates inconsistent balancing values.",
	),
	withDescription(
		lint.NoticeCodeSpec(
			CodeEventsInvalidLimitWindow,
			ScopeSemantic,
			"events-invalid-limit-window",
			"event limit window looks inconsistent",
		),
		"`events.xml` has potentially inconsistent numeric window values (for example min > nominal or max < min). "+
			"Review this event configuration.",
	),
	withDescription(
		lint.NoticeCodeSpec(
			CodeSpawnableDuplicateChild,
			ScopeSemantic,
			"spawnable-duplicate-child",
			"duplicate spawnable child entry",
		),
		"`cfgspawnabletypes.xml` contains duplicate child item names in the same parent block. "+
			"Remove duplicates unless intentional weighted duplication is required.",
	),
	withDescription(
		lint.ErrorCodeSpec(
			CodeGlobalsInvalidTypeTag,
			ScopeSemantic,
			"globals-invalid-type-tag",
			"globals var type tag is invalid",
		),
		"`globals.xml` var@type uses an unsupported CE type tag. Allowed values are 0, 1, 2.",
	),
	withDescription(
		lint.ErrorCodeSpec(
			CodeGlobalsValueTypeMismatch,
			ScopeSemantic,
			"globals-value-type-mismatch",
			"globals value type mismatch",
		),
		"`globals.xml` var@value does not match declared var@type. "+
			"Fix CE value format so it matches the selected type tag.",
	),
	withDescription(
		lint.WarningCodeSpec(
			CodeGlobalsOutOfRange,
			ScopeSemantic,
			"globals-out-of-range",
			"globals value is out of range",
		),
		"`globals.xml` value is outside recommended CE range for this variable. "+
			"Review gameplay impact and adjust if not intentional.",
	),
	withDescription(
		lint.WarningCodeSpec(
			CodeEconomyCoreDuplicateDefaultName,
			ScopeSemantic,
			"economy-core-duplicate-default-name",
			"duplicate economycore default name",
		),
		"`cfgeconomycore.xml` `<defaults>` contains duplicate default@name keys. "+
			"Keep one value per key to avoid ambiguous CE runtime defaults.",
	),
	withDescription(
		lint.ErrorCodeSpec(
			CodeEconomyCoreDefaultInvalidBool,
			ScopeSemantic,
			"economy-core-default-invalid-bool",
			"economycore bool default is invalid",
		),
		"`cfgeconomycore.xml` bool-like default key uses non-bool value. Use true/false or 0/1.",
	),
	withDescription(
		lint.WarningCodeSpec(
			CodeEconomyCoreDefaultOutOfRange,
			ScopeSemantic,
			"economy-core-default-out-of-range",
			"economycore default is out of range",
		),
		"A known numeric default in `cfgeconomycore.xml` is malformed, non-finite or outside expected CE limits.",
	),
	withDescription(
		lint.WarningCodeSpec(
			CodeEconomyIncompleteSection,
			ScopeSemantic,
			"economy-incomplete-section",
			"economy section flags are invalid",
		),
		"`economy.xml` section is missing required CE flags or uses invalid values. "+
			"Each section should define init/load/respawn/save as 0 or 1.",
	),
	withDescription(
		lint.NoticeCodeSpec(
			CodeTypesFlagsIncomplete,
			ScopeSemantic,
			"types-flags-incomplete",
			"type flags block is incomplete",
		),
		"`types.xml` `<flags>` block does not define all commonly paired attributes. "+
			"This can cause implicit inheritance/merge side effects.",
	),
	withDescription(
		lint.WarningCodeSpec(
			CodeTypesQuantityRange,
			ScopeSemantic,
			"types-quantity-range",
			"invalid type quantity range",
		),
		"`types.xml` quantity range (quantmin/quantmax) is invalid for CE. "+
			"Allowed values are -1 or 0..100, and quantmin must not exceed quantmax.",
	),
	withDescription(
		lint.WarningCodeSpec(
			CodeSpawnableDamageRange,
			ScopeSemantic,
			"spawnable-damage-range",
			"invalid spawnable damage range",
		),
		"Damage bounds for types and nested items in `cfgspawnabletypes.xml` and `cfgrandompresets.xml` "+
			"must be finite values in 0..1 with min no greater than max.",
	),
	withDescription(
		lint.WarningCodeSpec(
			CodeSpawnableChanceRange,
			ScopeSemantic,
			"spawnable-chance-range",
			"invalid spawnable chance range",
		),
		"Group chances must be finite probabilities in 0..1. Candidate chances must be finite and non-negative. "+
			"In `cfgspawnabletypes.xml`, if any chance exceeds 1, dzce checks all weights against 0..100. "+
			"If every weight is present, they should total 100. "+
			"Values of 0 and 1 count toward the total but do not indicate mixed scales.",
	),
	withDescription(
		lint.ErrorCodeSpec(
			CodeEventsDuplicateName,
			ScopeSemantic,
			"events-duplicate-name",
			"duplicate event name",
		),
		"`events.xml` contains duplicate `<event>` names. "+
			"Keep CE event names unique to avoid ambiguous merge and spawn behavior.",
	),
	withDescription(
		lint.WarningCodeSpec(
			CodeEventsFlagNonCanonical,
			ScopeSemantic,
			"events-flag-non-canonical",
			"event flags are not 0/1",
		),
		"`events.xml` active/flag attributes use non-canonical CE values. Use 0 or 1.",
	),
	withDescription(
		lint.WarningCodeSpec(
			CodeEventsUnknownPosition,
			ScopeSemantic,
			"events-unknown-position",
			"unsupported event position",
		),
		"`events.xml` position uses an unsupported CE value. Supported values: fixed, player, uniform.",
	),
	withDescription(
		lint.WarningCodeSpec(
			CodeEventsUnknownLimit,
			ScopeSemantic,
			"events-unknown-limit",
			"unsupported event limit",
		),
		"`events.xml` limit uses an unsupported CE value. Supported values: child, custom, mixed, parent.",
	),
	withDescription(
		lint.ErrorCodeSpec(
			CodeRandomPresetsDuplicateName,
			ScopeSemantic,
			"random-presets-duplicate-name",
			"duplicate random preset name",
		),
		"`cfgrandompresets.xml` contains duplicate preset names in one section. "+
			"Keep preset names unique inside cargo and attachments blocks.",
	),
	withDescription(
		lint.WarningCodeSpec(
			CodeRandomPresetsEmptyItems,
			ScopeSemantic,
			"random-presets-empty-items",
			"random preset has no items",
		),
		"`cfgrandompresets.xml` preset is declared without `<item>` entries and has no effect during generation.",
	),
	withDescription(
		lint.ErrorCodeSpec(
			CodeCrossRefMissingType,
			ScopeCrossref,
			"missing-type",
			"missing type reference",
		),
		"A merged CE event child references a type missing in final merged `types.xml`. "+
			"Add the missing type definition or fix the reference.",
	),
	withDescription(
		lint.WarningCodeSpec(
			CodeCrossRefMissingEvent,
			ScopeCrossref,
			"missing-event",
			"missing event reference",
		),
		"A merged `events.xml` event.secondary references an event name missing in final merged `events.xml`.",
	),
	withDescription(
		lint.ErrorCodeSpec(
			CodeMergeIncludeCycle,
			ScopeMerge,
			"include-cycle",
			"include cycle detected",
		),
		"`cfgeconomycore.xml` include graph has a recursive cycle. "+
			"Break the cycle to get deterministic CE merge order.",
	),
	withDescription(
		lint.ErrorCodeSpec(
			CodeMergeMissingIncludeFile,
			ScopeMerge,
			"missing-include-file",
			"include file not found",
		),
		"A baseline, economy include or gameplay file could not be found at the resolved path.",
	),
	withDescription(
		lint.NoticeCodeSpec(
			CodeMergeDuplicateTypeOverride,
			ScopeMerge,
			"duplicate-type-override",
			"duplicate type override across includes",
		),
		"Multiple files define the same exact type name. The diagnostic points to the last file "+
			"that defines it. Related locations identify earlier sources. Check the include order.",
	),
	withDescription(
		lint.ErrorCodeSpec(
			CodeMergeIncludePathEscape,
			ScopeMerge,
			"include-path-escape",
			"include escapes mission root",
		),
		"A project file reference points outside the selected mission root.",
	),
	withDescription(
		lint.ErrorCodeSpec(
			CodeMergeUnknownIncludeType,
			ScopeMerge,
			"unknown-include-type",
			"unknown economycore include type",
		),
		"An economycore file entry has a missing or unsupported type. "+
			"Use a supported CE include type or economycore for a nested include list.",
	),
	withDescription(
		lint.ErrorCodeSpec(
			CodeMergeLoadFailed,
			ScopeMerge,
			"load-failed",
			"economycore load failed",
		),
		"An economycore file or include could not be read or merged. "+
			"Check the reported file and any conflicting definitions.",
	),
	withDescription(
		lint.WarningCodeSpec(
			CodeCrossRefMissingName,
			ScopeCrossref,
			"missing-name",
			"unknown dictionary entry, preset or territory",
		),
		"An active CE reference has no matching definition in the supplied limits, presets or environment. "+
			"Check the spelling and the selected project baseline.",
	),
}

// withDescription attaches optional documentation text to one catalog spec.
//
//nolint:gocritic // lintkit constructors return values. Decorate each spec once at package initialization.
func withDescription(spec lint.CodeSpec, description string) lint.CodeSpec {
	spec.Description = description

	return spec
}

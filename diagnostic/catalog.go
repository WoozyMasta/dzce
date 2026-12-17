// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package diagnostic

const (
	// Error marks invalid content.
	Error Severity = "error"
	// Warning identifies a likely configuration problem.
	Warning Severity = "warning"
	// Notice highlights a condition worth reviewing.
	Notice Severity = "notice"
	// Info provides context without indicating a problem.
	Info Severity = "info"
)

// diagnosticCatalog stores stable dzce diagnostics metadata table.
var diagnosticCatalog = []Spec{
	{
		Code:        ParseInvalidXML,
		Scope:       ScopeParse,
		Severity:    Error,
		Name:        "invalid-xml",
		Message:     "xml decode failed",
		Description: "CE XML file is malformed and cannot be parsed. Check broken tags, invalid attributes, and XML syntax.",
	},
	{
		Code:     ParseUnknownRoot,
		Scope:    ScopeParse,
		Severity: Error,
		Name:     "unknown-root",
		Message:  "unsupported xml root",
		Description: "XML is valid, but root tag is not a supported CE file model for this check set. " +
			"Use a supported CE root or exclude this file from CE lint input.",
	},
	{
		Code:        ParseInvalidJSON,
		Scope:       ScopeParse,
		Severity:    Error,
		Name:        "invalid-json",
		Message:     "json decode failed",
		Description: "CE JSON file is malformed and cannot be parsed. Check JSON syntax and field values.",
	},
	{
		Code:        ParseInvalidContent,
		Scope:       ScopeParse,
		Severity:    Error,
		Name:        "invalid-content",
		Message:     "content decode failed",
		Description: "Recognized CE content is malformed and cannot be decoded.",
	},
	{
		Code:        ValidateMissingRequiredAttr,
		Scope:       ScopeValidate,
		Severity:    Error,
		Name:        "missing-required-attr",
		Message:     "missing required attribute",
		Description: "Required XML attribute is missing. Add the attribute so CE can interpret this element deterministically.",
	},
	{
		Code:        ValidateEmptyRequiredAttr,
		Scope:       ScopeValidate,
		Severity:    Error,
		Name:        "empty-required-attr",
		Message:     "empty required attribute",
		Description: "Required XML attribute is present but empty. Provide a non-empty value.",
	},
	{
		Code:        ValidateInvalidBool,
		Scope:       ScopeValidate,
		Severity:    Warning,
		Name:        "invalid-bool",
		Message:     "invalid bool value",
		Description: "Boolean-like field uses a non-canonical value. Use 0 or 1 for CE XML boolean fields.",
	},
	{
		Code:        ValidateInvalidIntRange,
		Scope:       ScopeValidate,
		Severity:    Warning,
		Name:        "invalid-int-range",
		Message:     "invalid integer range",
		Description: "Integer value is outside expected range for this field.",
	},
	{
		Code:        ValidateUnknownEnum,
		Scope:       ScopeValidate,
		Severity:    Warning,
		Name:        "unknown-enum",
		Message:     "unknown enum value",
		Description: "Enum field contains unsupported token for this CE context.",
	},
	{
		Code:        ValidateNumericRange,
		Scope:       ScopeValidate,
		Severity:    Warning,
		Name:        "numeric-range",
		Message:     "value outside allowed range",
		Description: "Numeric value is outside the inclusive bounds declared for this field.",
	},
	{
		Code:        ValidateInvalidLength,
		Scope:       ScopeValidate,
		Severity:    Warning,
		Name:        "invalid-length",
		Message:     "value length is invalid",
		Description: "Array or string length does not match the constraint declared for its CE field.",
	},
	{
		Code:     ValidateXMLNameCase,
		Scope:    ScopeValidate,
		Severity: Error,
		Name:     "xml-name-case",
		Message:  "incorrect XML name casing",
		Description: "The XML decoder ignores an element or attribute whose name differs in case " +
			"from the expected CE field. Use the spelling shown in the diagnostic.",
	},
	{
		Code:     ValidateBroadcastTime,
		Scope:    ScopeValidate,
		Severity: Warning,
		Name:     "broadcast-time",
		Message:  "invalid broadcast time",
		Description: "Use four ASCII digits for startTime and endTime, with hours from 00 to 23 " +
			"and minutes from 00 to 59. Broadcast windows may cross midnight.",
	},
	{
		Code:     ValidateUnknownXMLElement,
		Scope:    ScopeValidate,
		Severity: Error,
		Name:     "unknown-xml-element",
		Message:  "unknown XML element",
		Description: "Strict XML validation found a child element the CE model ignores. " +
			"Check its spelling and parent. Only the outermost unknown element is reported.",
	},
	{
		Code:     ValidateUnknownXMLAttribute,
		Scope:    ScopeValidate,
		Severity: Error,
		Name:     "unknown-xml-attribute",
		Message:  "unknown XML attribute",
		Description: "Strict XML validation found an attribute the CE model ignores. " +
			"Check its spelling and whether it belongs on this element.",
	},
	{
		Code:     ValidateUnexpectedXMLText,
		Scope:    ScopeValidate,
		Severity: Error,
		Name:     "unexpected-xml-text",
		Message:  "unexpected XML text",
		Description: "Strict XML validation found text in a container that accepts only attributes and child elements. " +
			"Check for stray characters between tags.",
	},
	{
		Code:        ValidateUnknownJSONKey,
		Scope:       ScopeValidate,
		Severity:    Error,
		Name:        "unknown-json-key",
		Message:     "unknown JSON key",
		Description: "The selected CE model ignores this key. Check its spelling and parent object.",
	},
	{
		Code:        ValidateJSONKeyCase,
		Scope:       ScopeValidate,
		Severity:    Error,
		Name:        "json-key-case",
		Message:     "incorrect JSON key casing",
		Description: "Use the exact spelling from the schema even when the decoder accepts a case variant.",
	},
	{
		Code:        ValidateDuplicateJSONKey,
		Scope:       ScopeValidate,
		Severity:    Error,
		Name:        "duplicate-json-key",
		Message:     "duplicate JSON key",
		Description: "Keep one occurrence per object. Case variants of a modeled key target the same field.",
	},
	{
		Code:        ValidateJSONNull,
		Scope:       ScopeValidate,
		Severity:    Error,
		Name:        "json-null",
		Message:     "unexpected JSON null",
		Description: "Supply a typed value or omit the optional property. Array items must have the declared type.",
	},
	{
		Code:     ValidateDuplicateXMLElement,
		Scope:    ScopeValidate,
		Severity: Error,
		Name:     "duplicate-xml-element",
		Message:  "repeated XML element",
		Description: "Strict XML validation found multiple occurrences of a single field. " +
			"Combine them into one element to avoid implicit replacement or merging.",
	},
	{
		Code:        ValidateEmptyXMLNumber,
		Scope:       ScopeValidate,
		Severity:    Error,
		Name:        "empty-xml-number",
		Message:     "empty XML number",
		Description: "Strict XML validation found an empty numeric field. Supply a number or omit the optional field.",
	},
	{
		Code:     TypesDuplicateName,
		Scope:    ScopeSemantic,
		Severity: Warning,
		Name:     "types-duplicate-name",
		Message:  "duplicate type name",
		Description: "`types.xml` contains multiple `<type>` entries with the same name. " +
			"Keep one canonical CE type definition, or verify override order is intentional.",
	},
	{
		Code:        TypesNominalNegative,
		Scope:       ScopeSemantic,
		Severity:    Warning,
		Name:        "types-nominal-negative",
		Message:     "type nominal is negative",
		Description: "`types.xml` has `<nominal>` below zero. In CE this value is usually expected to be 0 or greater.",
	},
	{
		Code:     TypesMinGreaterThanNominal,
		Scope:    ScopeSemantic,
		Severity: Notice,
		Name:     "types-min-greater-than-nominal",
		Message:  "type min is greater than nominal",
		Description: "`types.xml` has `<min>` larger than `<nominal>`. " +
			"This can be intentional in some setups, but often indicates inconsistent balancing values.",
	},
	{
		Code:     EventsInvalidLimitWindow,
		Scope:    ScopeSemantic,
		Severity: Notice,
		Name:     "events-invalid-limit-window",
		Message:  "event limit window looks inconsistent",
		Description: "`events.xml` has potentially inconsistent numeric window values (for example min > nominal or max < min). " +
			"Review this event configuration.",
	},
	{
		Code:     SpawnableDuplicateChild,
		Scope:    ScopeSemantic,
		Severity: Notice,
		Name:     "spawnable-duplicate-child",
		Message:  "duplicate spawnable child entry",
		Description: "`cfgspawnabletypes.xml` contains duplicate child item names in the same parent block. " +
			"Remove duplicates unless intentional weighted duplication is required.",
	},
	{
		Code:        GlobalsInvalidTypeTag,
		Scope:       ScopeSemantic,
		Severity:    Error,
		Name:        "globals-invalid-type-tag",
		Message:     "globals var type tag is invalid",
		Description: "`globals.xml` var@type uses an unsupported CE type tag. Allowed values are 0, 1, 2.",
	},
	{
		Code:     GlobalsValueTypeMismatch,
		Scope:    ScopeSemantic,
		Severity: Error,
		Name:     "globals-value-type-mismatch",
		Message:  "globals value type mismatch",
		Description: "`globals.xml` var@value does not match declared var@type. " +
			"Fix CE value format so it matches the selected type tag.",
	},
	{
		Code:     GlobalsOutOfRange,
		Scope:    ScopeSemantic,
		Severity: Warning,
		Name:     "globals-out-of-range",
		Message:  "globals value is out of range",
		Description: "`globals.xml` value is outside recommended CE range for this variable. " +
			"Review gameplay impact and adjust if not intentional.",
	},
	{
		Code:     EconomyCoreDuplicateDefaultName,
		Scope:    ScopeSemantic,
		Severity: Warning,
		Name:     "economy-core-duplicate-default-name",
		Message:  "duplicate economycore default name",
		Description: "`cfgeconomycore.xml` `<defaults>` contains duplicate default@name keys. " +
			"Keep one value per key to avoid ambiguous CE runtime defaults.",
	},
	{
		Code:        EconomyCoreDefaultInvalidBool,
		Scope:       ScopeSemantic,
		Severity:    Error,
		Name:        "economy-core-default-invalid-bool",
		Message:     "economycore bool default is invalid",
		Description: "`cfgeconomycore.xml` bool-like default key uses non-bool value. Use true/false or 0/1.",
	},
	{
		Code:        EconomyCoreDefaultOutOfRange,
		Scope:       ScopeSemantic,
		Severity:    Warning,
		Name:        "economy-core-default-out-of-range",
		Message:     "economycore default is out of range",
		Description: "A known numeric default in `cfgeconomycore.xml` is malformed, non-finite or outside expected CE limits.",
	},
	{
		Code:     EconomyIncompleteSection,
		Scope:    ScopeSemantic,
		Severity: Warning,
		Name:     "economy-incomplete-section",
		Message:  "economy section flags are invalid",
		Description: "`economy.xml` section is missing required CE flags or uses invalid values. " +
			"Each section should define init/load/respawn/save as 0 or 1.",
	},
	{
		Code:     TypesFlagsIncomplete,
		Scope:    ScopeSemantic,
		Severity: Notice,
		Name:     "types-flags-incomplete",
		Message:  "type flags block is incomplete",
		Description: "`types.xml` `<flags>` block does not define all commonly paired attributes. " +
			"This can cause implicit inheritance/merge side effects.",
	},
	{
		Code:     TypesQuantityRange,
		Scope:    ScopeSemantic,
		Severity: Warning,
		Name:     "types-quantity-range",
		Message:  "invalid type quantity range",
		Description: "`types.xml` quantity range (quantmin/quantmax) is invalid for CE. " +
			"Allowed values are -1 or 0..100, and quantmin must not exceed quantmax.",
	},
	{
		Code:     SpawnableDamageRange,
		Scope:    ScopeSemantic,
		Severity: Warning,
		Name:     "spawnable-damage-range",
		Message:  "invalid spawnable damage range",
		Description: "Damage bounds for types and nested items in `cfgspawnabletypes.xml` and `cfgrandompresets.xml` " +
			"must be finite values in 0..1 with min no greater than max.",
	},
	{
		Code:     SpawnableChanceRange,
		Scope:    ScopeSemantic,
		Severity: Warning,
		Name:     "spawnable-chance-range",
		Message:  "invalid spawnable chance range",
		Description: "Group chances must be finite probabilities in 0..1. Candidate chances must be finite and non-negative. " +
			"In `cfgspawnabletypes.xml`, if any chance exceeds 1, dzce checks all weights against 0..100. " +
			"If every weight is present, they should total 100. " +
			"Values of 0 and 1 count toward the total but do not indicate mixed scales.",
	},
	{
		Code:     EventsDuplicateName,
		Scope:    ScopeSemantic,
		Severity: Error,
		Name:     "events-duplicate-name",
		Message:  "duplicate event name",
		Description: "`events.xml` contains duplicate `<event>` names. " +
			"Keep CE event names unique to avoid ambiguous merge and spawn behavior.",
	},
	{
		Code:        EventsFlagNonCanonical,
		Scope:       ScopeSemantic,
		Severity:    Warning,
		Name:        "events-flag-non-canonical",
		Message:     "event flags are not 0/1",
		Description: "`events.xml` active/flag attributes use non-canonical CE values. Use 0 or 1.",
	},
	{
		Code:        EventsUnknownPosition,
		Scope:       ScopeSemantic,
		Severity:    Warning,
		Name:        "events-unknown-position",
		Message:     "unsupported event position",
		Description: "`events.xml` position uses an unsupported CE value. Supported values: fixed, player, uniform.",
	},
	{
		Code:        EventsUnknownLimit,
		Scope:       ScopeSemantic,
		Severity:    Warning,
		Name:        "events-unknown-limit",
		Message:     "unsupported event limit",
		Description: "`events.xml` limit uses an unsupported CE value. Supported values: child, custom, mixed, parent.",
	},
	{
		Code:     RandomPresetsDuplicateName,
		Scope:    ScopeSemantic,
		Severity: Error,
		Name:     "random-presets-duplicate-name",
		Message:  "duplicate random preset name",
		Description: "`cfgrandompresets.xml` contains duplicate preset names in one section. " +
			"Keep preset names unique inside cargo and attachments blocks.",
	},
	{
		Code:        RandomPresetsEmptyItems,
		Scope:       ScopeSemantic,
		Severity:    Warning,
		Name:        "random-presets-empty-items",
		Message:     "random preset has no items",
		Description: "`cfgrandompresets.xml` preset is declared without `<item>` entries and has no effect during generation.",
	},
	{
		Code:     CrossRefMissingType,
		Scope:    ScopeCrossref,
		Severity: Error,
		Name:     "missing-type",
		Message:  "missing type reference",
		Description: "A merged CE event child references a type missing in final merged `types.xml`. " +
			"Add the missing type definition or fix the reference.",
	},
	{
		Code:        CrossRefMissingEvent,
		Scope:       ScopeCrossref,
		Severity:    Warning,
		Name:        "missing-event",
		Message:     "missing event reference",
		Description: "A merged `events.xml` event.secondary references an event name missing in final merged `events.xml`.",
	},
	{
		Code:     MergeIncludeCycle,
		Scope:    ScopeMerge,
		Severity: Error,
		Name:     "include-cycle",
		Message:  "include cycle detected",
		Description: "`cfgeconomycore.xml` include graph has a recursive cycle. " +
			"Break the cycle to get deterministic CE merge order.",
	},
	{
		Code:        MergeMissingIncludeFile,
		Scope:       ScopeMerge,
		Severity:    Error,
		Name:        "missing-include-file",
		Message:     "include file not found",
		Description: "A baseline, economy include or gameplay file could not be found at the resolved path.",
	},
	{
		Code:     MergeDuplicateTypeOverride,
		Scope:    ScopeMerge,
		Severity: Notice,
		Name:     "duplicate-type-override",
		Message:  "duplicate type override across includes",
		Description: "Multiple files define the same exact type name. The diagnostic points to the last file " +
			"that defines it. Related locations identify earlier sources. Check the include order.",
	},
	{
		Code:        MergeIncludePathEscape,
		Scope:       ScopeMerge,
		Severity:    Error,
		Name:        "include-path-escape",
		Message:     "include escapes mission root",
		Description: "A project file reference points outside the selected mission root.",
	},
	{
		Code:     MergeUnknownIncludeType,
		Scope:    ScopeMerge,
		Severity: Error,
		Name:     "unknown-include-type",
		Message:  "unknown economycore include type",
		Description: "An economycore file entry has a missing or unsupported type. " +
			"Use a supported CE include type or economycore for a nested include list.",
	},
	{
		Code:     MergeLoadFailed,
		Scope:    ScopeMerge,
		Severity: Error,
		Name:     "load-failed",
		Message:  "economycore load failed",
		Description: "An economycore file or include could not be read or merged. " +
			"Check the reported file and any conflicting definitions.",
	},
	{
		Code:     CrossRefMissingName,
		Scope:    ScopeCrossref,
		Severity: Warning,
		Name:     "missing-name",
		Message:  "unknown dictionary entry, preset or territory",
		Description: "An active CE reference has no matching definition in the supplied limits, presets or environment. " +
			"Check the spelling and the selected project baseline.",
	},
}

// byCode indexes immutable rule metadata.
var byCode = func() map[Code]int {
	out := make(map[Code]int, len(diagnosticCatalog))
	for i := range diagnosticCatalog {
		out[diagnosticCatalog[i].Code] = i
	}

	return out
}()

// Code identifies a stable CE diagnostic.
type Code uint32

// Severity is the default level for a CE rule.
type Severity string

// Spec describes a rule independently of the reporting frontend.
type Spec struct {
	Scope       string   // Scope groups rules by validation phase.
	Name        string   // Name is the stable rule identifier within its scope.
	Message     string   // Message summarizes the problem.
	Description string   // Description explains the rule and possible remedies.
	Severity    Severity // Severity is the default level for this code.
	Code        Code     // Code identifies the rule across reporting formats.
}

// Lookup returns the rule with the requested numeric code.
func Lookup(code Code) (Spec, bool) {
	i, ok := byCode[code]
	if !ok {
		return Spec{}, false
	}

	return diagnosticCatalog[i], true
}

// Catalog returns an independent copy of the CE rule list.
func Catalog() []Spec {
	return append([]Spec(nil), diagnosticCatalog...)
}

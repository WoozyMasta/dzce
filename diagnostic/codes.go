// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package diagnostic

const (
	// ScopeParse marks XML/JSON parsing diagnostics.
	ScopeParse string = "parse"

	// ScopeValidate marks XML shape and primitive validation diagnostics.
	ScopeValidate string = "validate"

	// ScopeSemantic marks CE semantic validation diagnostics.
	ScopeSemantic string = "semantic"

	// ScopeCrossref marks cross-file reference diagnostics.
	ScopeCrossref string = "crossref"

	// ScopeMerge marks include graph and merge diagnostics.
	ScopeMerge string = "merge"
)

const (
	// ParseInvalidXML reports malformed XML payload.
	ParseInvalidXML Code = 1001

	// ParseUnknownRoot reports unsupported XML root tag.
	ParseUnknownRoot Code = 1002

	// ParseInvalidJSON reports malformed JSON payload.
	ParseInvalidJSON Code = 1003

	// ParseInvalidContent reports a failure to decode a recognized non-XML/JSON format.
	ParseInvalidContent Code = 1004
)

const (
	// ValidateMissingRequiredAttr reports missing required XML attributes.
	ValidateMissingRequiredAttr Code = 2001

	// ValidateEmptyRequiredAttr reports empty required XML attributes.
	ValidateEmptyRequiredAttr Code = 2002

	// ValidateInvalidBool reports invalid boolean-like values.
	ValidateInvalidBool Code = 2003

	// ValidateInvalidIntRange reports invalid integer ranges.
	ValidateInvalidIntRange Code = 2004

	// ValidateUnknownEnum reports unsupported enum values.
	ValidateUnknownEnum Code = 2005

	// ValidateNumericRange reports values outside inclusive numeric bounds.
	ValidateNumericRange Code = 2006

	// ValidateInvalidLength reports arrays or strings with an unsupported length.
	ValidateInvalidLength Code = 2007

	// ValidateXMLNameCase reports CE names ignored due to incorrect XML casing.
	ValidateXMLNameCase Code = 2008

	// ValidateBroadcastTime reports a four-character time outside the HHMM clock format.
	ValidateBroadcastTime Code = 2009

	// ValidateUnknownXMLElement reports an unmodeled child in strict XML mode.
	ValidateUnknownXMLElement Code = 2010

	// ValidateUnknownXMLAttribute reports an unmodeled attribute in strict XML mode.
	ValidateUnknownXMLAttribute Code = 2011

	// ValidateUnexpectedXMLText reports text in an element-only container.
	ValidateUnexpectedXMLText Code = 2012

	// ValidateUnknownJSONKey reports a property absent from a modeled object.
	ValidateUnknownJSONKey Code = 2013

	// ValidateJSONKeyCase reports a key matched only by case folding.
	ValidateJSONKeyCase Code = 2014

	// ValidateDuplicateJSONKey reports a repeated key in one object.
	ValidateDuplicateJSONKey Code = 2015

	// ValidateJSONNull reports null where the model expects a typed value.
	ValidateJSONNull Code = 2016

	// ValidateDuplicateXMLElement reports a repeated non-list field.
	ValidateDuplicateXMLElement Code = 2017

	// ValidateEmptyXMLNumber reports an empty numeric field decoded as zero.
	ValidateEmptyXMLNumber Code = 2018
)

const (
	// TypesDuplicateName reports duplicate type names in one types.xml.
	TypesDuplicateName Code = 3001

	// TypesNominalNegative reports negative nominal in types.xml.
	TypesNominalNegative Code = 3002

	// TypesMinGreaterThanNominal reports min larger than nominal.
	TypesMinGreaterThanNominal Code = 3003

	// EventsInvalidLimitWindow reports potentially invalid min/max windows.
	EventsInvalidLimitWindow Code = 3004

	// SpawnableDuplicateChild reports duplicate child entries.
	SpawnableDuplicateChild Code = 3005

	// GlobalsInvalidTypeTag reports unsupported globals type tag.
	GlobalsInvalidTypeTag Code = 3102

	// GlobalsValueTypeMismatch reports globals value/type mismatch.
	GlobalsValueTypeMismatch Code = 3103

	// GlobalsOutOfRange reports globals value outside known range.
	GlobalsOutOfRange Code = 3104

	// EconomyCoreDuplicateDefaultName reports duplicate default name.
	EconomyCoreDuplicateDefaultName Code = 3202

	// EconomyCoreDefaultInvalidBool reports invalid bool default value.
	EconomyCoreDefaultInvalidBool Code = 3203

	// EconomyCoreDefaultOutOfRange reports invalid numeric default value.
	EconomyCoreDefaultOutOfRange Code = 3204

	// EconomyIncompleteSection reports incomplete economy section flags.
	EconomyIncompleteSection Code = 3301

	// TypesFlagsIncomplete reports incomplete `flags` block in types.xml.
	TypesFlagsIncomplete Code = 3302

	// TypesQuantityRange reports invalid quantmin/quantmax values.
	TypesQuantityRange Code = 3303

	// TypesQuantRange is deprecated alias of CodeTypesQuantityRange.
	TypesQuantRange Code = TypesQuantityRange

	// SpawnableDamageRange reports invalid damage min/max range.
	SpawnableDamageRange Code = 3304

	// SpawnableChanceRange reports invalid chance values.
	SpawnableChanceRange Code = 3305

	// EventsDuplicateName reports duplicate event names in one file.
	EventsDuplicateName Code = 3601

	// EventsFlagNonCanonical reports non-canonical event flags values.
	EventsFlagNonCanonical Code = 3604

	// EventsUnknownPosition reports unsupported event position token.
	EventsUnknownPosition Code = 3605

	// EventsUnknownLimit reports unsupported event limit token.
	EventsUnknownLimit Code = 3606

	// RandomPresetsDuplicateName reports duplicate preset name in file.
	RandomPresetsDuplicateName Code = 3702

	// RandomPresetsEmptyItems reports preset without items.
	RandomPresetsEmptyItems Code = 3703

	// CrossRefMissingType reports unresolved type reference.
	CrossRefMissingType Code = 4001

	// CrossRefMissingEvent reports unresolved event reference.
	CrossRefMissingEvent Code = 4002

	// MergeIncludeCycle reports economycore include cycle.
	MergeIncludeCycle Code = 4003

	// MergeMissingIncludeFile reports missing include target file.
	MergeMissingIncludeFile Code = 4004

	// MergeDuplicateTypeOverride reports duplicate type overrides.
	MergeDuplicateTypeOverride Code = 4005

	// MergeIncludePathEscape reports an include resolving outside the mission root.
	MergeIncludePathEscape Code = 4006

	// MergeUnknownIncludeType reports unsupported economycore file types.
	MergeUnknownIncludeType Code = 4007

	// MergeLoadFailed reports other failures to read or merge CE files.
	MergeLoadFailed Code = 4008

	// CrossRefMissingName reports an unresolved dictionary, preset or territory reference.
	CrossRefMissingName Code = 4009
)

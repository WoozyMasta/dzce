// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import "github.com/woozymasta/lintkit/lint"

const (
	// LintModule is stable lint module namespace for dzce rules.
	LintModule = "dzce"
)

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
	// CodeParseInvalidXML reports malformed XML payload.
	CodeParseInvalidXML lint.Code = 1001

	// CodeParseUnknownRoot reports unsupported XML root tag.
	CodeParseUnknownRoot lint.Code = 1002

	// CodeParseInvalidJSON reports malformed JSON payload.
	CodeParseInvalidJSON lint.Code = 1003

	// CodeParseInvalidContent reports a failure to decode a recognized non-XML/JSON format.
	CodeParseInvalidContent lint.Code = 1004
)

const (
	// CodeValidateMissingRequiredAttr reports missing required XML attributes.
	CodeValidateMissingRequiredAttr lint.Code = 2001

	// CodeValidateEmptyRequiredAttr reports empty required XML attributes.
	CodeValidateEmptyRequiredAttr lint.Code = 2002

	// CodeValidateInvalidBool reports invalid boolean-like values.
	CodeValidateInvalidBool lint.Code = 2003

	// CodeValidateInvalidIntRange reports invalid integer ranges.
	CodeValidateInvalidIntRange lint.Code = 2004

	// CodeValidateUnknownEnum reports unsupported enum values.
	CodeValidateUnknownEnum lint.Code = 2005

	// CodeValidateNumericRange reports values outside inclusive numeric bounds.
	CodeValidateNumericRange lint.Code = 2006

	// CodeValidateInvalidLength reports arrays or strings with an unsupported length.
	CodeValidateInvalidLength lint.Code = 2007

	// CodeValidateXMLNameCase reports CE names ignored due to incorrect XML casing.
	CodeValidateXMLNameCase lint.Code = 2008

	// CodeValidateBroadcastTime reports a four-character time outside the HHMM clock format.
	CodeValidateBroadcastTime lint.Code = 2009

	// CodeValidateUnknownXMLElement reports an unmodeled child in strict XML mode.
	CodeValidateUnknownXMLElement lint.Code = 2010

	// CodeValidateUnknownXMLAttribute reports an unmodeled attribute in strict XML mode.
	CodeValidateUnknownXMLAttribute lint.Code = 2011

	// CodeValidateUnexpectedXMLText reports text in an element-only container.
	CodeValidateUnexpectedXMLText lint.Code = 2012

	// CodeValidateUnknownJSONKey reports a property absent from a modeled object.
	CodeValidateUnknownJSONKey lint.Code = 2013

	// CodeValidateJSONKeyCase reports a key matched only by case folding.
	CodeValidateJSONKeyCase lint.Code = 2014

	// CodeValidateDuplicateJSONKey reports a repeated key in one object.
	CodeValidateDuplicateJSONKey lint.Code = 2015

	// CodeValidateJSONNull reports null where the model expects a typed value.
	CodeValidateJSONNull lint.Code = 2016

	// CodeValidateDuplicateXMLElement reports a repeated non-list field.
	CodeValidateDuplicateXMLElement lint.Code = 2017

	// CodeValidateEmptyXMLNumber reports an empty numeric field decoded as zero.
	CodeValidateEmptyXMLNumber lint.Code = 2018
)

const (
	// CodeTypesDuplicateName reports duplicate type names in one types.xml.
	CodeTypesDuplicateName lint.Code = 3001

	// CodeTypesNominalNegative reports negative nominal in types.xml.
	CodeTypesNominalNegative lint.Code = 3002

	// CodeTypesMinGreaterThanNominal reports min larger than nominal.
	CodeTypesMinGreaterThanNominal lint.Code = 3003

	// CodeEventsInvalidLimitWindow reports potentially invalid min/max windows.
	CodeEventsInvalidLimitWindow lint.Code = 3004

	// CodeSpawnableDuplicateChild reports duplicate child entries.
	CodeSpawnableDuplicateChild lint.Code = 3005

	// CodeGlobalsInvalidTypeTag reports unsupported globals type tag.
	CodeGlobalsInvalidTypeTag lint.Code = 3102

	// CodeGlobalsValueTypeMismatch reports globals value/type mismatch.
	CodeGlobalsValueTypeMismatch lint.Code = 3103

	// CodeGlobalsOutOfRange reports globals value outside known range.
	CodeGlobalsOutOfRange lint.Code = 3104

	// CodeEconomyCoreDuplicateDefaultName reports duplicate default name.
	CodeEconomyCoreDuplicateDefaultName lint.Code = 3202

	// CodeEconomyCoreDefaultInvalidBool reports invalid bool default value.
	CodeEconomyCoreDefaultInvalidBool lint.Code = 3203

	// CodeEconomyCoreDefaultOutOfRange reports invalid numeric default value.
	CodeEconomyCoreDefaultOutOfRange lint.Code = 3204

	// CodeEconomyIncompleteSection reports incomplete economy section flags.
	CodeEconomyIncompleteSection lint.Code = 3301

	// CodeTypesFlagsIncomplete reports incomplete `flags` block in types.xml.
	CodeTypesFlagsIncomplete lint.Code = 3302

	// CodeTypesQuantityRange reports invalid quantmin/quantmax values.
	CodeTypesQuantityRange lint.Code = 3303

	// CodeTypesQuantRange is deprecated alias of CodeTypesQuantityRange.
	CodeTypesQuantRange lint.Code = CodeTypesQuantityRange

	// CodeSpawnableDamageRange reports invalid damage min/max range.
	CodeSpawnableDamageRange lint.Code = 3304

	// CodeSpawnableChanceRange reports invalid chance values.
	CodeSpawnableChanceRange lint.Code = 3305

	// CodeEventsDuplicateName reports duplicate event names in one file.
	CodeEventsDuplicateName lint.Code = 3601

	// CodeEventsFlagNonCanonical reports non-canonical event flags values.
	CodeEventsFlagNonCanonical lint.Code = 3604

	// CodeEventsUnknownPosition reports unsupported event position token.
	CodeEventsUnknownPosition lint.Code = 3605

	// CodeEventsUnknownLimit reports unsupported event limit token.
	CodeEventsUnknownLimit lint.Code = 3606

	// CodeRandomPresetsDuplicateName reports duplicate preset name in file.
	CodeRandomPresetsDuplicateName lint.Code = 3702

	// CodeRandomPresetsEmptyItems reports preset without items.
	CodeRandomPresetsEmptyItems lint.Code = 3703

	// CodeCrossRefMissingType reports unresolved type reference.
	CodeCrossRefMissingType lint.Code = 4001

	// CodeCrossRefMissingEvent reports unresolved event reference.
	CodeCrossRefMissingEvent lint.Code = 4002

	// CodeMergeIncludeCycle reports economycore include cycle.
	CodeMergeIncludeCycle lint.Code = 4003

	// CodeMergeMissingIncludeFile reports missing include target file.
	CodeMergeMissingIncludeFile lint.Code = 4004

	// CodeMergeDuplicateTypeOverride reports duplicate type overrides.
	CodeMergeDuplicateTypeOverride lint.Code = 4005

	// CodeMergeIncludePathEscape reports an include resolving outside the mission root.
	CodeMergeIncludePathEscape lint.Code = 4006

	// CodeMergeUnknownIncludeType reports unsupported economycore file types.
	CodeMergeUnknownIncludeType lint.Code = 4007

	// CodeMergeLoadFailed reports other failures to read or merge CE files.
	CodeMergeLoadFailed lint.Code = 4008

	// CodeCrossRefMissingName reports an unresolved dictionary, preset or territory reference.
	CodeCrossRefMissingName lint.Code = 4009
)

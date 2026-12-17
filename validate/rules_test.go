// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package validate

import (
	"strings"
	"testing"

	"github.com/woozymasta/dzce"
	"github.com/woozymasta/dzce/diagnostic"
	"github.com/woozymasta/dzce/internal/testutil"
)

// TestBroadcastTimes checks clock boundaries, overnight windows and omitted defaults.
func TestBroadcastTimes(t *testing.T) {
	t.Parallel()

	const content = `{"schedulerSettings":{"periods":[
		{}, {"startTime":"0000"}, {"endTime":"2359"},
		{"startTime":"1745","endTime":"0600"},
		{"startTime":"0959","endTime":"1000"}
	]}}`

	result := Default.Bytes(dzce.KindUnknown, "cfgbunkerbroadcast.json", []byte(content))
	if result.Status != OK || len(result.Diagnostics) != 0 {
		t.Fatalf("unexpected broadcast diagnostics: %+v", result)
	}
}

// TestInvalidBroadcastTimes checks one warning per invalid field in source order.
func TestInvalidBroadcastTimes(t *testing.T) {
	t.Parallel()

	const content = `{"schedulerSettings":{"periods":[
		{"endTime":"2400","startTime":"1260"},
		{"startTime":"0a00","endTime":"１２３４"},
		{"startTime":"","endTime":"12345"},
		{"endTime":" 700","startTime":"700"}
	]}}`

	want := []struct {
		field string
		value string
		code  string
	}{
		{field: "[0].endTime", value: "2400", code: "DZCE2009"},
		{field: "[0].startTime", value: "1260", code: "DZCE2009"},
		{field: "[1].startTime", value: "0a00", code: "DZCE2009"},
		{field: "[1].endTime", value: "１２３４", code: "DZCE2009"},
		{field: "[2].startTime", value: "", code: "DZCE2007"},
		{field: "[2].endTime", value: "12345", code: "DZCE2007"},
		{field: "[3].endTime", value: " 700", code: "DZCE2009"},
		{field: "[3].startTime", value: "700", code: "DZCE2007"},
	}

	result := Default.Bytes(dzce.KindBunkerBroadcast, "schedule.json", []byte(content))
	if result.Status != OK || result.ErrorCount != 0 || len(result.Diagnostics) != len(want) {
		t.Fatalf("want %d broadcast warnings, got %+v", len(want), result)
	}

	for i, expected := range want {
		d := &result.Diagnostics[i]
		prefix := "$.schedulerSettings.periods" + expected.field + ": "

		if diagnostic.Token(d.Code) != expected.code || d.Severity != diagnostic.Warning ||
			!strings.HasPrefix(d.Message, prefix) ||
			content[d.Start.Offset:d.End.Offset] != `"`+expected.value+`"` {
			t.Errorf("want %s for %s, got %+v", expected.code, expected.field, d)
		}
	}
}

// TestAnalyzeLintContentUnknownRoot checks the diagnostic for an unrecognized XML root.
func TestAnalyzeLintContentUnknownRoot(t *testing.T) {
	t.Parallel()

	content := []byte(`<?xml version="1.0"?><config></config>`)
	diagnostics := analyzeLintDiagnostics("unknown.xml", content)

	if !testutil.HasCode(diagnostics, diagnostic.ParseUnknownRoot) {
		t.Fatalf(
			"expected %s code in diagnostics",
			diagnostic.Token(diagnostic.ParseUnknownRoot),
		)
	}
}

// TestAnalyzeLintContentJSONDecodeError checks the parse diagnostic for malformed gameplay JSON.
func TestAnalyzeLintContentJSONDecodeError(t *testing.T) {
	t.Parallel()

	diagnostics := analyzeLintDiagnostics("cfggameplay.json", []byte(`{"version":`))
	if !testutil.HasCode(diagnostics, diagnostic.ParseInvalidJSON) {
		t.Fatalf(
			"expected %s code in diagnostics",
			diagnostic.Token(diagnostic.ParseInvalidJSON),
		)
	}
}

// TestAnalyzeLintContentGlobalsTypeAndRange checks invalid type tags and numeric bounds.
func TestAnalyzeLintContentGlobalsTypeAndRange(t *testing.T) {
	t.Parallel()

	content := []byte(
		`<?xml version="1.0"?>
<variables>
	<var name="TimeLogin" type="0" value="-1"/>
	<var name="RespawnLimit" type="8" value="10"/>
</variables>`,
	)

	diagnostics := analyzeLintDiagnostics("db/globals.xml", content)
	if !testutil.HasCode(diagnostics, diagnostic.GlobalsOutOfRange) {
		t.Fatalf(
			"expected %s code in diagnostics",
			diagnostic.Token(diagnostic.GlobalsOutOfRange),
		)
	}

	if !testutil.HasCode(diagnostics, diagnostic.GlobalsInvalidTypeTag) {
		t.Fatalf(
			"expected %s code in diagnostics",
			diagnostic.Token(diagnostic.GlobalsInvalidTypeTag),
		)
	}
}

// TestAnalyzeLintContentEconomyCoreDuplicateDefaults checks repeated names in the defaults list.
func TestAnalyzeLintContentEconomyCoreDuplicateDefaults(t *testing.T) {
	t.Parallel()

	content := []byte(
		`<?xml version="1.0"?>
<economycore>
	<defaults>
		<default name="backup_period" value="60"/>
		<default name="backup_period" value="120"/>
	</defaults>
</economycore>`,
	)

	diagnostics := analyzeLintDiagnostics("cfgeconomycore.xml", content)
	if !testutil.HasCode(diagnostics, diagnostic.EconomyCoreDuplicateDefaultName) {
		t.Fatalf(
			"expected %s code in diagnostics",
			diagnostic.Token(diagnostic.EconomyCoreDuplicateDefaultName),
		)
	}
}

// TestAnalyzeLintContentEconomyCoreRange checks numeric bounds on economy defaults.
func TestAnalyzeLintContentEconomyCoreRange(t *testing.T) {
	t.Parallel()

	content := []byte(
		`<?xml version="1.0"?>
<economycore>
	<defaults>
		<default name="backup_period" value="5"/>
		<default name="dyn_smin" value="10"/>
		<default name="dyn_smax" value="2"/>
	</defaults>
</economycore>`,
	)

	diagnostics := analyzeLintDiagnostics("cfgeconomycore.xml", content)
	if !testutil.HasCode(diagnostics, diagnostic.EconomyCoreDefaultOutOfRange) {
		t.Fatalf(
			"expected %s code in diagnostics",
			diagnostic.Token(diagnostic.EconomyCoreDefaultOutOfRange),
		)
	}
}

// TestAnalyzeLintContentEconomySectionFlags guards against duplicate boolean diagnostics.
func TestAnalyzeLintContentEconomySectionFlags(t *testing.T) {
	t.Parallel()

	content := []byte(
		`<?xml version="1.0"?>
<economy>
	<dynamic init="1" load="1" respawn="1" save="1"/>
	<animals init="1" load="1" respawn="1" save="1"/>
	<zombies init="1" load="1" respawn="2" save="1"/>
	<vehicles init="1" load="1" respawn="1" save="1"/>
	<randoms init="1" load="1" respawn="1" save="1"/>
	<custom init="1" load="1" respawn="1" save="1"/>
	<building init="1" load="1" respawn="1" save="1"/>
</economy>`,
	)

	diagnostics := analyzeLintDiagnostics("db/economy.xml", content)
	if !testutil.HasCode(diagnostics, diagnostic.EconomyIncompleteSection) {
		t.Fatalf(
			"expected %s code in diagnostics",
			diagnostic.Token(diagnostic.EconomyIncompleteSection),
		)
	}

	if testutil.HasCode(diagnostics, diagnostic.ValidateInvalidBool) {
		t.Fatalf(
			"economy flag diagnostic must not be duplicated by generic bool code: %#v",
			diagnostics,
		)
	}
}

// TestDuplicateNamesMatchMergeKeys checks exact identifiers and ignores blank names.
func TestDuplicateNamesMatchMergeKeys(t *testing.T) {
	t.Parallel()

	tests := []struct {
		path    string
		content string
		code    diagnostic.Code
	}{
		{
			path: "types.xml",
			content: `<types>
				<type name="Apple"/><type name="apple"/><type name=" Apple"/><type name="Apple"/>
				<type name=" "/><type name=" "/>
			</types>`,
			code: diagnostic.TypesDuplicateName,
		},
		{
			path: "events.xml",
			content: `<events>
				<event name="A"/><event name="a"/><event name="A "/><event name="A"/>
			</events>`,
			code: diagnostic.EventsDuplicateName,
		},
		{
			path: "cfgspawnabletypes.xml",
			content: `<spawnabletypes><type name="T"><cargo>
				<item name="Rag"/><item name="rag"/><item name=" Rag"/><item name="Rag"/>
			</cargo></type></spawnabletypes>`,
			code: diagnostic.SpawnableDuplicateChild,
		},
	}

	for _, test := range tests {
		diagnostics := analyzeLintDiagnostics(test.path, []byte(test.content))
		if got := testutil.CountCode(diagnostics, test.code); got != 1 {
			t.Errorf("%s: got %d duplicate findings, want 1", test.path, got)
		}
	}
}

// TestAnalyzeLintContentTypesRules checks duplicate names, negative targets and quantity bounds.
func TestAnalyzeLintContentTypesRules(t *testing.T) {
	t.Parallel()

	content := []byte(
		`<?xml version="1.0"?>
<types>
	<type name="BandageDressing">
		<nominal>-1</nominal>
		<quantmin>101</quantmin>
		<quantmax>1</quantmax>
	</type>
	<type name="BandageDressing">
		<nominal>1</nominal>
		<quantmin>50</quantmin>
		<quantmax>40</quantmax>
	</type>
</types>`,
	)

	diagnostics := analyzeLintDiagnostics("db/types.xml", content)
	if !testutil.HasCode(diagnostics, diagnostic.TypesDuplicateName) {
		t.Fatalf(
			"expected %s code in diagnostics",
			diagnostic.Token(diagnostic.TypesDuplicateName),
		)
	}

	if !testutil.HasCode(diagnostics, diagnostic.TypesNominalNegative) {
		t.Fatalf(
			"expected %s code in diagnostics",
			diagnostic.Token(diagnostic.TypesNominalNegative),
		)
	}

	if !testutil.HasCode(diagnostics, diagnostic.TypesQuantityRange) {
		t.Fatalf(
			"expected %s code in diagnostics",
			diagnostic.Token(diagnostic.TypesQuantityRange),
		)
	}

	if testutil.HasCode(diagnostics, diagnostic.ValidateInvalidIntRange) {
		t.Fatalf(
			"quantity diagnostics must not be duplicated by generic range code: %#v",
			diagnostics,
		)
	}
}

// TestAnalyzeLintContentEventsRules checks duplicate names, flags, positions and limit modes.
func TestAnalyzeLintContentEventsRules(t *testing.T) {
	t.Parallel()

	content := []byte(
		`<?xml version="1.0"?>
<events>
	<event name="StaticHeliCrash" active="2">
		<position>invalid</position>
		<limit>invalid</limit>
		<flags deletable="1" init_random="2" remove_damaged="0"/>
	</event>
	<event name="StaticHeliCrash"/>
</events>`,
	)

	diagnostics := analyzeLintDiagnostics("db/events.xml", content)
	if !testutil.HasCode(diagnostics, diagnostic.EventsDuplicateName) {
		t.Fatalf(
			"expected %s code in diagnostics",
			diagnostic.Token(diagnostic.EventsDuplicateName),
		)
	}

	if !testutil.HasCode(diagnostics, diagnostic.EventsFlagNonCanonical) {
		t.Fatalf(
			"expected %s code in diagnostics",
			diagnostic.Token(diagnostic.EventsFlagNonCanonical),
		)
	}

	if !testutil.HasCode(diagnostics, diagnostic.EventsUnknownPosition) {
		t.Fatalf(
			"expected %s code in diagnostics",
			diagnostic.Token(diagnostic.EventsUnknownPosition),
		)
	}

	if !testutil.HasCode(diagnostics, diagnostic.EventsUnknownLimit) {
		t.Fatalf(
			"expected %s code in diagnostics",
			diagnostic.Token(diagnostic.EventsUnknownLimit),
		)
	}
}

// TestAnalyzeLintContentSpawnableRules checks damage bounds and child item chances.
func TestAnalyzeLintContentSpawnableRules(t *testing.T) {
	t.Parallel()

	content := []byte(
		`<?xml version="1.0"?>
<spawnabletypes>
	<type name="AmmoBox_556x45_20Rnd">
		<damage min="-0.1" max="1.2"/>
		<cargo chance="120">
			<item name="Rag" chance="-1"/>
		</cargo>
	</type>
</spawnabletypes>`,
	)

	diagnostics := analyzeLintDiagnostics("cfgspawnabletypes.xml", content)
	if !testutil.HasCode(diagnostics, diagnostic.SpawnableDamageRange) {
		t.Fatalf(
			"expected %s code in diagnostics",
			diagnostic.Token(diagnostic.SpawnableDamageRange),
		)
	}

	if !testutil.HasCode(diagnostics, diagnostic.SpawnableChanceRange) {
		t.Fatalf(
			"expected %s code in diagnostics",
			diagnostic.Token(diagnostic.SpawnableChanceRange),
		)
	}
}

// TestNestedItemDamage checks the same candidate tree in spawn rules and reusable presets.
func TestNestedItemDamage(t *testing.T) {
	t.Parallel()

	const items = `<item name="Bag">
		<damage min="0.9" max="0.1"/>
		<attachments>
			<item name="Pouch">
				<damage min="NaN"/>
				<cargo>
					<item name="Apple"><damage max="1.1"/></item>
					<item name="Pear"><damage min="0" max="1"/></item>
				</cargo>
			</item>
		</attachments>
	</item>`

	for _, test := range []struct {
		path    string
		content string
	}{
		{
			path:    "cfgspawnabletypes.xml",
			content: `<spawnabletypes><type name="Kit"><cargo>` + items + `</cargo></type></spawnabletypes>`,
		},
		{
			path:    "cfgrandompresets.xml",
			content: `<randompresets><attachments name="Kit">` + items + `</attachments></randompresets>`,
		},
	} {
		diagnostics := analyzeLintDiagnostics(test.path, []byte(test.content))
		if len(diagnostics) != 3 ||
			testutil.CountCode(diagnostics, diagnostic.SpawnableDamageRange) != 3 {
			t.Errorf(
				"%s: expected three damage warnings, got %+v",
				test.path, diagnostics,
			)

			continue
		}

		for i, name := range []string{"Bag", "Pouch", "Apple"} {
			message := diagnostics[i].Message
			if !strings.Contains(message, "Kit") ||
				!strings.Contains(message, name) {
				t.Errorf(
					"%s: missing owner or item %q in %q",
					test.path, name, message,
				)
			}
		}
	}
}

// TestAnalyzeLintContentSpawnableChanceModes distinguishes probabilities from percentage weights.
func TestAnalyzeLintContentSpawnableChanceModes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		content         string
		wantDiagnostics int
	}{
		{
			name: "probability values do not need to sum to one",
			content: `<spawnabletypes><type name="T1">
			<attachments chance="0.8">
				<item name="A" chance="0.3"/><item name="B" chance="0.2"/>
			</attachments>
		</type></spawnabletypes>`,
		},
		{
			name: "percentage weights totaling one hundred",
			content: `<spawnabletypes><type name="AKM">
			<attachments chance="1">
				<item name="A" chance="40"/><item name="B" chance="30"/>
				<item name="C" chance="20"/><item name="D" chance="5"/>
				<item name="E" chance="5"/>
			</attachments>
		</type></spawnabletypes>`,
		},
		{
			name: "unit weights count toward the total without implying mixed scales",
			content: `<spawnabletypes><type name="T1">
			<cargo chance="1">
				<item name="A" chance="98"/><item name="B" chance="1"/>
				<item name="C" chance="1"/>
			</cargo>
		</type></spawnabletypes>`,
		},
		{
			name: "mixed scales totaling one hundred are diagnosed",
			content: `<spawnabletypes><type name="T1">
			<cargo chance="0.5">
				<item name="A" chance="99"/><item name="B" chance="0.5"/>
				<item name="C" chance="0.5"/>
			</cargo>
		</type></spawnabletypes>`,
			wantDiagnostics: 1,
		},
		{
			name: "percentage weights with a minority fractional value",
			content: `<spawnabletypes><type name="T1">
			<cargo chance="0.5">
				<item name="A" chance="40"/><item name="B" chance="30"/>
				<item name="C" chance="29.5"/><item name="D" chance="0.5"/>
			</cargo>
		</type></spawnabletypes>`,
		},
		{
			name: "percentage weights with a non-one-hundred total",
			content: `<spawnabletypes><type name="T1">
			<cargo chance="0.5">
				<item name="A" chance="40"/><item name="B" chance="50"/>
			</cargo>
		</type></spawnabletypes>`,
			wantDiagnostics: 1,
		},
		{
			name: "percentage weight above one hundred",
			content: `<spawnabletypes><type name="T1">
			<cargo chance="0.5"><item name="A" chance="101"/></cargo>
		</type></spawnabletypes>`,
			wantDiagnostics: 1,
		},
		{
			name: "incomplete percentage weights skip total check",
			content: `<spawnabletypes><type name="T1">
			<cargo chance="0.5">
				<item name="A" chance="40"/><item name="B"/>
			</cargo>
		</type></spawnabletypes>`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			diagnostics := analyzeLintDiagnostics(
				"cfgspawnabletypes.xml",
				[]byte(test.content),
			)
			if got := testutil.CountCode(diagnostics, diagnostic.SpawnableChanceRange); got != test.wantDiagnostics {
				t.Fatalf(
					"chance diagnostics = %d, want %d; diagnostics: %#v",
					got, test.wantDiagnostics, diagnostics,
				)
			}
		})
	}
}

// TestAnalyzeLintContentSpawnableItemNaNChance checks that NaN triggers a range diagnostic.
func TestAnalyzeLintContentSpawnableItemNaNChance(t *testing.T) {
	t.Parallel()

	content := []byte(
		`<?xml version="1.0"?>
<spawnabletypes>
	<type name="T1">
		<attachments chance="1">
			<item name="A" chance="NaN"/>
		</attachments>
	</type>
</spawnabletypes>`,
	)

	diagnostics := analyzeLintDiagnostics("cfgspawnabletypes.xml", content)
	if !testutil.HasCode(diagnostics, diagnostic.SpawnableChanceRange) {
		t.Fatalf("expected %s code in diagnostics", diagnostic.Token(diagnostic.SpawnableChanceRange))
	}
}

// TestAnalyzeLintContentNonFiniteFloatValues checks range validation of non-finite numbers.
func TestAnalyzeLintContentNonFiniteFloatValues(t *testing.T) {
	t.Parallel()

	spawnable := analyzeLintDiagnostics(
		"cfgspawnabletypes.xml",
		[]byte(
			`<spawnabletypes><type name="T1"><damage min="NaN" max="1"/><cargo chance="NaN"/></type></spawnabletypes>`,
		),
	)
	if !testutil.HasCode(spawnable, diagnostic.SpawnableDamageRange) {
		t.Fatalf("expected non-finite damage diagnostic, got %#v", spawnable)
	}

	if !testutil.HasCode(spawnable, diagnostic.SpawnableChanceRange) {
		t.Fatalf("expected non-finite chance diagnostic, got %#v", spawnable)
	}

	globals := analyzeLintDiagnostics(
		"db/globals.xml",
		[]byte(`<variables><var name="LootDamageMin" type="1" value="NaN"/></variables>`),
	)
	if !testutil.HasCode(globals, diagnostic.GlobalsValueTypeMismatch) {
		t.Fatalf("expected non-finite globals diagnostic, got %#v", globals)
	}

	defaults := analyzeLintDiagnostics(
		"cfgeconomycore.xml",
		[]byte(`<economycore><defaults><default name="dyn_radius" value="NaN"/></defaults></economycore>`),
	)
	if !testutil.HasCode(defaults, diagnostic.EconomyCoreDefaultOutOfRange) {
		t.Fatalf("expected non-finite default diagnostic, got %#v", defaults)
	}
}

// TestAnalyzeLintContentValidateRequiredAttrs checks for missing required XML attributes.
func TestAnalyzeLintContentValidateRequiredAttrs(t *testing.T) {
	t.Parallel()

	content := []byte(
		`<?xml version="1.0"?>
<types>
	<type>
		<nominal>1</nominal>
	</type>
</types>`,
	)

	diagnostics := analyzeLintDiagnostics("db/types.xml", content)
	if !testutil.HasCode(diagnostics, diagnostic.ValidateMissingRequiredAttr) {
		t.Fatalf(
			"expected %s code in diagnostics",
			diagnostic.Token(diagnostic.ValidateMissingRequiredAttr),
		)
	}
}

// TestAnalyzeLintContentNewSemanticRules checks minimum counts and incomplete type flags.
func TestAnalyzeLintContentNewSemanticRules(t *testing.T) {
	t.Parallel()

	content := []byte(
		`<?xml version="1.0"?>
<types>
	<type name="ExampleType">
		<nominal>1</nominal>
		<min>2</min>
		<flags count_in_cargo="1"/>
	</type>
</types>`,
	)

	diagnostics := analyzeLintDiagnostics("db/types.xml", content)
	if !testutil.HasCode(diagnostics, diagnostic.TypesMinGreaterThanNominal) {
		t.Fatalf(
			"expected %s code in diagnostics",
			diagnostic.Token(diagnostic.TypesMinGreaterThanNominal),
		)
	}

	if !testutil.HasCode(diagnostics, diagnostic.TypesFlagsIncomplete) {
		t.Fatalf(
			"expected %s code in diagnostics",
			diagnostic.Token(diagnostic.TypesFlagsIncomplete),
		)
	}
}

// TestAnalyzeLintContentEconomyCoreUnknownAndBool checks for an invalid boolean default.
func TestAnalyzeLintContentEconomyCoreUnknownAndBool(t *testing.T) {
	t.Parallel()

	content := []byte(
		`<?xml version="1.0"?>
<economycore>
	<defaults>
		<default name="log_ce_startup" value="maybe"/>
	</defaults>
</economycore>`,
	)

	diagnostics := analyzeLintDiagnostics("cfgeconomycore.xml", content)
	if !testutil.HasCode(diagnostics, diagnostic.EconomyCoreDefaultInvalidBool) {
		t.Fatalf(
			"expected %s code in diagnostics",
			diagnostic.Token(diagnostic.EconomyCoreDefaultInvalidBool),
		)
	}
}

// TestAnalyzeLintContentEventsLimitWindow checks inconsistent event population bounds.
func TestAnalyzeLintContentEventsLimitWindow(t *testing.T) {
	t.Parallel()

	content := []byte(
		`<?xml version="1.0"?>
<events>
	<event name="E1">
		<nominal>1</nominal>
		<min>2</min>
		<max>1</max>
	</event>
</events>`,
	)

	diagnostics := analyzeLintDiagnostics("db/events.xml", content)
	if !testutil.HasCode(diagnostics, diagnostic.EventsInvalidLimitWindow) {
		t.Fatalf(
			"expected %s code in diagnostics",
			diagnostic.Token(diagnostic.EventsInvalidLimitWindow),
		)
	}
}

// TestAnalyzeLintContentEventsZeroSentinels allows zero as a nominal or maximum sentinel.
func TestAnalyzeLintContentEventsZeroSentinels(t *testing.T) {
	t.Parallel()

	content := []byte(
		`<?xml version="1.0"?>
<events>
	<event name="AnimalBear">
		<nominal>0</nominal>
		<min>5</min>
		<max>8</max>
	</event>
	<event name="StaticContainerLocked">
		<nominal>13</nominal>
		<min>11</min>
		<max>0</max>
	</event>
</events>`,
	)

	diagnostics := analyzeLintDiagnostics("db/events.xml", content)
	if testutil.HasCode(diagnostics, diagnostic.EventsInvalidLimitWindow) {
		t.Fatalf("zero sentinel values should not trigger limit-window diagnostics: %#v", diagnostics)
	}
}

// TestAnalyzeLintContentTypesZeroNominal skips the minimum comparison when nominal is zero.
func TestAnalyzeLintContentTypesZeroNominal(t *testing.T) {
	t.Parallel()

	content := []byte(
		`<?xml version="1.0"?>
<types>
	<type name="ExampleType">
		<nominal>0</nominal>
		<min>1</min>
	</type>
</types>`,
	)

	diagnostics := analyzeLintDiagnostics("db/types.xml", content)
	if testutil.HasCode(diagnostics, diagnostic.TypesMinGreaterThanNominal) {
		t.Fatalf("min > nominal should be ignored when nominal is zero: %#v", diagnostics)
	}
}

// TestAnalyzeLintContentSpawnableDuplicateChild checks duplicate items within a cargo list.
func TestAnalyzeLintContentSpawnableDuplicateChild(t *testing.T) {
	t.Parallel()

	content := []byte(
		`<?xml version="1.0"?>
<spawnabletypes>
	<type name="T1">
		<cargo chance="1">
			<item name="Rag" chance="1"/>
			<item name="Rag" chance="1"/>
		</cargo>
	</type>
</spawnabletypes>`,
	)

	diagnostics := analyzeLintDiagnostics("cfgspawnabletypes.xml", content)
	if !testutil.HasCode(diagnostics, diagnostic.SpawnableDuplicateChild) {
		t.Fatalf(
			"expected %s code in diagnostics",
			diagnostic.Token(diagnostic.SpawnableDuplicateChild),
		)
	}
}

// TestAnalyzeLintContentValidateCodes checks when specific diagnostics replace generic ones.
func TestAnalyzeLintContentValidateCodes(t *testing.T) {
	t.Parallel()

	eventsContent := []byte(
		`<?xml version="1.0"?>
<events>
	<event name="" active="2">
		<position>bad</position>
		<limit>bad</limit>
		<flags deletable="2"/>
	</event>
</events>`,
	)
	eventsDiagnostics := analyzeLintDiagnostics("db/events.xml", eventsContent)

	if !testutil.HasCode(eventsDiagnostics, diagnostic.ValidateEmptyRequiredAttr) {
		t.Fatalf(
			"expected %s code in diagnostics",
			diagnostic.Token(diagnostic.ValidateEmptyRequiredAttr),
		)
	}

	if !testutil.HasCode(eventsDiagnostics, diagnostic.EventsFlagNonCanonical) {
		t.Fatalf(
			"expected %s code in diagnostics",
			diagnostic.Token(diagnostic.EventsFlagNonCanonical),
		)
	}

	if !testutil.HasCode(eventsDiagnostics, diagnostic.EventsUnknownPosition) ||
		!testutil.HasCode(eventsDiagnostics, diagnostic.EventsUnknownLimit) {
		t.Fatalf("expected specialized enum diagnostics in diagnostics")
	}

	if testutil.HasCode(eventsDiagnostics, diagnostic.ValidateInvalidBool) ||
		testutil.HasCode(eventsDiagnostics, diagnostic.ValidateUnknownEnum) {
		t.Fatalf("specific event diagnostics must not be duplicated by generic codes: %#v", eventsDiagnostics)
	}

	typesContent := []byte(
		`<?xml version="1.0"?>
<types>
	<type name="A">
		<nominal>-1</nominal>
	</type>
</types>`,
	)
	typesDiagnostics := analyzeLintDiagnostics("db/types.xml", typesContent)

	if !testutil.HasCode(typesDiagnostics, diagnostic.TypesNominalNegative) {
		t.Fatalf(
			"expected %s code in diagnostics",
			diagnostic.Token(diagnostic.TypesNominalNegative),
		)
	}

	if testutil.HasCode(typesDiagnostics, diagnostic.ValidateInvalidIntRange) {
		t.Fatalf("nominal diagnostic must not be duplicated by generic range code: %#v", typesDiagnostics)
	}

	minDiagnostics := analyzeLintDiagnostics(
		"db/types.xml",
		[]byte(`<types><type name="A"><min>-1</min></type></types>`),
	)
	if !testutil.HasCode(minDiagnostics, diagnostic.ValidateInvalidIntRange) {
		t.Fatalf("expected generic range code for negative min: %#v", minDiagnostics)
	}
}

// TestAnalyzeLintContentRandomPresetsRules checks repeated preset names and presets without items.
func TestAnalyzeLintContentRandomPresetsRules(t *testing.T) {
	t.Parallel()

	content := []byte(
		`<?xml version="1.0"?>
<randompresets>
	<cargo name="p1">
		<item name="Rag" chance="1"/>
	</cargo>
	<cargo name="p1"/>
	<attachments name="a1"/>
</randompresets>`,
	)

	diagnostics := analyzeLintDiagnostics("cfgrandompresets.xml", content)
	if !testutil.HasCode(diagnostics, diagnostic.RandomPresetsDuplicateName) {
		t.Fatalf(
			"expected %s code in diagnostics",
			diagnostic.Token(diagnostic.RandomPresetsDuplicateName),
		)
	}

	if !testutil.HasCode(diagnostics, diagnostic.RandomPresetsEmptyItems) {
		t.Fatalf(
			"expected %s code in diagnostics",
			diagnostic.Token(diagnostic.RandomPresetsEmptyItems),
		)
	}
}

// TestAnalyzeLintContentSchemaConstraints checks bounds, enums and vector lengths in JSON.
func TestAnalyzeLintContentSchemaConstraints(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		path     string
		content  string
		wantCode diagnostic.Code
	}{
		{
			name:     "gameplay numeric minimum",
			path:     "cfggameplay.json",
			content:  `{"PlayerData":{"MovementData":{"timeToSprint":0}}}`,
			wantCode: diagnostic.ValidateNumericRange,
		},
		{
			name:     "gameplay enum",
			path:     "cfggameplay.json",
			content:  `{"PlayerData":{"WeaponObstructionData":{"staticMode":3}}}`,
			wantCode: diagnostic.ValidateUnknownEnum,
		},
		{
			name:     "gameplay fixed array length",
			path:     "cfggameplay.json",
			content:  `{"WorldsData":{"environmentMinTemps":[1]}}`,
			wantCode: diagnostic.ValidateInvalidLength,
		},
		{
			name:     "underground trigger vector length",
			path:     "cfgundergroundtriggers.json",
			content:  `{"Triggers":[{"Position":[1,2]}]}`,
			wantCode: diagnostic.ValidateInvalidLength,
		},
		{
			name:     "underground accommodation range",
			path:     "cfgundergroundtriggers.json",
			content:  `{"Triggers":[{"EyeAccommodation":1.1}]}`,
			wantCode: diagnostic.ValidateNumericRange,
		},
		{
			name:     "effect area position length",
			path:     "cfgeffectarea.json",
			content:  `{"Areas":[{"Data":{"Pos":[1,2]}}]}`,
			wantCode: diagnostic.ValidateInvalidLength,
		},
		{
			name:     "bunker setting range",
			path:     "cfgbunkerbroadcast.json",
			content:  `{"bunkerSettings":{"numberOfActive":31}}`,
			wantCode: diagnostic.ValidateInvalidIntRange,
		},
		{
			name:     "object spawner position length",
			path:     "object-spawner.json",
			content:  `{"Objects":[{"pos":[1,2]}]}`,
			wantCode: diagnostic.ValidateInvalidLength,
		},
		{
			name:     "bunker broadcast time length",
			path:     "cfgbunkerbroadcast.json",
			content:  `{"schedulerSettings":{"periods":[{"startTime":"700","endTime":"1200"}]}}`,
			wantCode: diagnostic.ValidateInvalidLength,
		},
		{
			name:     "gear preset minimum weight",
			path:     "gameplay-gear-presets.json",
			content:  `[{"spawnWeight":0}]`,
			wantCode: diagnostic.ValidateInvalidIntRange,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			diagnostics := analyzeLintDiagnostics(test.path, []byte(test.content))
			if !testutil.HasCode(diagnostics, test.wantCode) {
				t.Fatalf("expected %s in diagnostics, got %#v", diagnostic.Token(test.wantCode), diagnostics)
			}
		})
	}
}

// TestAnalyzeLintContentEconomyCoreStringEnums checks reportMemoryLOD and act independently.
func TestAnalyzeLintContentEconomyCoreStringEnums(t *testing.T) {
	t.Parallel()

	diagnostics := analyzeLintDiagnostics(
		"cfgeconomycore.xml",
		[]byte(
			`<economycore><classes><rootclass name="ItemBase" reportMemoryLOD="sometimes" act="zombie"/></classes></economycore>`,
		),
	)
	if got := testutil.CountCode(diagnostics, diagnostic.ValidateUnknownEnum); got != 2 {
		t.Fatalf("economycore enum diagnostics = %d, want 2; diagnostics: %#v", got, diagnostics)
	}
}

// TestAnalyzeLintContentGearPresetBounds checks nested quickbar slots and spawn weights.
func TestAnalyzeLintContentGearPresetBounds(t *testing.T) {
	t.Parallel()

	diagnostics := analyzeLintDiagnostics(
		"gameplay-gear-presets.json",
		[]byte(`[{
  "attachmentSlotItemSets": [{
    "discreteItemSets": [{
      "quickBarSlot": -2,
      "complexChildrenTypes": [{
        "quickBarSlot": -2
      }]
    }]
  }],
  "discreteUnsortedItemSets": [{
    "spawnWeight": 0
  }]
}]`),
	)
	if got := testutil.CountCode(diagnostics, diagnostic.ValidateInvalidIntRange); got != 3 {
		t.Fatalf("gear preset bound diagnostics = %d, want 3; diagnostics: %#v", got, diagnostics)
	}
}

// TestAnalyzeLintContentObjectSpawnerOptionalYPR distinguishes empty and incomplete rotations.
func TestAnalyzeLintContentObjectSpawnerOptionalYPR(t *testing.T) {
	t.Parallel()

	for _, ypr := range []string{"[]", "[1,2,3]"} {
		diagnostics := analyzeLintDiagnostics(
			"object-spawner.json",
			[]byte(`{"Objects":[{"pos":[1,2,3],"ypr":`+ypr+`}]}`),
		)
		if testutil.HasCode(diagnostics, diagnostic.ValidateInvalidLength) {
			t.Errorf("valid ypr %s produced length diagnostic: %#v", ypr, diagnostics)
		}
	}

	diagnostics := analyzeLintDiagnostics(
		"object-spawner.json",
		[]byte(`{"Objects":[{"pos":[1,2,3],"ypr":[1,2]}]}`),
	)
	if !testutil.HasCode(diagnostics, diagnostic.ValidateInvalidLength) {
		t.Fatalf("expected invalid optional YPR vector length: %#v", diagnostics)
	}
}

// TestAnalyzeLintContentSchemaConstraintsInXML checks message constraints and weather toggles.
func TestAnalyzeLintContentSchemaConstraintsInXML(t *testing.T) {
	t.Parallel()

	messages := analyzeLintDiagnostics(
		"db/messages.xml",
		[]byte(`<messages>
	<message>
		<deadline>-1</deadline>
		<shutdown>2</shutdown>
		<delay>-1</delay>
		<repeat>-2</repeat>
		<onconnect>3</onconnect>
</message></messages>`),
	)
	if got := testutil.CountCode(messages, diagnostic.ValidateInvalidIntRange); got != 3 {
		t.Fatalf("message range diagnostics = %d, want 3; diagnostics: %#v", got, messages)
	}

	if got := testutil.CountCode(messages, diagnostic.ValidateUnknownEnum); got != 2 {
		t.Fatalf("message enum diagnostics = %d, want 2; diagnostics: %#v", got, messages)
	}

	weather := analyzeLintDiagnostics(
		"cfgweather.xml",
		[]byte(`<weather reset="2" enable="1"></weather>`),
	)
	if !testutil.HasCode(weather, diagnostic.ParseInvalidXML) {
		t.Fatalf("expected decoder to reject unsupported weather toggle: %#v", weather)
	}
}

// TestAnalyzeLintContentRandomPresetChance covers nested probabilities and candidate weights.
func TestAnalyzeLintContentRandomPresetChance(t *testing.T) {
	t.Parallel()

	invalid := analyzeLintDiagnostics(
		"cfgrandompresets.xml",
		[]byte(`<randompresets><cargo name="p" chance="1.1"><item name="A" chance="-0.1"/></cargo></randompresets>`),
	)
	if got := testutil.CountCode(invalid, diagnostic.SpawnableChanceRange); got != 2 {
		t.Fatalf("random preset chance diagnostics = %d, want 2; diagnostics: %#v", got, invalid)
	}

	validWeight := analyzeLintDiagnostics(
		"cfgrandompresets.xml",
		[]byte(`<randompresets><cargo name="p"><item name="A" chance="1.2"/></cargo></randompresets>`),
	)
	if testutil.HasCode(validWeight, diagnostic.SpawnableChanceRange) {
		t.Fatalf("unbounded candidate chance was rejected: %#v", validWeight)
	}

	nested := analyzeLintDiagnostics(
		"cfgspawnabletypes.xml",
		[]byte(`<spawnabletypes>
	<type name="T">
		<cargo chance="0.5">
			<item name="A" chance="0.5">
				<cargo chance="1.1">
					<item name="B" chance="-0.1"/>
				</cargo>
			</item>
		</cargo>
	</type>
</spawnabletypes>`),
	)
	if got := testutil.CountCode(nested, diagnostic.SpawnableChanceRange); got != 2 {
		t.Fatalf("nested chance diagnostics = %d, want 2; diagnostics: %#v", got, nested)
	}
}

// TestNumericDefaults distinguishes malformed numbers
// from unknown defaults and empty required attributes.
func TestNumericDefaults(t *testing.T) {
	t.Parallel()

	const input = `<economycore><defaults>
    <default name="backup_count" value="abc"/>
    <default name="dyn_smin" value="1e999"/>
    <default name="dyn_smax" value="2"/>
    <default name="mod_setting" value="custom"/>
    <default name="dyn_radius" value=""/>
</defaults></economycore>`

	ds := analyzeLintDiagnostics("cfgeconomycore.xml", []byte(input))

	if len(ds) != 3 || testutil.CountCode(ds, diagnostic.ValidateEmptyRequiredAttr) != 1 {
		t.Fatal(ds)
	}

	for i, want := range []string{"abc", "1e999"} {
		d := ds[i]
		if d.Code != diagnostic.EconomyCoreDefaultOutOfRange ||
			input[d.Start.Offset:d.End.Offset] != want {
			t.Fatal(d)
		}
	}
}

// analyzeLintDiagnostics keeps individual rule tests focused on finding contents.
func analyzeLintDiagnostics(path string, data []byte) []diagnostic.Finding {
	return Default.Bytes(dzce.KindUnknown, path, data).Diagnostics
}

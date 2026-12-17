// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package project

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/woozymasta/dzce"
	"github.com/woozymasta/dzce/diagnostic"
	"github.com/woozymasta/dzce/internal/testutil"
	"github.com/woozymasta/dzce/model"
	"github.com/woozymasta/dzce/validate"
)

// TestGameplayOverlay checks that every top-level branch participates in the merge.
func TestGameplayOverlay(t *testing.T) {
	t.Parallel()

	base, patch := &model.GameplayFile{}, &model.GameplayFile{}
	for _, f := range reflect.ValueOf(patch).Elem().Fields() {
		f.Set(reflect.New(f.Type().Elem()))
	}

	if _, err := mergeGameplayValue(base, patch); err != nil {
		t.Fatal(err)
	}

	if *base != *patch {
		t.Fatalf("lost gameplay branch: got %+v, want %+v", base, patch)
	}

	if _, err := mergeGameplayValue(base, &model.GameplayFile{}); err != nil || *base != *patch {
		t.Fatalf("empty overlay changed gameplay: %+v, %v", base, err)
	}
}

// TestKindFromEconomyCoreType checks the mapping from include type labels to document kinds.
func TestKindFromEconomyCoreType(t *testing.T) {
	tests := []struct {
		value string
		want  dzce.Kind
	}{
		{value: "types", want: dzce.KindTypes},
		{value: "events", want: dzce.KindEvents},
		{value: "economy", want: dzce.KindEconomy},
		{value: "globals", want: dzce.KindGlobals},
		{value: "messages", want: dzce.KindMessages},
		{value: "spawnabletypes", want: dzce.KindSpawnableTypes},
		{value: "cfgspawnabletypes", want: dzce.KindSpawnableTypes},
		{value: "economycore", want: dzce.KindEconomyCore},
		{value: "cfgeconomycore", want: dzce.KindEconomyCore},
		{value: "unknown", want: dzce.KindUnknown},
	}

	for _, tc := range tests {
		t.Run(tc.value, func(t *testing.T) {
			if got := dzce.KindFromEconomyCoreType(tc.value); got != tc.want {
				t.Fatalf(
					"KindFromEconomyCoreType(%q) = %q, want %q",
					tc.value,
					got,
					tc.want,
				)
			}
		})
	}
}

// TestLoadMergedEconomyCore checks the source count and merged data across the include tree.
func TestLoadMergedEconomyCore(t *testing.T) {
	path := filepath.Join("..", "testdata", "merge", "main", "cfgeconomycore.xml")

	result, err := LoadMergedEconomyCore(path)
	if err != nil {
		t.Fatalf("LoadMergedEconomyCore(%s) error: %v", path, err)
	}

	if len(result.Sources) != 5 {
		t.Fatalf("sources count = %d, want 5", len(result.Sources))
	}

	rawTypes, ok := result.Get(dzce.KindTypes)
	if !ok {
		t.Fatal("merged types are missing")
	}

	typesDoc, ok := rawTypes.(*model.TypesFile)
	if !ok {
		t.Fatalf("types value type = %T, want *TypesFile", rawTypes)
	}

	if len(typesDoc.Types) != 2 {
		t.Fatalf("merged types count = %d, want 2", len(typesDoc.Types))
	}

	rawEvents, ok := result.Get(dzce.KindEvents)
	if !ok {
		t.Fatal("merged events are missing")
	}

	eventsDoc, ok := rawEvents.(*model.EventsFile)
	if !ok {
		t.Fatalf("events value type = %T, want *EventsFile", rawEvents)
	}

	if len(eventsDoc.Events) != 1 {
		t.Fatalf("merged events count = %d, want 1", len(eventsDoc.Events))
	}

	rawMessages, ok := result.Get(dzce.KindMessages)
	if !ok {
		t.Fatal("merged messages are missing")
	}

	messagesDoc, ok := rawMessages.(*model.MessagesFile)
	if !ok {
		t.Fatalf("messages value type = %T, want *MessagesFile", rawMessages)
	}

	if len(messagesDoc.Messages) != 2 {
		t.Fatalf("merged messages count = %d, want 2", len(messagesDoc.Messages))
	}
}

// TestLoadMergedEconomyCoreRejectsIncludeEscape checks both loading and cross-file diagnostics.
func TestLoadMergedEconomyCoreRejectsIncludeEscape(t *testing.T) {
	root := t.TempDir()
	mission := filepath.Join(root, "mission")

	if err := os.Mkdir(mission, 0o700); err != nil {
		t.Fatalf("create mission root: %v", err)
	}

	corePath := filepath.Join(mission, "cfgeconomycore.xml")
	core := `<economycore><ce folder=".."><file name="outside.xml" type="types" /></ce></economycore>`

	if err := os.WriteFile(corePath, []byte(core), 0o600); err != nil {
		t.Fatalf("write economycore: %v", err)
	}

	if err := os.WriteFile(filepath.Join(root, "outside.xml"), []byte(`<types/>`), 0o600); err != nil {
		t.Fatalf("write outside include: %v", err)
	}

	if _, err := LoadMergedEconomyCore(corePath); !errors.Is(err, ErrEconomyCoreIncludeEscape) {
		t.Fatalf("LoadMergedEconomyCore() error = %v, want include root escape", err)
	}

	diagnostics := ValidateEconomyCore(corePath, validate.Default)
	if len(diagnostics) != 1 || !testutil.HasCode(diagnostics, diagnostic.MergeIncludePathEscape) {
		t.Fatalf("cross-file diagnostics = %+v, want include path escape", diagnostics)
	}
}

// TestLoadMergedEconomyCoreIncludeOrderPriority checks that later overrides retain omitted fields.
func TestLoadMergedEconomyCoreIncludeOrderPriority(t *testing.T) {
	root := resolvedTempDir(t)
	corePath := filepath.Join(root, "cfgeconomycore.xml")
	firstPath := filepath.Join(root, "first_types.xml")
	secondPath := filepath.Join(root, "second_types.xml")

	corePayload := `<?xml version="1.0" encoding="UTF-8" standalone="yes" ?>
<economycore>
    <ce folder=".">
        <file name="first_types.xml" type="types" />
        <file name="second_types.xml" type="types" />
    </ce>
</economycore>`
	firstPayload := `<?xml version="1.0" encoding="UTF-8" standalone="yes" ?>
<types>
    <type name="ItemA">
        <nominal>1</nominal>
        <lifetime>300</lifetime>
        <restock>60</restock>
    </type>
</types>`
	secondPayload := `<?xml version="1.0" encoding="UTF-8" standalone="yes" ?>
<types>
    <type name="ItemA">
        <nominal>9</nominal>
    </type>
</types>`

	if err := os.WriteFile(corePath, []byte(corePayload), 0o600); err != nil {
		t.Fatalf("WriteFile(%s) error: %v", corePath, err)
	}

	if err := os.WriteFile(firstPath, []byte(firstPayload), 0o600); err != nil {
		t.Fatalf("WriteFile(%s) error: %v", firstPath, err)
	}

	if err := os.WriteFile(secondPath, []byte(secondPayload), 0o600); err != nil {
		t.Fatalf("WriteFile(%s) error: %v", secondPath, err)
	}

	result, err := LoadMergedEconomyCore(corePath)
	if err != nil {
		t.Fatalf("LoadMergedEconomyCore(%s) error: %v", corePath, err)
	}

	if len(result.Sources) != 2 {
		t.Fatalf("sources count = %d, want 2", len(result.Sources))
	}

	for i, want := range []string{firstPath, secondPath} {
		if got := result.Sources[i].Path; got != want {
			t.Fatalf("Sources[%d].Path = %q, want %q", i, got, want)
		}
	}

	rawTypes, ok := result.Get(dzce.KindTypes)
	if !ok {
		t.Fatal("merged types are missing")
	}

	typesDoc, ok := rawTypes.(*model.TypesFile)
	if !ok {
		t.Fatalf("types value type = %T, want *TypesFile", rawTypes)
	}

	if len(typesDoc.Types) != 1 {
		t.Fatalf("merged types count = %d, want 1", len(typesDoc.Types))
	}

	if typesDoc.Types[0].Nominal == nil || *typesDoc.Types[0].Nominal != 9 {
		t.Fatalf("later include should override earlier nominal value")
	}

	if typesDoc.Types[0].Lifetime == nil || *typesDoc.Types[0].Lifetime != 300 {
		t.Fatalf("fields missing in later include should stay from earlier include")
	}
}

// TestLoadMergedEconomyCoreUnknownType expects ErrUnknownFileKind for unsupported include types.
func TestLoadMergedEconomyCoreUnknownType(t *testing.T) {
	path := filepath.Join(
		"..", "testdata",
		"merge",
		"negative_unknown_type",
		"cfgeconomycore.xml",
	)

	_, err := LoadMergedEconomyCore(path)
	if err == nil {
		t.Fatalf("LoadMergedEconomyCore(%s) expected error", path)
	}

	if !errors.Is(err, dzce.ErrUnknownFileKind) {
		t.Fatalf("error = %v, want ErrUnknownFileKind", err)
	}
}

// TestLoadMergedEconomyCoreRelaxedByKind checks direct kind lookup for nonstandard include types.
func TestLoadMergedEconomyCoreRelaxedByKind(t *testing.T) {
	root := t.TempDir()
	corePath := filepath.Join(root, "cfgeconomycore.xml")
	payloadPath := filepath.Join(root, "my_spawn_data.json")

	corePayload := `<?xml version="1.0" encoding="UTF-8" standalone="yes" ?>
<economycore>
    <ce folder=".">
        <file name="my_spawn_data.json" type="objectspawner" />
    </ce>
</economycore>`
	jsonPayload := `{
    "Objects": [
        {
            "name": "Land_Wall_Gate_FenR",
            "pos": [8406.5, 107.7, 12782.3],
            "ypr": [0.0, 0.0, 0.0]
        }
    ]
}`

	if err := os.WriteFile(corePath, []byte(corePayload), 0o600); err != nil {
		t.Fatalf("WriteFile(%s) error: %v", corePath, err)
	}

	if err := os.WriteFile(payloadPath, []byte(jsonPayload), 0o600); err != nil {
		t.Fatalf("WriteFile(%s) error: %v", payloadPath, err)
	}

	_, strictErr := LoadMergedEconomyCore(corePath)
	if strictErr == nil {
		t.Fatalf("LoadMergedEconomyCore(%s) expected strict unknown type error", corePath)
	}

	if !errors.Is(strictErr, dzce.ErrUnknownFileKind) {
		t.Fatalf("strict error = %v, want ErrUnknownFileKind", strictErr)
	}

	result, err := LoadMergedEconomyCoreWithOptions(corePath, MergeOptions{
		RelaxedIncludeTypes: true,
	})
	if err != nil {
		t.Fatalf("LoadMergedEconomyCoreWithOptions(%s) error: %v", corePath, err)
	}

	raw, ok := result.Get(dzce.KindObjectSpawner)
	if !ok {
		t.Fatal("merged object spawner payload is missing")
	}

	doc, ok := raw.(*model.ObjectSpawnerFile)
	if !ok {
		t.Fatalf("object spawner value type = %T, want *ObjectSpawnerFile", raw)
	}

	if len(doc.Objects) != 1 {
		t.Fatalf("object count = %d, want 1", len(doc.Objects))
	}
}

// TestLoadMergedEconomyCoreRelaxedByFilename checks fallback to the file name for unknown types.
func TestLoadMergedEconomyCoreRelaxedByFilename(t *testing.T) {
	root := t.TempDir()
	corePath := filepath.Join(root, "cfgeconomycore.xml")
	payloadPath := filepath.Join(root, "cfgundergroundtriggers.json")

	corePayload := `<?xml version="1.0" encoding="UTF-8" standalone="yes" ?>
<economycore>
    <ce folder=".">
        <file name="cfgundergroundtriggers.json" type="mystery" />
    </ce>
</economycore>`
	jsonPayload := `{
    "Triggers": [
        {
            "Position": [735.0, 533.7, 1229.1],
            "Orientation": [0.0, 0.0, 0.0],
            "Size": [15.0, 5.6, 10.8],
            "EyeAccommodation": 0.0
        }
    ]
}`

	if err := os.WriteFile(corePath, []byte(corePayload), 0o600); err != nil {
		t.Fatalf("WriteFile(%s) error: %v", corePath, err)
	}

	if err := os.WriteFile(payloadPath, []byte(jsonPayload), 0o600); err != nil {
		t.Fatalf("WriteFile(%s) error: %v", payloadPath, err)
	}

	result, err := LoadMergedEconomyCoreWithOptions(corePath, MergeOptions{
		RelaxedIncludeTypes: true,
	})
	if err != nil {
		t.Fatalf("LoadMergedEconomyCoreWithOptions(%s) error: %v", corePath, err)
	}

	raw, ok := result.Get(dzce.KindUndergroundTriggers)
	if !ok {
		t.Fatal("merged underground payload is missing")
	}

	doc, ok := raw.(*model.UndergroundTriggersFile)
	if !ok {
		t.Fatalf(
			"underground value type = %T, want *UndergroundTriggersFile",
			raw,
		)
	}

	if len(doc.Triggers) != 1 {
		t.Fatalf("trigger count = %d, want 1", len(doc.Triggers))
	}
}

// TestLoadMergedEconomyCoreCycle checks that recursive includes stop the merge.
func TestLoadMergedEconomyCoreCycle(t *testing.T) {
	root := t.TempDir()
	aPath := filepath.Join(root, "a.xml")
	bPath := filepath.Join(root, "b.xml")

	aPayload := `<?xml version="1.0" encoding="UTF-8" standalone="yes" ?>
<economycore>
    <ce folder=".">
        <file name="b.xml" type="economycore" />
    </ce>
</economycore>`
	bPayload := `<?xml version="1.0" encoding="UTF-8" standalone="yes" ?>
<economycore>
    <ce folder=".">
        <file name="a.xml" type="economycore" />
    </ce>
</economycore>`

	if err := os.WriteFile(aPath, []byte(aPayload), 0o600); err != nil {
		t.Fatalf("WriteFile(%s) error: %v", aPath, err)
	}

	if err := os.WriteFile(bPath, []byte(bPayload), 0o600); err != nil {
		t.Fatalf("WriteFile(%s) error: %v", bPath, err)
	}

	_, err := LoadMergedEconomyCore(aPath)
	if err == nil {
		t.Fatalf("LoadMergedEconomyCore(%s) expected cycle error", aPath)
	}

	if !errors.Is(err, ErrEconomyCoreCycle) {
		t.Fatalf("error = %v, want ErrEconomyCoreCycle", err)
	}
}

// TestMergeTypesValueOverridesByName checks that overrides retain omitted tags.
func TestMergeTypesValueOverridesByName(t *testing.T) {
	current := &model.TypesFile{
		Types: []model.TypeDef{
			{
				Name:    "AK101",
				Nominal: new(2),
				Usages:  []model.NamedRef{{Name: "Military"}},
				Tags:    []model.NamedRef{{Name: "shelves"}},
			},
		},
	}
	incoming := &model.TypesFile{
		Types: []model.TypeDef{
			{
				Name:    "AK101",
				Nominal: new(8),
				Usages:  []model.NamedRef{{Name: "Police"}},
			},
		},
	}

	mergedRaw, err := mergeKindValue(dzce.KindTypes, current, incoming)
	if err != nil {
		t.Fatalf("mergeTypesValue() error: %v", err)
	}

	merged, ok := mergedRaw.(*model.TypesFile)
	if !ok {
		t.Fatalf("merged value type = %T, want *TypesFile", mergedRaw)
	}

	if len(merged.Types) != 1 {
		t.Fatalf("merged types count = %d, want 1", len(merged.Types))
	}

	if merged.Types[0].Nominal == nil || *merged.Types[0].Nominal != 8 {
		t.Fatalf("merged nominal mismatch")
	}

	if len(merged.Types[0].Usages) != 1 || merged.Types[0].Usages[0].Name != "Police" {
		t.Fatalf("merged usages mismatch")
	}

	if len(merged.Types[0].Tags) != 1 || merged.Types[0].Tags[0].Name != "shelves" {
		t.Fatalf("merged tags should remain unchanged when incoming tags are empty")
	}
}

// TestMergeSpawnableTypesValueOverridesByName checks flag resets and cargo replacement.
func TestMergeSpawnableTypesValueOverridesByName(t *testing.T) {
	current := &model.SpawnableTypesFile{
		Types: []model.SpawnableTypeDef{
			{
				Name:    "FirstAidKit",
				Hoarder: &model.EmptyElement{},
				Tags:    []model.NamedRef{{Name: "medical"}},
				Cargo:   []model.SpawnableCargo{{Chance: new(1.0)}},
				Attachments: []model.SpawnableAttachment{
					{Items: []model.SpawnableItem{{Name: "BandageDressing"}}},
				},
			},
		},
	}
	incoming := &model.SpawnableTypesFile{
		Types: []model.SpawnableTypeDef{
			{
				Name:        "FirstAidKit",
				Unique:      &model.EmptyElement{},
				Cargo:       []model.SpawnableCargo{{Chance: new(0.5)}},
				Tags:        []model.NamedRef{{Name: "shelves"}},
				Damage:      &model.SpawnableMinMax{Min: new(0.0), Max: new(0.2)},
				Attachments: []model.SpawnableAttachment{},
			},
		},
	}

	mergedRaw, err := mergeKindValue(dzce.KindSpawnableTypes, current, incoming)
	if err != nil {
		t.Fatalf("mergeSpawnableTypesValue() error: %v", err)
	}

	merged, ok := mergedRaw.(*model.SpawnableTypesFile)
	if !ok {
		t.Fatalf("merged value type = %T, want *SpawnableTypesFile", mergedRaw)
	}

	if len(merged.Types) != 1 {
		t.Fatalf("merged types count = %d, want 1", len(merged.Types))
	}

	out := merged.Types[0]
	if out.Hoarder != nil {
		t.Fatalf("hoarder flag should be reset when include defines unique/hoarder")
	}

	if out.Unique == nil {
		t.Fatalf("unique flag should be set")
	}

	if len(out.Tags) != 1 || out.Tags[0].Name != "shelves" {
		t.Fatalf("tags mismatch")
	}

	if len(out.Cargo) != 1 || out.Cargo[0].Chance == nil || *out.Cargo[0].Chance != 0.5 {
		t.Fatalf("cargo should be overridden")
	}
}

// TestMergeEventsValueMergesChildren checks updates to existing children and appends of new types.
func TestMergeEventsValueMergesChildren(t *testing.T) {
	current := &model.EventsFile{
		Events: []model.EventDef{
			{
				Name: "Loot",
				Children: &model.EventChildren{
					Children: []model.EventChild{
						{Type: "TypeA", Min: new(100), Max: new(0)},
					},
				},
			},
		},
	}
	incoming := &model.EventsFile{
		Events: []model.EventDef{
			{
				Name: "Loot",
				Children: &model.EventChildren{
					Children: []model.EventChild{
						{Type: "TypeA", Min: new(50)},
						{Type: "TypeB", Min: new(25)},
					},
				},
			},
		},
	}

	mergedRaw, err := mergeKindValue(dzce.KindEvents, current, incoming)
	if err != nil {
		t.Fatalf("mergeEventsValue() error: %v", err)
	}

	merged := mergedRaw.(*model.EventsFile)
	if len(merged.Events) != 1 {
		t.Fatalf("merged events count = %d, want 1", len(merged.Events))
	}

	children := merged.Events[0].Children.Children
	if len(children) != 2 {
		t.Fatalf("merged children count = %d, want 2", len(children))
	}

	if children[0].Min == nil || *children[0].Min != 50 {
		t.Fatalf("existing child should be modified")
	}

	if children[1].Type != "TypeB" {
		t.Fatalf("new child should be appended")
	}
}

// TestMergeGlobalsValueTypeConflict expects ErrMergeConflict when a global changes type.
func TestMergeGlobalsValueTypeConflict(t *testing.T) {
	current := &model.GlobalsFile{
		Vars: []model.GlobalVar{
			{Name: "AnimalMaxCount", Type: model.VariableTypeInt, Value: "200"},
		},
	}
	incoming := &model.GlobalsFile{
		Vars: []model.GlobalVar{
			{Name: "AnimalMaxCount", Type: model.VariableTypeFloat, Value: "200.0"},
		},
	}

	_, err := mergeGlobalsValue(current, incoming)
	if err == nil {
		t.Fatal("mergeGlobalsValue() expected conflict error")
	}

	if !errors.Is(err, ErrMergeConflict) {
		t.Fatalf("error = %v, want ErrMergeConflict", err)
	}
}

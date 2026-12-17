// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce_test

import (
	"bytes"
	"encoding/xml"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/woozymasta/dzce"
	"github.com/woozymasta/dzce/internal/testutil"
	"github.com/woozymasta/dzce/model"
)

// TestDetectKind checks which mission paths identify a format and which remain unknown.
func TestDetectKind(t *testing.T) {
	tests := []struct {
		path string
		want dzce.Kind
	}{
		{path: `db\types.xml`, want: dzce.KindTypes},
		{path: `db\events.xml`, want: dzce.KindEvents},
		{path: `db\economy.xml`, want: dzce.KindEconomy},
		{path: `db\globals.xml`, want: dzce.KindGlobals},
		{path: `db\messages.xml`, want: dzce.KindMessages},
		{path: `cfgspawnabletypes.xml`, want: dzce.KindSpawnableTypes},
		{path: `cfgrandompresets.xml`, want: dzce.KindRandomPresets},
		{path: `cfgeconomycore.xml`, want: dzce.KindEconomyCore},
		{path: `cfgenvironment.xml`, want: dzce.KindEnvironment},
		{path: `cfgeventspawns.xml`, want: dzce.KindEventSpawns},
		{path: `cfgeventgroups.xml`, want: dzce.KindEventGroups},
		{path: `cfgplayerspawnpoints.xml`, want: dzce.KindPlayerSpawnPoints},
		{path: `cfgweather.xml`, want: dzce.KindWeather},
		{path: `cfglimitsdefinition.xml`, want: dzce.KindLimitsDefinition},
		{path: `cfglimitsdefinitionuser.xml`, want: dzce.KindLimitsDefinitionUser},
		{path: `cfgignorelist.xml`, want: dzce.KindIgnoreList},
		{path: `env\hare_territories.xml`, want: dzce.KindTerritories},
		{path: `cfgundergroundtriggers.json`, want: dzce.KindUndergroundTriggers},
		{path: `cfgeffectarea.json`, want: dzce.KindEffectArea},
		{path: `cfggameplay.json`, want: dzce.KindGameplay},
		{path: `areaflags.map`, want: dzce.KindAreaFlagsMap},
		{path: `mapgroupproto.xml`, want: dzce.KindMapGroupProto},
		{path: `mapclusterproto.xml`, want: dzce.KindMapClusterProto},
		{path: `mapgrouppos.xml`, want: dzce.KindMapGroupPos},
		{path: `mapgroupdirt.xml`, want: dzce.KindMapGroupDirt},
		{path: `mapgroupcluster.xml`, want: dzce.KindMapGroupCluster},
		{path: `mapgroupcluster02.xml`, want: dzce.KindMapGroupCluster},
		{path: `unknown.xml`, want: dzce.KindUnknown},
	}

	for _, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			if got := dzce.DetectKind(tc.path); got != tc.want {
				t.Fatalf("dzce.DetectKind(%q) = %q, want %q", tc.path, got, tc.want)
			}
		})
	}
}

// TestDecodeEncodeRoundtripByKind checks byte stability across repeated encoding.
func TestDecodeEncodeRoundtripByKind(t *testing.T) {
	for _, format := range dzce.Formats() {
		if format.Encoding == "binary" {
			continue
		}

		kind := format.Kind
		t.Run(string(kind), func(t *testing.T) {
			first, err := kind.Decode(testutil.Sample(t, "testdata", kind))
			if err != nil {
				t.Fatalf("dzce.Decode(%s) error: %v", kind, err)
			}

			encodedFirst, err := kind.Encode(first)
			if err != nil {
				t.Fatalf("dzce.Encode(%s) error: %v", kind, err)
			}

			if format.Encoding == "xml" && !bytes.HasPrefix(encodedFirst, []byte(xml.Header)) {
				t.Fatalf("dzce.Encode(%s) does not contain xml header", kind)
			}

			second, err := kind.Decode(encodedFirst)
			if err != nil {
				t.Fatalf("dzce.Decode(%s) on encoded payload error: %v", kind, err)
			}

			encodedSecond, err := kind.Encode(second)
			if err != nil {
				t.Fatalf("dzce.Encode(%s) second pass error: %v", kind, err)
			}

			if !bytes.Equal(encodedFirst, encodedSecond) {
				t.Fatalf("dzce.Encode(%s) output is not stable after roundtrip", kind)
			}
		})
	}
}

// TestDecodeNegativeByKind checks that each codec rejects malformed input for its format.
func TestDecodeNegativeByKind(t *testing.T) {
	tests := []struct {
		name    string
		kind    dzce.Kind
		fixture string
	}{
		{
			name:    "gameplay gear presets",
			kind:    dzce.KindGameplayGearPresets,
			fixture: filepath.Join("negative", "gameplay-gear-presets.json"),
		},
		{
			name:    "object spawner",
			kind:    dzce.KindObjectSpawner,
			fixture: filepath.Join("negative", "object-spawner.json"),
		},
		{
			name:    "ce project config",
			kind:    dzce.KindCEProjectConfig,
			fixture: filepath.Join("negative", "ceproject-config.xml"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := tc.kind.Decode(testutil.ReadFixture(t, filepath.Join("testdata", tc.fixture))); err == nil {
				t.Fatalf("dzce.Decode(%q) expected error", tc.kind)
			}
		})
	}
}

// TestTypedDecodeFunctions checks representative fields returned by format-specific decoders.
func TestTypedDecodeFunctions(t *testing.T) {
	typesFile, err := dzce.Decode[model.TypesFile](
		testutil.Sample(t, "testdata", dzce.KindTypes),
	)
	if err != nil {
		t.Fatalf("dzce.Decode[TypesFile]() error: %v", err)
	}

	if len(typesFile.Types) != 1 {
		t.Fatalf("dzce.Decode[TypesFile]() type count = %d, want 1", len(typesFile.Types))
	}

	eventsFile, err := dzce.Decode[model.EventsFile](
		testutil.Sample(t, "testdata", dzce.KindEvents),
	)
	if err != nil {
		t.Fatalf("dzce.Decode[EventsFile]() error: %v", err)
	}

	if len(eventsFile.Events) != 1 {
		t.Fatalf("dzce.Decode[EventsFile]() event count = %d, want 1", len(eventsFile.Events))
	}

	globalsFile, err := dzce.Decode[model.GlobalsFile](
		testutil.Sample(t, "testdata", dzce.KindGlobals),
	)
	if err != nil {
		t.Fatalf("dzce.Decode[GlobalsFile]() error: %v", err)
	}

	if len(globalsFile.Vars) != 3 {
		t.Fatalf("dzce.Decode[GlobalsFile]() variable count = %d, want 3", len(globalsFile.Vars))
	}

	messagesFile, err := dzce.Decode[model.MessagesFile](
		testutil.Sample(t, "testdata", dzce.KindMessages),
	)
	if err != nil {
		t.Fatalf("dzce.Decode[MessagesFile]() error: %v", err)
	}

	if len(messagesFile.Messages) != 1 {
		t.Fatalf("dzce.Decode[MessagesFile]() messages count = %d, want 1", len(messagesFile.Messages))
	}

	environment, err := dzce.Decode[model.EnvironmentFile](
		testutil.Sample(t, "testdata", dzce.KindEnvironment),
	)
	if err != nil {
		t.Fatalf("dzce.Decode[EnvironmentFile]() error: %v", err)
	}

	if environment.Territories == nil || len(environment.Territories.Territories) != 1 {
		t.Fatalf("dzce.Decode[EnvironmentFile]() territory count mismatch")
	}

	spawns, err := dzce.Decode[model.EventSpawnsFile](
		testutil.Sample(t, "testdata", dzce.KindEventSpawns),
	)
	if err != nil {
		t.Fatalf("dzce.Decode[EventSpawnsFile]() error: %v", err)
	}

	if len(spawns.Events) != 1 {
		t.Fatalf("dzce.Decode[EventSpawnsFile]() event count = %d, want 1", len(spawns.Events))
	}

	territory, err := dzce.Decode[model.TerritoryFile](
		testutil.Sample(t, "testdata", dzce.KindTerritories),
	)
	if err != nil {
		t.Fatalf("dzce.Decode[TerritoryFile]() error: %v", err)
	}

	if len(territory.Territories) != 1 {
		t.Fatalf("dzce.Decode[TerritoryFile]() territories count = %d, want 1", len(territory.Territories))
	}

	mapGroupProto, err := dzce.Decode[model.MapGroupProtoFile](
		testutil.Sample(t, "testdata", dzce.KindMapGroupProto),
	)
	if err != nil {
		t.Fatalf("dzce.Decode[MapGroupProtoFile]() error: %v", err)
	}

	if len(mapGroupProto.Groups) != 1 {
		t.Fatalf("dzce.Decode[MapGroupProtoFile]() groups count = %d, want 1", len(mapGroupProto.Groups))
	}

	mapClusterProto, err := dzce.Decode[model.MapClusterProtoFile](
		testutil.Sample(t, "testdata", dzce.KindMapClusterProto),
	)
	if err != nil {
		t.Fatalf("dzce.Decode[MapClusterProtoFile]() error: %v", err)
	}

	if len(mapClusterProto.ClusterGroups) != 1 {
		t.Fatalf("dzce.Decode[MapClusterProtoFile]() clusters count = %d, want 1", len(mapClusterProto.ClusterGroups))
	}

	mapGroupPos, err := dzce.Decode[model.MapGroupPosFile](
		testutil.Sample(t, "testdata", dzce.KindMapGroupPos),
	)
	if err != nil {
		t.Fatalf("dzce.Decode[MapGroupPosFile]() error: %v", err)
	}

	if len(mapGroupPos.Groups) != 1 {
		t.Fatalf("dzce.Decode[MapGroupPosFile]() groups count = %d, want 1", len(mapGroupPos.Groups))
	}

	mapGroupDirt, err := dzce.Decode[model.MapGroupDirtFile](
		testutil.Sample(t, "testdata", dzce.KindMapGroupDirt),
	)
	if err != nil {
		t.Fatalf("dzce.Decode[MapGroupDirtFile]() error: %v", err)
	}

	if len(mapGroupDirt.Groups) != 1 {
		t.Fatalf("dzce.Decode[MapGroupDirtFile]() groups count = %d, want 1", len(mapGroupDirt.Groups))
	}

	mapGroupCluster, err := dzce.Decode[model.MapGroupClusterFile](
		testutil.Sample(t, "testdata", dzce.KindMapGroupCluster),
	)
	if err != nil {
		t.Fatalf("dzce.Decode[MapGroupClusterFile]() error: %v", err)
	}

	if len(mapGroupCluster.Groups) != 1 {
		t.Fatalf("dzce.Decode[MapGroupClusterFile]() groups count = %d, want 1", len(mapGroupCluster.Groups))
	}

	underground, err := dzce.Decode[model.UndergroundTriggersFile](
		testutil.Sample(t, "testdata", dzce.KindUndergroundTriggers),
	)
	if err != nil {
		t.Fatalf("dzce.Decode[UndergroundTriggersFile]() error: %v", err)
	}

	if len(underground.Triggers) != 1 {
		t.Fatalf(
			"dzce.Decode[UndergroundTriggersFile]() triggers count = %d, want 1",
			len(underground.Triggers),
		)
	}

	effectAreas, err := dzce.Decode[model.EffectAreaFile](
		testutil.Sample(t, "testdata", dzce.KindEffectArea),
	)
	if err != nil {
		t.Fatalf("dzce.Decode[EffectAreaFile]() error: %v", err)
	}

	if len(effectAreas.Areas) != 2 {
		t.Fatalf("dzce.Decode[EffectAreaFile]() areas count = %d, want 2", len(effectAreas.Areas))
	}

	gameplay, err := dzce.Decode[model.GameplayFile](
		testutil.Sample(t, "testdata", dzce.KindGameplay),
	)
	if err != nil {
		t.Fatalf("dzce.Decode[GameplayFile]() error: %v", err)
	}

	if gameplay.Version == nil || *gameplay.Version != 123 {
		t.Fatalf("dzce.Decode[GameplayFile]() version mismatch")
	}

	vehicle := gameplay.VehicleData
	if vehicle == nil ||
		vehicle.CarDecayMultiplier == nil ||
		*vehicle.CarDecayMultiplier != 0 ||
		vehicle.MotorbikeDecayMultiplier == nil ||
		*vehicle.MotorbikeDecayMultiplier != 2 {
		t.Fatalf("unexpected vehicle decay multipliers: %+v", vehicle)
	}

	gearPresets, err := dzce.Decode[model.GameplayGearPresetsFile](
		testutil.Sample(t, "testdata", dzce.KindGameplayGearPresets),
	)
	if err != nil {
		t.Fatalf("dzce.Decode[GameplayGearPresetsFile]() error: %v", err)
	}

	if len(*gearPresets) != 1 {
		t.Fatalf(
			"dzce.Decode[GameplayGearPresetsFile]() presets count = %d, want 1",
			len(*gearPresets),
		)
	}

	objectSpawner, err := dzce.Decode[model.ObjectSpawnerFile](
		testutil.Sample(t, "testdata", dzce.KindObjectSpawner),
	)
	if err != nil {
		t.Fatalf("dzce.Decode[ObjectSpawnerFile]() error: %v", err)
	}

	if len(objectSpawner.Objects) != 1 {
		t.Fatalf(
			"dzce.Decode[ObjectSpawnerFile]() objects count = %d, want 1",
			len(objectSpawner.Objects),
		)
	}

	ceProjectConfig, err := dzce.Decode[model.CEProjectConfigFile](
		testutil.Sample(t, "testdata", dzce.KindCEProjectConfig),
	)
	if err != nil {
		t.Fatalf("dzce.Decode[CEProjectConfigFile]() error: %v", err)
	}

	if ceProjectConfig.Global == nil || ceProjectConfig.Layers == nil {
		t.Fatalf("dzce.Decode[CEProjectConfigFile]() expected global and layers sections")
	}
}

// TestEncodeWrongValueType checks that a model of the wrong kind yields ErrUnsupportedValue.
func TestEncodeWrongValueType(t *testing.T) {
	_, err := dzce.KindTypes.Encode(&model.EventsFile{})
	if err == nil {
		t.Fatal("dzce.KindTypes.Encode(EventsFile) expected error")
	}

	if !errors.Is(err, model.ErrUnsupportedValue) {
		t.Fatalf("dzce.Encode wrong value error = %v, want ErrUnsupportedValue", err)
	}
}

// TestLoadSaveFile checks that automatic detection preserves both kind and value across a save.
func TestLoadSaveFile(t *testing.T) {
	tests := []struct {
		fileName string
		kind     dzce.Kind
		fixture  string
	}{
		{
			fileName: "types.xml",
			kind:     dzce.KindTypes,
			fixture:  filepath.Join("positive", "db", "types.xml"),
		},
		{
			fileName: "events.xml",
			kind:     dzce.KindEvents,
			fixture:  filepath.Join("positive", "db", "events.xml"),
		},
		{
			fileName: "economy.xml",
			kind:     dzce.KindEconomy,
			fixture:  filepath.Join("positive", "db", "economy.xml"),
		},
		{
			fileName: "globals.xml",
			kind:     dzce.KindGlobals,
			fixture:  filepath.Join("positive", "db", "globals.xml"),
		},
		{
			fileName: "messages.xml",
			kind:     dzce.KindMessages,
			fixture:  filepath.Join("positive", "db", "messages.xml"),
		},
		{
			fileName: "cfgspawnabletypes.xml",
			kind:     dzce.KindSpawnableTypes,
			fixture:  filepath.Join("positive", "cfgspawnabletypes.xml"),
		},
		{
			fileName: "cfgrandompresets.xml",
			kind:     dzce.KindRandomPresets,
			fixture:  filepath.Join("positive", "cfgrandompresets.xml"),
		},
		{
			fileName: "cfgeconomycore.xml",
			kind:     dzce.KindEconomyCore,
			fixture:  filepath.Join("positive", "cfgeconomycore.xml"),
		},
		{
			fileName: "cfgenvironment.xml",
			kind:     dzce.KindEnvironment,
			fixture:  filepath.Join("positive", "cfgenvironment.xml"),
		},
		{
			fileName: "cfgeventspawns.xml",
			kind:     dzce.KindEventSpawns,
			fixture:  filepath.Join("positive", "cfgeventspawns.xml"),
		},
		{
			fileName: "cfgeventgroups.xml",
			kind:     dzce.KindEventGroups,
			fixture:  filepath.Join("positive", "cfgeventgroups.xml"),
		},
		{
			fileName: "cfgplayerspawnpoints.xml",
			kind:     dzce.KindPlayerSpawnPoints,
			fixture:  filepath.Join("positive", "cfgplayerspawnpoints.xml"),
		},
		{
			fileName: "cfgweather.xml",
			kind:     dzce.KindWeather,
			fixture:  filepath.Join("positive", "cfgweather.xml"),
		},
		{
			fileName: "cfglimitsdefinition.xml",
			kind:     dzce.KindLimitsDefinition,
			fixture:  filepath.Join("positive", "cfglimitsdefinition.xml"),
		},
		{
			fileName: "cfglimitsdefinitionuser.xml",
			kind:     dzce.KindLimitsDefinitionUser,
			fixture:  filepath.Join("positive", "cfglimitsdefinitionuser.xml"),
		},
		{
			fileName: "cfgignorelist.xml",
			kind:     dzce.KindIgnoreList,
			fixture:  filepath.Join("positive", "cfgignorelist.xml"),
		},
		{
			fileName: "hare_territories.xml",
			kind:     dzce.KindTerritories,
			fixture:  filepath.Join("positive", "env", "hare_territories.xml"),
		},
		{
			fileName: "cfgundergroundtriggers.json",
			kind:     dzce.KindUndergroundTriggers,
			fixture:  filepath.Join("positive", "cfgundergroundtriggers.json"),
		},
		{
			fileName: "cfgeffectarea.json",
			kind:     dzce.KindEffectArea,
			fixture:  filepath.Join("positive", "cfgeffectarea.json"),
		},
		{
			fileName: "cfggameplay.json",
			kind:     dzce.KindGameplay,
			fixture:  filepath.Join("positive", "cfggameplay.json"),
		},
		{
			fileName: "mapgroupproto.xml",
			kind:     dzce.KindMapGroupProto,
			fixture:  filepath.Join("positive", "mapgroupproto.xml"),
		},
		{
			fileName: "mapclusterproto.xml",
			kind:     dzce.KindMapClusterProto,
			fixture:  filepath.Join("positive", "mapclusterproto.xml"),
		},
		{
			fileName: "mapgrouppos.xml",
			kind:     dzce.KindMapGroupPos,
			fixture:  filepath.Join("positive", "mapgrouppos.xml"),
		},
		{
			fileName: "mapgroupdirt.xml",
			kind:     dzce.KindMapGroupDirt,
			fixture:  filepath.Join("positive", "mapgroupdirt.xml"),
		},
		{
			fileName: "mapgroupcluster.xml",
			kind:     dzce.KindMapGroupCluster,
			fixture:  filepath.Join("positive", "mapgroupcluster.xml"),
		},
	}

	rootDir := t.TempDir()
	inDir := filepath.Join(rootDir, "in")
	outDir := filepath.Join(rootDir, "out")

	if err := os.MkdirAll(inDir, 0o700); err != nil {
		t.Fatalf("MkdirAll(%s) error: %v", inDir, err)
	}

	if err := os.MkdirAll(outDir, 0o700); err != nil {
		t.Fatalf("MkdirAll(%s) error: %v", outDir, err)
	}

	for _, tc := range tests {
		t.Run(tc.fileName, func(t *testing.T) {
			inPath := filepath.Join(inDir, tc.fileName)
			if err := os.WriteFile(
				inPath,
				testutil.ReadFixture(t, filepath.Join("testdata", tc.fixture)),
				0o600,
			); err != nil {
				t.Fatalf("WriteFile(%s) error: %v", inPath, err)
			}

			kind, value, err := dzce.LoadFile(inPath)
			if err != nil {
				t.Fatalf("dzce.LoadFile(%s) error: %v", inPath, err)
			}

			if kind != tc.kind {
				t.Fatalf("dzce.LoadFile(%s) kind = %q, want %q", inPath, kind, tc.kind)
			}

			outPath := filepath.Join(outDir, tc.fileName)
			if err := dzce.SaveFile(outPath, value); err != nil {
				t.Fatalf("dzce.SaveFile(%s) error: %v", outPath, err)
			}

			reloadedKind, reloadedValue, err := dzce.LoadFile(outPath)
			if err != nil {
				t.Fatalf("dzce.LoadFile(%s) after dzce.SaveFile error: %v", outPath, err)
			}

			if reloadedKind != tc.kind {
				t.Fatalf("Reloaded kind = %q, want %q", reloadedKind, tc.kind)
			}

			if !reflect.DeepEqual(value, reloadedValue) {
				t.Fatalf("Reloaded value differs for %s", tc.fileName)
			}
		})
	}
}

// TestLoadFileDetectCEProjectByContent recognizes zg-config under a custom map filename.
func TestLoadFileDetectCEProjectByContent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "my-custom-map.xml")
	data := testutil.ReadFixture(t, filepath.Join("testdata", "positive", "ceproject-config.xml"))

	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("WriteFile(%s) error: %v", path, err)
	}

	kind, value, err := dzce.LoadFile(path)
	if err != nil {
		t.Fatalf("dzce.LoadFile(%s) error: %v", path, err)
	}

	if kind != dzce.KindCEProjectConfig {
		t.Fatalf("dzce.LoadFile(%s) kind = %q, want %q", path, kind, dzce.KindCEProjectConfig)
	}

	if _, ok := value.(*model.CEProjectConfigFile); !ok {
		t.Fatalf("dzce.LoadFile(%s) value type = %T, want *CEProjectConfigFile", path, value)
	}
}

// TestSaveFileDetectByValueType checks encoder selection for a custom project filename.
func TestSaveFileDetectByValueType(t *testing.T) {
	cfg, err := dzce.Decode[model.CEProjectConfigFile](
		testutil.ReadFixture(t, filepath.Join("testdata", "positive", "ceproject-config.xml")),
	)
	if err != nil {
		t.Fatalf("dzce.Decode[CEProjectConfigFile]() error: %v", err)
	}

	path := filepath.Join(t.TempDir(), "custom-output.xml")
	if err = dzce.SaveFile(path, cfg); err != nil {
		t.Fatalf("dzce.SaveFile(%s) error: %v", path, err)
	}

	kind, value, err := dzce.LoadFile(path)
	if err != nil {
		t.Fatalf("dzce.LoadFile(%s) error: %v", path, err)
	}

	if kind != dzce.KindCEProjectConfig {
		t.Fatalf("dzce.LoadFile(%s) kind = %q, want %q", path, kind, dzce.KindCEProjectConfig)
	}

	if _, ok := value.(*model.CEProjectConfigFile); !ok {
		t.Fatalf("dzce.LoadFile(%s) value type = %T, want *CEProjectConfigFile", path, value)
	}
}

// TestLoadSaveFileAs checks that explicit format selection preserves the decoded value.
func TestLoadSaveFileAs(t *testing.T) {
	tests := []struct {
		fileName string
		kind     dzce.Kind
		fixture  string
	}{
		{
			fileName: "my-gears.json",
			kind:     dzce.KindGameplayGearPresets,
			fixture:  filepath.Join("positive", "gameplay-gear-presets.json"),
		},
		{
			fileName: "spawnerData.json",
			kind:     dzce.KindObjectSpawner,
			fixture:  filepath.Join("positive", "object-spawner.json"),
		},
	}

	rootDir := t.TempDir()
	inDir := filepath.Join(rootDir, "in")
	outDir := filepath.Join(rootDir, "out")

	if err := os.MkdirAll(inDir, 0o700); err != nil {
		t.Fatalf("MkdirAll(%s) error: %v", inDir, err)
	}

	if err := os.MkdirAll(outDir, 0o700); err != nil {
		t.Fatalf("MkdirAll(%s) error: %v", outDir, err)
	}

	for _, tc := range tests {
		t.Run(tc.fileName, func(t *testing.T) {
			inPath := filepath.Join(inDir, tc.fileName)
			if err := os.WriteFile(
				inPath,
				testutil.ReadFixture(t, filepath.Join("testdata", tc.fixture)),
				0o600,
			); err != nil {
				t.Fatalf("WriteFile(%s) error: %v", inPath, err)
			}

			value, err := dzce.LoadFileAs(tc.kind, inPath)
			if err != nil {
				t.Fatalf("dzce.LoadFileAs(%q, %s) error: %v", tc.kind, inPath, err)
			}

			outPath := filepath.Join(outDir, tc.fileName)
			if err := dzce.SaveFileAs(tc.kind, outPath, value); err != nil {
				t.Fatalf("dzce.SaveFileAs(%q, %s) error: %v", tc.kind, outPath, err)
			}

			reloadedValue, err := dzce.LoadFileAs(tc.kind, outPath)
			if err != nil {
				t.Fatalf("dzce.LoadFileAs(%q, %s) error: %v", tc.kind, outPath, err)
			}

			if !reflect.DeepEqual(value, reloadedValue) {
				t.Fatalf("Reloaded value differs for %s", tc.fileName)
			}
		})
	}
}

// TestLoadFileUnknownKind checks the error for an unrecognized path and payload.
func TestLoadFileUnknownKind(t *testing.T) {
	path := filepath.Join(t.TempDir(), "unknown.xml")
	if err := os.WriteFile(path, []byte("<root/>"), 0o600); err != nil {
		t.Fatalf("WriteFile(%s) error: %v", path, err)
	}

	_, _, err := dzce.LoadFile(path)
	if err == nil {
		t.Fatal("dzce.LoadFile(unknown.xml) expected error")
	}

	if !errors.Is(err, dzce.ErrUnknownFileKind) {
		t.Fatalf("dzce.LoadFile(unknown.xml) error = %v, want dzce.ErrUnknownFileKind", err)
	}
}

// TestUnsupportedModels rejects unregistered and nil payloads.
func TestUnsupportedModels(t *testing.T) {
	t.Parallel()

	if _, err := dzce.Decode[struct{}]([]byte("{}")); !errors.Is(err, model.ErrUnsupportedValue) {
		t.Fatal(err)
	}

	if _, err := dzce.Encode[model.TypesFile](nil); !errors.Is(err, model.ErrUnsupportedValue) {
		t.Fatal(err)
	}
}

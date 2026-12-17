// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce_test

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/woozymasta/dzce"
	"github.com/woozymasta/dzce/internal/testutil"
)

// TestFixturesPositive checks that valid documents retain their kind and data after saving.
func TestFixturesPositive(t *testing.T) {
	tests := []struct {
		rel  string
		kind dzce.Kind
	}{
		{rel: filepath.Join("positive", "db", "types.xml"), kind: dzce.KindTypes},
		{rel: filepath.Join("positive", "db", "events.xml"), kind: dzce.KindEvents},
		{rel: filepath.Join("positive", "db", "economy.xml"), kind: dzce.KindEconomy},
		{rel: filepath.Join("positive", "db", "globals.xml"), kind: dzce.KindGlobals},
		{rel: filepath.Join("positive", "db", "messages.xml"), kind: dzce.KindMessages},
		{rel: filepath.Join("positive", "cfgspawnabletypes.xml"), kind: dzce.KindSpawnableTypes},
		{rel: filepath.Join("positive", "cfgrandompresets.xml"), kind: dzce.KindRandomPresets},
		{rel: filepath.Join("positive", "cfgeconomycore.xml"), kind: dzce.KindEconomyCore},
		{rel: filepath.Join("positive", "cfgenvironment.xml"), kind: dzce.KindEnvironment},
		{rel: filepath.Join("positive", "cfgeventspawns.xml"), kind: dzce.KindEventSpawns},
		{rel: filepath.Join("positive", "cfgeventgroups.xml"), kind: dzce.KindEventGroups},
		{rel: filepath.Join("positive", "cfgplayerspawnpoints.xml"), kind: dzce.KindPlayerSpawnPoints},
		{rel: filepath.Join("positive", "cfgweather.xml"), kind: dzce.KindWeather},
		{rel: filepath.Join("positive", "cfglimitsdefinition.xml"), kind: dzce.KindLimitsDefinition},
		{rel: filepath.Join("positive", "cfglimitsdefinitionuser.xml"), kind: dzce.KindLimitsDefinitionUser},
		{rel: filepath.Join("positive", "cfgignorelist.xml"), kind: dzce.KindIgnoreList},
		{rel: filepath.Join("positive", "env", "hare_territories.xml"), kind: dzce.KindTerritories},
		{rel: filepath.Join("positive", "cfgundergroundtriggers.json"), kind: dzce.KindUndergroundTriggers},
		{rel: filepath.Join("positive", "cfgeffectarea.json"), kind: dzce.KindEffectArea},
		{rel: filepath.Join("positive", "cfggameplay.json"), kind: dzce.KindGameplay},
		{rel: filepath.Join("positive", "mapgroupproto.xml"), kind: dzce.KindMapGroupProto},
		{rel: filepath.Join("positive", "mapclusterproto.xml"), kind: dzce.KindMapClusterProto},
		{rel: filepath.Join("positive", "mapgrouppos.xml"), kind: dzce.KindMapGroupPos},
		{rel: filepath.Join("positive", "mapgroupdirt.xml"), kind: dzce.KindMapGroupDirt},
		{rel: filepath.Join("positive", "mapgroupcluster.xml"), kind: dzce.KindMapGroupCluster},
	}

	for _, tc := range tests {
		t.Run(tc.rel, func(t *testing.T) {
			data := testutil.ReadFixture(t, filepath.Join("testdata", tc.rel))
			path := filepath.Join("testdata", tc.rel)

			kind := dzce.DetectKind(path)
			if kind != tc.kind {
				t.Fatalf("dzce.DetectKind(%s) = %q, want %q", path, kind, tc.kind)
			}

			value, err := kind.Decode(data)
			if err != nil {
				t.Fatalf("dzce.Decode(%s) error: %v", path, err)
			}

			if _, err = kind.Encode(value); err != nil {
				t.Fatalf("dzce.Encode(%s) error: %v", path, err)
			}

			outPath := filepath.Join(t.TempDir(), filepath.Base(path))
			if err = dzce.SaveFile(outPath, value); err != nil {
				t.Fatalf("dzce.SaveFile(%s) error: %v", outPath, err)
			}

			reloadedKind, reloadedValue, err := dzce.LoadFile(outPath)
			if err != nil {
				t.Fatalf("dzce.LoadFile(%s) error: %v", outPath, err)
			}

			if reloadedKind != kind {
				t.Fatalf("dzce.LoadFile(%s) kind = %q, want %q", outPath, reloadedKind, kind)
			}

			if !reflect.DeepEqual(value, reloadedValue) {
				t.Fatalf("dzce.LoadFile(%s) value mismatch after dzce.SaveFile", outPath)
			}
		})
	}
}

// TestFixturesNegative checks that both dzce.Decode and dzce.LoadFile reject malformed samples.
func TestFixturesNegative(t *testing.T) {
	tests := []struct {
		rel  string
		kind dzce.Kind
	}{
		{rel: filepath.Join("negative", "db", "types.xml"), kind: dzce.KindTypes},
		{rel: filepath.Join("negative", "db", "events.xml"), kind: dzce.KindEvents},
		{rel: filepath.Join("negative", "db", "messages.xml"), kind: dzce.KindMessages},
		{rel: filepath.Join("negative", "cfgenvironment.xml"), kind: dzce.KindEnvironment},
		{rel: filepath.Join("negative", "cfgundergroundtriggers.json"), kind: dzce.KindUndergroundTriggers},
		{rel: filepath.Join("negative", "cfgeffectarea.json"), kind: dzce.KindEffectArea},
		{rel: filepath.Join("negative", "cfggameplay.json"), kind: dzce.KindGameplay},
		{rel: filepath.Join("negative", "mapgroupproto.xml"), kind: dzce.KindMapGroupProto},
		{rel: filepath.Join("negative", "mapgroupcluster.xml"), kind: dzce.KindMapGroupCluster},
	}

	for _, tc := range tests {
		t.Run(tc.rel, func(t *testing.T) {
			data := testutil.ReadFixture(t, filepath.Join("testdata", tc.rel))
			path := filepath.Join("testdata", tc.rel)

			kind := dzce.DetectKind(path)
			if kind != tc.kind {
				t.Fatalf("dzce.DetectKind(%s) = %q, want %q", path, kind, tc.kind)
			}

			if _, err := kind.Decode(data); err == nil {
				t.Fatalf("dzce.Decode(%s) expected error", path)
			}

			tmpPath := filepath.Join(t.TempDir(), filepath.Base(path))
			if err := os.WriteFile(tmpPath, data, 0o600); err != nil {
				t.Fatalf("WriteFile(%s) error: %v", tmpPath, err)
			}

			if _, _, err := dzce.LoadFile(tmpPath); err == nil {
				t.Fatalf("dzce.LoadFile(%s) expected decode error", tmpPath)
			}
		})
	}
}

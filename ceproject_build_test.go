// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// TestBuildProjectWithLimits keeps unused dictionary positions independent of output layers.
func TestBuildProjectWithLimits(t *testing.T) {
	file, limits := projectWithUnusedFlags(t)

	config, err := BuildCEProjectConfigFromAreaFlags(file, limits)
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(config.Areas.Usages.Items, limits.UsageFlags.Usages) ||
		!reflect.DeepEqual(config.Areas.Values.Items, limits.ValueFlags.Values) {
		t.Fatalf("changed dictionary order: %+v", config.Areas)
	}

	layers := config.Layers.Layers
	if len(layers) != 2 ||
		layers[0].Name != "Military" ||
		layers[0].UsageFlags != "4" ||
		layers[0].ValueFlags != "0" ||
		layers[1].Name != "Tier2" ||
		layers[1].UsageFlags != "0" ||
		layers[1].ValueFlags != "2" {
		t.Fatalf("unexpected layers: %+v", layers)
	}

	limits.UsageFlags.Usages[0].Name = "Changed"
	if config.Areas.Usages.Items[0].Name != "Town" {
		t.Fatal("project aliases the limits definition")
	}

	synthetic, err := BuildCEProjectConfigFromAreaFlags(file, nil)
	if err != nil {
		t.Fatal(err)
	}

	if len(synthetic.Layers.Layers) != 6 || synthetic.Layers.Layers[3].Name != "usage_bit_03" {
		t.Fatalf("missing synthetic planes: %+v", synthetic.Layers)
	}
}

// TestProjectLimitsValidation rejects ambiguous output and active padding bits.
func TestProjectLimitsValidation(t *testing.T) {
	file, limits := projectWithUnusedFlags(t)

	for _, name := range []string{
		"", " ", "tier2", "../outside", `dir\file`, "C:temp", "NUL.txt", "a.", "a\x00",
	} {
		limits.UsageFlags.Usages[2].Name = name
		if _, err := BuildCEProjectConfigFromAreaFlags(file, limits); err == nil {
			t.Errorf("accepted layer name %q", name)
		}
	}

	limits.UsageFlags.Usages[2].Name = "Military"
	file.Layers[3].Bits[0] = 1

	if _, err := BuildCEProjectConfigFromAreaFlags(file, limits); err == nil {
		t.Fatal("accepted active unnamed usage bit")
	}

	file.Layers[3].Bits[0] = 0
	limits.UsageFlags.Usages = limits.UsageFlags.Usages[:2]

	if _, err := BuildCEProjectConfigFromAreaFlags(file, limits); err == nil {
		t.Fatal("accepted mismatched dictionary depth")
	}

	if _, err := BuildCEProjectConfigFromAreaFlags(nil, limits); !errors.Is(err, ErrNilAreaFlagsFile) {
		t.Fatalf("nil map error = %v", err)
	}
}

// TestProjectEmptyLayers retains definitions when no pixel uses a flag.
func TestProjectEmptyLayers(t *testing.T) {
	file, err := BuildAreaFlagsFromCEProjectMasks(testFlagProject(0, 1), nil)
	if err != nil {
		t.Fatal(err)
	}

	limits := &LimitsDefinitionFile{
		ValueFlags: &LimitsValueList{Values: []NamedRef{{Name: "Tier1"}}},
	}

	config, err := BuildCEProjectConfigFromAreaFlags(file, limits)
	if err != nil {
		t.Fatal(err)
	}

	if config.Selected != nil || len(config.Layers.Layers) != 0 || len(config.Areas.Values.Items) != 1 {
		t.Fatalf("unexpected empty project: %+v", config)
	}
}

// TestRestoreLimitsPath checks explicit source priority and reloading the generated project.
func TestRestoreLimitsPath(t *testing.T) {
	file, limits := projectWithUnusedFlags(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "cfglimitsdefinition.xml")
	pipeline := CEPipeline{
		ConfigPath:       filepath.Join(dir, "project.xml"),
		LayersDir:        filepath.Join(dir, "layers"),
		AreaFlagsMapPath: filepath.Join(dir, "source.map"),
	}

	want, err := EncodeAreaFlagsMap(file)
	if err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(pipeline.AreaFlagsMapPath, want, 0o600); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(pipeline.ConfigPath, []byte("stale"), 0o600); err != nil {
		t.Fatal(err)
	}

	for _, opts := range []CERestoreOptions{
		{TemplateConfigPath: path},
		{LimitsDefinitionPath: path},
	} {
		if _, err := pipeline.Restore(opts); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("missing explicit input: %v", err)
		}
	}

	data, err := EncodeLimitsDefinition(limits)
	if err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}

	opts := CERestoreOptions{LimitsDefinitionPath: path, TemplateConfigPath: path}
	if _, err := pipeline.Restore(opts); err == nil {
		t.Fatal("accepted conflicting sources")
	}

	opts.TemplateConfigPath = ""
	if _, err := pipeline.Restore(opts); err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"Military.tga", "Tier2.tga"} {
		if _, err := os.Stat(filepath.Join(pipeline.LayersDir, name)); err != nil {
			t.Fatal(err)
		}
	}

	pipeline.AreaFlagsMapPath = filepath.Join(dir, "rebuilt.map")
	if _, err := pipeline.Forward(); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(pipeline.AreaFlagsMapPath)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("map round trip failed: %v", err)
	}
}

// projectWithUnusedFlags leaves holes in the usage and value sections and a spare usage bit.
func projectWithUnusedFlags(t *testing.T) (*AreaFlagsMapFile, *LimitsDefinitionFile) {
	t.Helper()

	file, err := BuildAreaFlagsFromCEProjectMasks(testFlagProject(3, 2), nil)
	if err != nil {
		t.Fatal(err)
	}

	file.Layers[2].Bits[0] = 1
	file.Layers[5].Bits[127] = 128

	limits := &LimitsDefinitionFile{
		UsageFlags: &LimitsUsageList{
			Usages: []NamedRef{{Name: "Town"}, {Name: "Village"}, {Name: "Military"}},
		},
		ValueFlags: &LimitsValueList{
			Values: []NamedRef{{Name: "Tier1"}, {Name: "Tier2"}},
		},
	}

	return file, limits
}

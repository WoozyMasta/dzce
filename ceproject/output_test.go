// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package ceproject

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/woozymasta/dzce/areaflags"
	maskio "github.com/woozymasta/dzce/areaflags/mask"
	"github.com/woozymasta/dzce/internal/testutil"
	"github.com/woozymasta/dzce/model"
)

// TestProjectLayerLookup checks extension casing, TGA priority and ambiguous fallback names.
func TestProjectLayerLookup(t *testing.T) {
	t.Parallel()

	project := testFlagProject(1, 0)
	project.Layers.Layers = []model.CEProjectLayer{{Name: "Town", UsageFlags: "1"}}
	dir := t.TempDir()

	mask, err := areaflags.NewMask(32, 32)
	if err != nil {
		t.Fatal(err)
	}

	mask.Pixels[0] = 255
	for _, name := range []string{"town.one", "Town.two"} {
		if err := maskio.SaveTGA(filepath.Join(dir, name), mask); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := BuildFromDir(project, dir); err == nil {
		t.Error("picked an arbitrary fallback mask")
	}

	mask.Pixels[1] = 255
	if err := maskio.SaveTGA(filepath.Join(dir, "TOWN.TgA"), mask); err != nil {
		t.Fatal(err)
	}

	file, err := BuildFromDir(project, dir)
	if err != nil {
		t.Fatal(err)
	}

	// The first image row maps to the last row of the packed map.
	if got := file.Layers[0].Bits[31*4]; got != 3 {
		t.Fatalf("TGA mask lost: got %d", got)
	}
}

// TestProjectLayerCoverage checks combinations of usage and value flags at each pixel.
func TestProjectLayerCoverage(t *testing.T) {
	t.Parallel()

	project := testFlagProject(2, 1)

	file, err := Build(project, nil)
	if err != nil {
		t.Fatal(err)
	}

	file.Layers[0].Bits[0] = 3
	file.Layers[1].Bits[0] = 1
	file.Layers[2].Bits[0] = 2

	a := model.CEProjectLayer{Name: "North", UsageFlags: "3"}
	b := model.CEProjectLayer{Name: "South", UsageFlags: "1", ValueFlags: "1"}

	for _, layers := range [][]model.CEProjectLayer{
		{a},
		{b},
		{a, {Name: "South", UsageFlags: "3", ValueFlags: "1"}},
		{a, b, {Name: "North"}},
		{a, b, {Name: "south"}},
	} {
		project.Layers.Layers = layers
		if _, err := ExportMasks(project, file); err == nil {
			t.Errorf("accepted incompatible template: %+v", layers)
		}
	}

	project.Layers.Layers = []model.CEProjectLayer{a, b}

	masks, err := ExportMasks(project, file)
	if err != nil {
		t.Fatal(err)
	}

	got, err := Build(project, masks)
	if err != nil {
		t.Fatal(err)
	}

	for i := range file.Layers {
		if !bytes.Equal(file.Layers[i].Bits, got.Layers[i].Bits) {
			t.Errorf("plane %d changed", i)
		}
	}
}

// TestProjectBlankDimensions keeps differently shaped masks independent even for equal pixel counts.
func TestProjectBlankDimensions(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	options := maskio.EncodeOptions{ReuseBlankLayerFile: true}
	masks := make(map[string]*areaflags.Mask)

	for i, name := range []string{"A", "B", "C", "D"} {
		width := uint32(4 << (i % 2))

		mask, err := areaflags.NewMask(width, 32/width)
		if err != nil {
			t.Fatal(err)
		}

		masks[name] = mask
	}

	if err := SaveMasksWithOptions(masks, dir, options); err != nil {
		t.Fatal(err)
	}

	for name, want := range masks {
		got, err := maskio.LoadTGA(filepath.Join(dir, name+".tga"))
		if err != nil || got.Width != want.Width || got.Height != want.Height {
			t.Errorf("wrong blank mask %s: %+v, %v", name, got, err)
		}
	}
}

// TestProjectOutputCollisions checks that a batch fails before replacing any existing output.
func TestProjectOutputCollisions(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	mask, err := areaflags.NewMask(8, 8)
	if err != nil {
		t.Fatal(err)
	}

	testutil.WriteFile(t, filepath.Join(dir, "A.xml"), "original")
	testutil.WriteFile(t, filepath.Join(dir, "A.tga"), "original")

	if err := SaveTerritories(map[string]*model.TerritoryFile{"A": {}, "a.XML": {}}, dir); err == nil {
		t.Error("accepted a territory collision")
	}

	if err := SaveMasks(map[string]*areaflags.Mask{"A": mask, "a": mask}, dir); err == nil {
		t.Error("accepted a mask collision")
	}

	for _, name := range []string{"A.xml", "A.tga"} {
		got, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || string(got) != "original" {
			t.Errorf("changed %s before rejecting names: %v", name, err)
		}
	}
}

// TestProjectForwardCollision checks names before extraction can coalesce identical keys.
func TestProjectForwardCollision(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	pipeline := Pipeline{
		ConfigPath:       filepath.Join(dir, "project.xml"),
		LayersDir:        dir,
		TerritoriesDir:   filepath.Join(dir, "territories"),
		AreaFlagsMapPath: filepath.Join(dir, "areaflags.map"),
	}

	input := testutil.ReadFixture(t, filepath.Join(
		"..", "testdata", "positive", "ceproject-config.xml",
	))

	config, err := model.DecodeXML[model.CEProjectConfigFile](input)
	if err != nil {
		t.Fatal(err)
	}

	list := config.TerritoryTypeList
	list.Types = append(list.Types, list.Types[0])

	data, err := model.EncodeXML(config)
	if err != nil {
		t.Fatal(err)
	}

	testutil.WriteFile(t, pipeline.ConfigPath, string(data))
	testutil.WriteFile(t, pipeline.AreaFlagsMapPath, "original")

	if _, err := pipeline.Forward(); err == nil {
		t.Fatal("accepted duplicate territory types")
	}

	got, err := os.ReadFile(pipeline.AreaFlagsMapPath)
	if err != nil || string(got) != "original" {
		t.Fatalf("changed map before rejecting duplicate territories: %v", err)
	}
}

// TestBlankLayerReplacement keeps an existing directory intact on a failed export.
func TestBlankLayerReplacement(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, "A.tga")

	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}

	mask, err := areaflags.NewMask(8, 8)
	if err != nil {
		t.Fatal(err)
	}

	options := maskio.EncodeOptions{ReuseBlankLayerFile: true}
	if err := SaveMasksWithOptions(
		map[string]*areaflags.Mask{"A": mask}, dir, options,
	); err == nil {
		t.Fatal("replaced a directory with a mask")
	}

	if info, err := os.Stat(path); err != nil || !info.IsDir() {
		t.Fatalf("lost directory after failed export: %v", err)
	}
}

// TestProjectHighFlags verifies both sign bits in a single composite layer.
func TestProjectHighFlags(t *testing.T) {
	t.Parallel()

	project := testFlagProject(32, 32)
	project.Layers.Layers = []model.CEProjectLayer{
		{Name: "Both", UsageFlags: "-2147483648", ValueFlags: "-2147483648"},
	}

	file, err := Build(project, nil)
	if err != nil {
		t.Fatal(err)
	}

	file.Layers[63].Bits[0] = 128
	if _, err := ExportMasks(project, file); err == nil {
		t.Fatal("accepted a value flag without its required usage flag")
	}

	file.Layers[31].Bits[0] = 128

	masks, err := ExportMasks(project, file)
	if err != nil {
		t.Fatal(err)
	}

	if masks["Both"].Pixels[31*32+7] != 255 {
		t.Fatal("lost the high flags during projection")
	}
}

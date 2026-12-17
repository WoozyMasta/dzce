// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package ceproject

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/woozymasta/dzce/areaflags"
	maskio "github.com/woozymasta/dzce/areaflags/mask"
	"github.com/woozymasta/dzce/model"
)

// TestProjectDepths checks both markers, payload lengths and active bits across empty sections.
func TestProjectDepths(t *testing.T) {
	for _, test := range []struct {
		usages, values int
		u, v           uint32
	}{
		{usages: 0, values: 0, u: 0, v: 0},
		{usages: 0, values: 1, u: 0, v: 1},
		{usages: 1, values: 0, u: 1, v: 0},
		{usages: 2, values: 1, u: 2, v: 1},
		{usages: 3, values: 5, u: 4, v: 8},
		{usages: 8, values: 9, u: 8, v: 16},
		{usages: 16, values: 17, u: 16, v: 32},
		{usages: 17, values: 32, u: 32, v: 32},
	} {
		project := testFlagProject(test.usages, test.values)
		layer := model.CEProjectLayer{Name: "A"}

		if test.u != 0 {
			layer.UsageFlags = "1"
		}

		if test.v != 0 {
			layer.ValueFlags = "1"
		}

		project.Layers.Layers = []model.CEProjectLayer{layer}

		mask, err := areaflags.NewMask(32, 32)
		if err != nil {
			t.Fatal(err)
		}

		mask.Pixels[0] = 1

		file, err := Build(project, map[string]*areaflags.Mask{"A": mask})
		if err != nil {
			t.Fatal(err)
		}

		data, err := areaflags.Encode(file)
		if err != nil {
			t.Fatal(err)
		}

		if len(data) != 24+128*int(test.u+test.v) ||
			binary.LittleEndian.Uint32(data[16:]) != test.u ||
			binary.LittleEndian.Uint32(data[20+128*test.u:]) != test.v {
			t.Fatalf("unexpected section layout for %+v", test)
		}

		got, err := areaflags.Decode(data)
		if err != nil || !reflect.DeepEqual(file, got) {
			t.Fatalf("round trip failed for %+v: %v", test, err)
		}

		// Top-left mask pixel maps to byte 31 * 32 / 8 in each packed plane.
		for _, bit := range []int{0, int(test.u)} {
			if bit < len(got.Layers) && got.Layers[bit].Bits[124] != 1 {
				t.Fatalf("missing first pixel on plane %d for %+v", bit, test)
			}
		}
	}
}

// TestProjectSignedMasks covers both spellings of bit 31 and the XML write boundary.
func TestProjectSignedMasks(t *testing.T) {
	project := testFlagProject(32, 32)
	layer := model.CEProjectLayer{Name: "Top", UsageFlags: "2147483648", ValueFlags: "-1"}
	project.Layers.Layers = []model.CEProjectLayer{layer}

	data, err := model.EncodeXML(project)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Contains(data, []byte(`usage_flags="-2147483648" value_flags="-1"`)) ||
		project.Layers.Layers[0] != layer {
		t.Fatalf("unexpected XML or input mutation: %s", data)
	}

	decoded, err := model.DecodeXML[model.CEProjectConfigFile](data)
	if err != nil {
		t.Fatal(err)
	}

	mask, err := areaflags.NewMask(32, 32)
	if err != nil {
		t.Fatal(err)
	}

	mask.Pixels[1] = 255

	file, err := Build(decoded, map[string]*areaflags.Mask{"Top": mask})
	if err != nil {
		t.Fatal(err)
	}

	if file.Layers[31].Bits[124] != 2 || file.Layers[63].Bits[124] != 2 {
		t.Fatal("bit 31 lost during compilation")
	}

	out, err := ExportMasks(project, file)
	if err != nil || !reflect.DeepEqual(out["Top"], mask) {
		t.Fatalf("unsigned template projection failed: %v", err)
	}

	for _, invalid := range []string{"-2147483649", "4294967296", "word"} {
		project.Layers.Layers[0].UsageFlags = invalid
		if _, err := model.EncodeXML(project); err == nil {
			t.Errorf("encoded invalid usage mask %q", invalid)
		}
	}
}

// TestProjectTemplateChecks rejects partial bit matches and mismatched map dimensions.
func TestProjectTemplateChecks(t *testing.T) {
	project := testFlagProject(16, 4)

	file, err := Build(project, nil)
	if err != nil {
		t.Fatal(err)
	}

	for _, layer := range []model.CEProjectLayer{
		{Name: "usage", UsageFlags: "65537"},
		{Name: "value", ValueFlags: "17"},
		{Name: "signed", ValueFlags: "-1"},
	} {
		project.Layers.Layers = []model.CEProjectLayer{layer}
		if _, err := ExportMasks(project, file); err == nil {
			t.Errorf("projected out-of-range layer %s", layer.Name)
		}

		if _, err := Build(project, nil); err == nil {
			t.Errorf("accepted out-of-range layer %s without an image", layer.Name)
		}
	}

	project.Layers.Layers = nil

	for _, dimension := range []*uint32{
		&file.Header.LayerWidth, &file.Header.LayerHeight,
		&file.Header.WorldWidth, &file.Header.WorldHeight,
	} {
		*dimension++

		if _, err := ExportMasks(project, file); err == nil {
			t.Error("accepted incompatible dimensions")
		}

		*dimension--
	}

	for _, other := range []*model.CEProjectConfigFile{
		testFlagProject(8, 4),
		testFlagProject(16, 5),
	} {
		if _, err := ExportMasks(other, file); err == nil {
			t.Error("accepted incompatible section depths")
		}
	}

	if _, err := Build(testFlagProject(33, 1), nil); err == nil {
		t.Fatal("accepted 33 usage labels")
	}
}

// TestRestoreOverlay checks in-place preservation and rejects incompatible templates before writes.
func TestRestoreOverlay(t *testing.T) {
	dir := t.TempDir()
	pipeline := Pipeline{
		ConfigPath:       filepath.Join(dir, "project.xml"),
		LayersDir:        filepath.Join(dir, "layers"),
		AreaFlagsMapPath: filepath.Join(dir, "map.bin"),
	}

	project := testFlagProject(2, 1)
	project.Layers.Layers = []model.CEProjectLayer{
		{Name: "Overlay", UsageFlags: "0", ValueFlags: "0"},
		{Name: "Town", UsageFlags: "1"},
	}

	data, err := model.EncodeXML(project)
	if err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(pipeline.ConfigPath, data, 0o600); err != nil {
		t.Fatal(err)
	}

	mask, err := areaflags.NewMask(32, 32)
	if err != nil {
		t.Fatal(err)
	}

	mask.Pixels[5] = 37
	if err := SaveMasks(
		map[string]*areaflags.Mask{"Overlay": mask}, pipeline.LayersDir,
	); err != nil {
		t.Fatal(err)
	}

	if _, err := pipeline.Forward(); err != nil {
		t.Fatal(err)
	}

	if _, err := pipeline.Restore(RestoreOptions{}); err != nil {
		t.Fatal(err)
	}

	got, err := maskio.LoadTGA(filepath.Join(pipeline.LayersDir, "Overlay.tga"))
	if err != nil || !reflect.DeepEqual(got, mask) {
		t.Fatalf("restore lost overlay pixels: %v", err)
	}

	// An invalid template must not overwrite an existing painted layer.
	town := filepath.Join(pipeline.LayersDir, "Town.tga")
	if err := maskio.SaveTGA(town, mask); err != nil {
		t.Fatal(err)
	}

	bad := bytes.Replace(data, []byte(`size="320"`), []byte(`size="321"`), 1)
	if err := os.WriteFile(pipeline.ConfigPath, bad, 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := pipeline.Restore(RestoreOptions{}); err == nil {
		t.Fatal("accepted a different world size")
	}

	got, err = maskio.LoadTGA(town)
	if err != nil || !reflect.DeepEqual(got, mask) {
		t.Fatalf("failed restore changed the output layer: %v", err)
	}
}

// TestRestoreCompleteBlocks preserves repeated zones and empty editor territories.
func TestRestoreCompleteBlocks(t *testing.T) {
	project, err := model.DecodeXML[model.CEProjectConfigFile]([]byte(
		`<zg-config><territory-type-list>
		<territory-type name="wolf">
			<territory name="West" color="1" visible="1">
				<zone x="1" d="25"/><zone x="1" d="48"/>
			</territory>
			<territory name="Empty" color="2" visible="1"/>
			<territory name="East" color="1"><zone x="1" d="2"/></territory>
		</territory-type>
	</territory-type-list></zg-config>`,
	))
	if err != nil {
		t.Fatal(err)
	}

	files := ExtractTerritories(project)
	blocks := files["wolf"].Territories
	blocks[0], blocks[1] = blocks[1], blocks[0]

	ApplyTerritories(project, files)

	got := project.TerritoryTypeList.Types[0].Territories
	if got[0].Name != "Empty" || got[0].Visible != "1" ||
		got[1].Name != "West" || got[1].Zones[0].D != "25" || got[1].Zones[1].D != "48" ||
		got[2].Name != "East" || got[2].Zones[0].D != "2" {
		t.Fatalf("lost editor metadata: %+v", got)
	}
}

// TestProjectSizeFallback distinguishes an empty attribute from an absent element.
func TestProjectSizeFallback(t *testing.T) {
	project := testFlagProject(0, 0)
	project.Global.Layer.Size = ""
	project.Global.World.Size = ""

	file, err := Build(project, nil)
	if err != nil {
		t.Fatal(err)
	}

	if file.Header.LayerWidth != 2048 || file.Header.WorldWidth != 15360 {
		t.Fatalf("unexpected size defaults: %+v", file.Header)
	}

	project.Global.World = nil
	if _, err := Build(project, nil); err == nil {
		t.Fatal("accepted a missing world element")
	}
}

// testFlagProject uses a raster wide enough for a full word at every supported depth.
func testFlagProject(usages, values int) *model.CEProjectConfigFile {
	return &model.CEProjectConfigFile{
		Global: &model.CEProjectGlobal{
			Layer: &model.CEProjectDimension{Size: "32"},
			World: &model.CEProjectDimension{Size: "320"},
		},
		Areas: &model.CEProjectAreas{
			Usages: &model.CEProjectAreaUsageList{Items: make([]model.NamedRef, usages)},
			Values: &model.CEProjectAreaValueList{Items: make([]model.NamedRef, values)},
		},
		Layers: &model.CEProjectLayers{},
	}
}

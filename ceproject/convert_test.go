// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package ceproject

import (
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/woozymasta/dzce/areaflags"
	maskio "github.com/woozymasta/dzce/areaflags/mask"
	"github.com/woozymasta/dzce/internal/bitplane"
	"github.com/woozymasta/dzce/internal/testutil"
	"github.com/woozymasta/dzce/model"
)

// TestAreaFlagsMaskAndTGARoundtrip checks that grayscale RLE preserves mask pixels.
func TestAreaFlagsMaskAndTGARoundtrip(t *testing.T) {
	mask, err := areaflags.NewMask(8, 8)
	if err != nil {
		t.Fatalf("NewMaskImage() error: %v", err)
	}

	if err = mask.Set(1, 2, 255); err != nil {
		t.Fatalf("mask.Set() error: %v", err)
	}

	if err = mask.Set(6, 7, 255); err != nil {
		t.Fatalf("mask.Set() error: %v", err)
	}

	tgaData, err := maskio.EncodeTGA(mask)
	if err != nil {
		t.Fatalf("EncodeTGAMask() error: %v", err)
	}

	if len(tgaData) < 3 {
		t.Fatalf("tga payload too short: %d", len(tgaData))
	}

	// TGA type 11 means RLE-compressed grayscale.
	if tgaData[2] != 11 {
		t.Fatalf("tga image type = %d, want 11", tgaData[2])
	}

	decodedMask, err := maskio.DecodeTGA(tgaData)
	if err != nil {
		t.Fatalf("DecodeTGAMask() error: %v", err)
	}

	if !reflect.DeepEqual(mask, decodedMask) {
		t.Fatal("decoded mask mismatch")
	}
}

// TestMaskImageCustomCodecRoundtrip checks explicit and automatic decoding of a registered format.
func TestMaskImageCustomCodecRoundtrip(t *testing.T) {
	const codecFormat = "rawmask"

	err := maskio.Register(codecFormat, maskio.Codec{
		Decode: decodeRawMaskCodec,
		Encode: encodeRawMaskCodec,
	})
	if err != nil {
		t.Fatalf("RegisterMaskImageCodec() error: %v", err)
	}

	t.Cleanup(func() {
		maskio.Unregister(codecFormat)
	})

	mask, err := areaflags.NewMask(4, 3)
	if err != nil {
		t.Fatalf("NewMaskImage() error: %v", err)
	}

	if err = mask.Set(1, 1, 255); err != nil {
		t.Fatalf("mask.Set() error: %v", err)
	}

	if err = mask.Set(3, 2, 64); err != nil {
		t.Fatalf("mask.Set() error: %v", err)
	}

	raw, err := maskio.Encode(mask, codecFormat)
	if err != nil {
		t.Fatalf("EncodeMaskImage() error: %v", err)
	}

	decodedAs, err := maskio.DecodeAs(raw, codecFormat)
	if err != nil {
		t.Fatalf("DecodeMaskImageAs() error: %v", err)
	}

	if !reflect.DeepEqual(mask, decodedAs) {
		t.Fatal("DecodeMaskImageAs() mismatch")
	}

	decodedAuto, detectedFormat, err := maskio.Decode(raw)
	if err != nil {
		t.Fatalf("DecodeMaskImage() error: %v", err)
	}

	if detectedFormat != codecFormat {
		t.Fatalf("detected format = %q, want %q", detectedFormat, codecFormat)
	}

	if !reflect.DeepEqual(mask, decodedAuto) {
		t.Fatal("DecodeMaskImage() mismatch")
	}
}

// TestSaveAndLoadMaskImageFileWithCustomCodec checks format detection and pixel fidelity.
func TestSaveAndLoadMaskImageFileWithCustomCodec(t *testing.T) {
	const codecFormat = "rawmask-file"

	err := maskio.Register(codecFormat, maskio.Codec{
		Decode: decodeRawMaskCodec,
		Encode: encodeRawMaskCodec,
	})
	if err != nil {
		t.Fatalf("RegisterMaskImageCodec() error: %v", err)
	}

	t.Cleanup(func() {
		maskio.Unregister(codecFormat)
	})

	mask, err := areaflags.NewMask(2, 2)
	if err != nil {
		t.Fatalf("NewMaskImage() error: %v", err)
	}

	if err = mask.Set(0, 1, 255); err != nil {
		t.Fatalf("mask.Set() error: %v", err)
	}

	path := filepath.Join(t.TempDir(), "custom."+codecFormat)
	if err = maskio.Save(path, mask); err != nil {
		t.Fatalf("SaveMaskImageFile() error: %v", err)
	}

	loaded, format, err := maskio.Load(path)
	if err != nil {
		t.Fatalf("LoadMaskImageFile() error: %v", err)
	}

	if format != codecFormat {
		t.Fatalf("format = %q, want %q", format, codecFormat)
	}

	if !reflect.DeepEqual(mask, loaded) {
		t.Fatal("loaded mask mismatch")
	}
}

// TestEncodeMaskImageUnknownFormat expects ErrUnsupportedImageFormat for an unregistered encoder.
func TestEncodeMaskImageUnknownFormat(t *testing.T) {
	mask, err := areaflags.NewMask(1, 1)
	if err != nil {
		t.Fatalf("NewMaskImage() error: %v", err)
	}

	_, err = maskio.Encode(mask, "dds")
	if !errors.Is(err, maskio.ErrUnsupportedImageFormat) {
		t.Fatalf("EncodeMaskImage() error = %v, want ErrUnsupportedImageFormat", err)
	}
}

// TestBuildAreaFlagsFromCEProjectMasks checks flag placement after the Y-axis flip.
func TestBuildAreaFlagsFromCEProjectMasks(t *testing.T) {
	config, err := model.DecodeXML[model.CEProjectConfigFile](
		testutil.ReadFixture(
			t, filepath.Join("..", "testdata", "positive", "ceproject-config.xml"),
		),
	)
	if err != nil {
		t.Fatalf("Decode[CEProjectConfigFile]() error: %v", err)
	}

	militaryMask, err := areaflags.NewMask(8, 8)
	if err != nil {
		t.Fatalf("NewMaskImage() error: %v", err)
	}

	policeMask, err := areaflags.NewMask(8, 8)
	if err != nil {
		t.Fatalf("NewMaskImage() error: %v", err)
	}

	if err = militaryMask.Set(1, 1, 255); err != nil {
		t.Fatalf("militaryMask.Set() error: %v", err)
	}

	if err = policeMask.Set(2, 2, 255); err != nil {
		t.Fatalf("policeMask.Set() error: %v", err)
	}

	file, err := Build(config, map[string]*areaflags.Mask{
		"Military": militaryMask,
		"Police":   policeMask,
	})
	if err != nil {
		t.Fatalf("BuildAreaFlagsFromCEProjectMasks() error: %v", err)
	}

	if file.Header.UsageBits != 4 {
		t.Fatalf("UsageBits = %d, want 4", file.Header.UsageBits)
	}

	if len(file.Layers) != 8 {
		t.Fatalf("layer count = %d, want 8", len(file.Layers))
	}

	// CEProject mapping applies Y flip without additional X offset.
	usageMilitary, err := bitplane.Get(file.Layers[1].Bits, 8, 1, 6)
	if err != nil {
		t.Fatalf("getPackedBit() error: %v", err)
	}

	if !usageMilitary {
		t.Fatal("expected usage bit 1 to be set at (1,1)")
	}

	valueTier1, err := bitplane.Get(file.Layers[4].Bits, 8, 1, 6)
	if err != nil {
		t.Fatalf("getPackedBit() error: %v", err)
	}

	if !valueTier1 {
		t.Fatal("expected value bit 0 to be set at (1,1)")
	}

	usagePolice, err := bitplane.Get(file.Layers[2].Bits, 8, 2, 5)
	if err != nil {
		t.Fatalf("getPackedBit() error: %v", err)
	}

	if !usagePolice {
		t.Fatal("expected usage bit 2 to be set at (2,2)")
	}

	valueTier2, err := bitplane.Get(file.Layers[5].Bits, 8, 2, 5)
	if err != nil {
		t.Fatalf("getPackedBit() error: %v", err)
	}

	if !valueTier2 {
		t.Fatal("expected value bit 1 to be set at (2,2)")
	}
}

// TestAreaFlagsSeparateUsageAndValueOffsets checks both bit offsets through a mask round trip.
func TestAreaFlagsSeparateUsageAndValueOffsets(t *testing.T) {
	config := &model.CEProjectConfigFile{
		Global: &model.CEProjectGlobal{
			Layer: &model.CEProjectDimension{Size: "8"},
			World: &model.CEProjectDimension{Size: "80"},
		},
		Areas: &model.CEProjectAreas{
			Usages: &model.CEProjectAreaUsageList{
				Items: []model.NamedRef{
					{Name: "UsageA"},
				},
			},
			Values: &model.CEProjectAreaValueList{
				Items: []model.NamedRef{
					{Name: "ValueA"},
				},
			},
		},
		Layers: &model.CEProjectLayers{
			Layers: []model.CEProjectLayer{
				{
					Name:       "UsageOnly",
					UsageFlags: "1",
					ValueFlags: "0",
				},
				{
					Name:       "ValueOnly",
					UsageFlags: "0",
					ValueFlags: "1",
				},
			},
		},
	}

	usageMask, err := areaflags.NewMask(8, 8)
	if err != nil {
		t.Fatalf("NewMaskImage() error: %v", err)
	}

	valueMask, err := areaflags.NewMask(8, 8)
	if err != nil {
		t.Fatalf("NewMaskImage() error: %v", err)
	}

	if err = usageMask.Set(1, 1, 255); err != nil {
		t.Fatalf("usageMask.Set() error: %v", err)
	}

	if err = valueMask.Set(1, 1, 255); err != nil {
		t.Fatalf("valueMask.Set() error: %v", err)
	}

	file, err := Build(config, map[string]*areaflags.Mask{
		"UsageOnly": usageMask,
		"ValueOnly": valueMask,
	})
	if err != nil {
		t.Fatalf("BuildAreaFlagsFromCEProjectMasks() error: %v", err)
	}

	usageSet, err := bitplane.Get(file.Layers[0].Bits, 8, 1, 6)
	if err != nil {
		t.Fatalf("getPackedBit() usage error: %v", err)
	}

	if !usageSet {
		t.Fatal("expected usage-only layer at (1,6)")
	}

	valueSet, err := bitplane.Get(file.Layers[1].Bits, 8, 1, 6)
	if err != nil {
		t.Fatalf("getPackedBit() value error: %v", err)
	}

	if !valueSet {
		t.Fatal("expected value-only layer at (1,6)")
	}

	exported, err := ExportMasks(config, file)
	if err != nil {
		t.Fatalf("ExportCEProjectLayerMasksFromAreaFlags() error: %v", err)
	}

	usageMaskOut := exported["UsageOnly"]
	if usageMaskOut == nil {
		t.Fatal("expected UsageOnly mask in export output")
	}

	usagePixel, err := usageMaskOut.At(1, 1)
	if err != nil {
		t.Fatalf("usageMaskOut.At() error: %v", err)
	}

	if usagePixel == 0 {
		t.Fatal("expected usage-only export pixel at (1,1)")
	}

	valueMaskOut := exported["ValueOnly"]
	if valueMaskOut == nil {
		t.Fatal("expected ValueOnly mask in export output")
	}

	valuePixel, err := valueMaskOut.At(1, 1)
	if err != nil {
		t.Fatalf("valueMaskOut.At() error: %v", err)
	}

	if valuePixel == 0 {
		t.Fatal("expected value-only export pixel at (1,1)")
	}
}

// TestAreaFlagsExportEmptyZeroFlagLayer checks map-only export when neither flag is set.
func TestAreaFlagsExportEmptyZeroFlagLayer(t *testing.T) {
	config := &model.CEProjectConfigFile{
		Global: &model.CEProjectGlobal{
			Layer: &model.CEProjectDimension{Size: "8"},
			World: &model.CEProjectDimension{Size: "80"},
		},
		Areas: &model.CEProjectAreas{
			Usages: &model.CEProjectAreaUsageList{
				Items: []model.NamedRef{{Name: "UsageA"}},
			},
			Values: &model.CEProjectAreaValueList{
				Items: []model.NamedRef{{Name: "ValueA"}},
			},
		},
		Layers: &model.CEProjectLayers{
			Layers: []model.CEProjectLayer{
				{Name: "ZeroZero", UsageFlags: "0", ValueFlags: "0"},
				{Name: "Usage", UsageFlags: "1", ValueFlags: "0"},
			},
		},
	}

	usageMask, err := areaflags.NewMask(8, 8)
	if err != nil {
		t.Fatalf("NewMaskImage() error: %v", err)
	}

	if err = usageMask.Set(2, 3, 255); err != nil {
		t.Fatalf("usageMask.Set() error: %v", err)
	}

	file, err := Build(config, map[string]*areaflags.Mask{
		"Usage": usageMask,
	})
	if err != nil {
		t.Fatalf("BuildAreaFlagsFromCEProjectMasks() error: %v", err)
	}

	exported, err := ExportMasks(config, file)
	if err != nil {
		t.Fatalf("ExportCEProjectLayerMasksFromAreaFlags() error: %v", err)
	}

	zeroMask := exported["ZeroZero"]
	if zeroMask == nil {
		t.Fatal("zero/zero layer mask missing")
	}

	for index, value := range zeroMask.Pixels {
		if value != 0 {
			t.Fatalf("zero/zero layer is not empty at pixel %d: %d", index, value)
		}
	}
}

// TestBuildAreaFlagsMissingMaskIsEmpty checks the default for an absent in-memory mask.
func TestBuildAreaFlagsMissingMaskIsEmpty(t *testing.T) {
	config, err := model.DecodeXML[model.CEProjectConfigFile](
		testutil.ReadFixture(t, filepath.Join(
			"..", "testdata", "positive", "ceproject-config.xml",
		)),
	)
	if err != nil {
		t.Fatalf("Decode[CEProjectConfigFile]() error: %v", err)
	}

	militaryMask, err := areaflags.NewMask(8, 8)
	if err != nil {
		t.Fatalf("NewMaskImage() error: %v", err)
	}

	if err = militaryMask.Set(1, 1, 255); err != nil {
		t.Fatalf("militaryMask.Set() error: %v", err)
	}

	file, err := Build(config, map[string]*areaflags.Mask{
		"Military": militaryMask,
	})
	if err != nil {
		t.Fatalf("BuildAreaFlagsFromCEProjectMasks() error: %v", err)
	}

	policeUsage, err := bitplane.Get(file.Layers[2].Bits, 8, 1, 5)
	if err != nil {
		t.Fatalf("getPackedBit() error: %v", err)
	}

	if policeUsage {
		t.Fatal("expected missing Police mask to produce empty layer")
	}
}

// TestBuildAreaFlagsMissingLayerFileIsEmpty checks the default for a missing TGA file.
func TestBuildAreaFlagsMissingLayerFileIsEmpty(t *testing.T) {
	config, err := model.DecodeXML[model.CEProjectConfigFile](
		testutil.ReadFixture(t, filepath.Join(
			"..", "testdata", "positive", "ceproject-config.xml",
		)),
	)
	if err != nil {
		t.Fatalf("Decode[CEProjectConfigFile]() error: %v", err)
	}

	militaryMask, err := areaflags.NewMask(8, 8)
	if err != nil {
		t.Fatalf("NewMaskImage() error: %v", err)
	}

	if err = militaryMask.Set(1, 1, 255); err != nil {
		t.Fatalf("militaryMask.Set() error: %v", err)
	}

	layerDir := t.TempDir()
	if err = maskio.SaveTGA(
		filepath.Join(layerDir, "Military.tga"), militaryMask,
	); err != nil {
		t.Fatalf("SaveTGAMaskFile() error: %v", err)
	}

	file, err := BuildFromDir(config, layerDir)
	if err != nil {
		t.Fatalf("BuildAreaFlagsFromCEProjectLayerDir() error: %v", err)
	}

	policeUsage, err := bitplane.Get(file.Layers[2].Bits, 8, 1, 5)
	if err != nil {
		t.Fatalf("getPackedBit() error: %v", err)
	}

	if policeUsage {
		t.Fatal("expected missing Police.tga to produce empty layer")
	}
}

// TestBuildAreaFlagsFromLayerDirWithCustomCodec checks decoding through a registered codec.
func TestBuildAreaFlagsFromLayerDirWithCustomCodec(t *testing.T) {
	const codecFormat = "rawmasklayer"

	err := maskio.Register(codecFormat, maskio.Codec{
		Decode: decodeRawMaskCodec,
		Encode: encodeRawMaskCodec,
	})
	if err != nil {
		t.Fatalf("RegisterMaskImageCodec() error: %v", err)
	}

	t.Cleanup(func() {
		maskio.Unregister(codecFormat)
	})

	config, err := model.DecodeXML[model.CEProjectConfigFile](
		testutil.ReadFixture(t, filepath.Join(
			"..", "testdata", "positive", "ceproject-config.xml",
		)),
	)
	if err != nil {
		t.Fatalf("Decode[CEProjectConfigFile]() error: %v", err)
	}

	militaryMask, err := areaflags.NewMask(8, 8)
	if err != nil {
		t.Fatalf("NewMaskImage() error: %v", err)
	}

	if err = militaryMask.Set(3, 2, 255); err != nil {
		t.Fatalf("militaryMask.Set() error: %v", err)
	}

	layerDir := t.TempDir()
	if err = maskio.SaveWithOptions(
		filepath.Join(layerDir, "Military."+codecFormat),
		militaryMask,
		maskio.EncodeOptions{Format: codecFormat},
	); err != nil {
		t.Fatalf("SaveMaskImageFileWithOptions() error: %v", err)
	}

	file, err := BuildFromDir(config, layerDir)
	if err != nil {
		t.Fatalf("BuildAreaFlagsFromCEProjectLayerDir() error: %v", err)
	}

	militaryUsage, err := bitplane.Get(file.Layers[1].Bits, 8, 3, 5)
	if err != nil {
		t.Fatalf("getPackedBit() error: %v", err)
	}

	if !militaryUsage {
		t.Fatal("expected Military layer from custom codec file to be applied")
	}
}

// TestAreaFlagsRestoreZeroFlagLayerFromDir checks recovery of pixels absent from the compiled map.
func TestAreaFlagsRestoreZeroFlagLayerFromDir(t *testing.T) {
	const codecFormat = "rawmaskzero"

	err := maskio.Register(codecFormat, maskio.Codec{
		Decode: decodeRawMaskCodec,
		Encode: encodeRawMaskCodec,
	})
	if err != nil {
		t.Fatalf("RegisterMaskImageCodec() error: %v", err)
	}

	t.Cleanup(func() {
		maskio.Unregister(codecFormat)
	})

	config := &model.CEProjectConfigFile{
		Global: &model.CEProjectGlobal{
			Layer: &model.CEProjectDimension{Size: "8"},
			World: &model.CEProjectDimension{Size: "80"},
		},
		Areas: &model.CEProjectAreas{
			Usages: &model.CEProjectAreaUsageList{
				Items: []model.NamedRef{{Name: "UsageA"}},
			},
			Values: &model.CEProjectAreaValueList{
				Items: []model.NamedRef{{Name: "ValueA"}},
			},
		},
		Layers: &model.CEProjectLayers{
			Layers: []model.CEProjectLayer{
				{Name: "ZeroZero", UsageFlags: "0", ValueFlags: "0"},
				{Name: "Usage", UsageFlags: "1", ValueFlags: "0"},
			},
		},
	}

	usageMask, err := areaflags.NewMask(8, 8)
	if err != nil {
		t.Fatalf("NewMaskImage() error: %v", err)
	}

	if err = usageMask.Set(4, 3, 255); err != nil {
		t.Fatalf("usageMask.Set() error: %v", err)
	}

	file, err := Build(config, map[string]*areaflags.Mask{
		"Usage": usageMask,
	})
	if err != nil {
		t.Fatalf("BuildAreaFlagsFromCEProjectMasks() error: %v", err)
	}

	zeroMaskSource, err := areaflags.NewMask(8, 8)
	if err != nil {
		t.Fatalf("NewMaskImage() error: %v", err)
	}

	if err = zeroMaskSource.Set(2, 1, 255); err != nil {
		t.Fatalf("zeroMaskSource.Set() error: %v", err)
	}

	layerDir := t.TempDir()
	if err = maskio.SaveWithOptions(
		filepath.Join(layerDir, "ZeroZero."+codecFormat),
		zeroMaskSource,
		maskio.EncodeOptions{Format: codecFormat},
	); err != nil {
		t.Fatalf("SaveMaskImageFileWithOptions() error: %v", err)
	}

	exported, err := ExportMasksWithLayerDir(
		config,
		file,
		layerDir,
	)
	if err != nil {
		t.Fatalf("ExportCEProjectLayerMasksFromAreaFlagsWithLayerDir() error: %v", err)
	}

	zeroMask := exported["ZeroZero"]
	if zeroMask == nil {
		t.Fatal("zero/zero layer mask missing")
	}

	zeroPixel, err := zeroMask.At(2, 1)
	if err != nil {
		t.Fatalf("zeroMask.At() error: %v", err)
	}

	if zeroPixel == 0 {
		t.Fatal("expected zero/zero layer to be restored from layer directory")
	}
}

// TestCEProjectTerritoryRoundtrip checks territory names and counts after reimport.
func TestCEProjectTerritoryRoundtrip(t *testing.T) {
	config, err := model.DecodeXML[model.CEProjectConfigFile](
		testutil.ReadFixture(t, filepath.Join("..", "testdata", "positive", "ceproject-config.xml")),
	)
	if err != nil {
		t.Fatalf("Decode[CEProjectConfigFile]() error: %v", err)
	}

	files := ExtractTerritories(config)
	territory, ok := files["zombie_territories"]

	if !ok {
		t.Fatal("zombie_territories file missing")
	}

	if len(territory.Territories) != 1 || len(territory.Territories[0].Zones) != 1 {
		t.Fatalf("unexpected territory export shape")
	}

	target := &model.CEProjectConfigFile{}
	ApplyTerritories(target, files)

	if target.TerritoryTypeList == nil || len(target.TerritoryTypeList.Types) != 1 {
		t.Fatalf("unexpected territory type count after apply")
	}

	if target.TerritoryTypeList.Types[0].Name != "zombie_territories" {
		t.Fatalf("applied territory type name mismatch")
	}
}

// TestApplyTerritoryFilesGeneratesMissingColor
// checks deterministic color assignment for uncolored zones.
func TestApplyTerritoryFilesGeneratesMissingColor(t *testing.T) {
	target := &model.CEProjectConfigFile{}
	ApplyTerritories(target, map[string]*model.TerritoryFile{
		"custom_territories": {
			Territories: []model.TerritoryBlock{
				{
					Color: "",
					Zones: []model.TerritoryZone{
						{Name: "ZoneA", X: "100", Z: "200", R: "20"},
					},
				},
			},
		},
	})

	if target.TerritoryTypeList == nil || len(target.TerritoryTypeList.Types) != 1 {
		t.Fatalf("unexpected territory types after apply")
	}

	color := target.TerritoryTypeList.Types[0].Territories[0].Color
	if color == "" {
		t.Fatal("expected non-empty generated territory color")
	}

	expectedColor := syntheticTerritoryColor("custom_territories", 0)
	if color != expectedColor {
		t.Fatalf("generated territory color = %q, want %q", color, expectedColor)
	}
}

// TestSaveLayerMasksReusesBlankFile checks that only empty layers reuse the shared mask.
func TestSaveLayerMasksReusesBlankFile(t *testing.T) {
	emptyA, err := areaflags.NewMask(4, 4)
	if err != nil {
		t.Fatalf("NewMaskImage(emptyA) error: %v", err)
	}

	filled, err := areaflags.NewMask(4, 4)
	if err != nil {
		t.Fatalf("NewMaskImage(filled) error: %v", err)
	}

	emptyB, err := areaflags.NewMask(4, 4)
	if err != nil {
		t.Fatalf("NewMaskImage(emptyB) error: %v", err)
	}

	if err = filled.Set(1, 1, 255); err != nil {
		t.Fatalf("filled.Set() error: %v", err)
	}

	dir := t.TempDir()

	err = SaveMasksWithOptions(
		map[string]*areaflags.Mask{
			"LayerA": emptyA,
			"LayerB": filled,
			"LayerC": emptyB,
		},
		dir,
		maskio.EncodeOptions{
			Format:              maskio.TGA,
			ReuseBlankLayerFile: true,
			BlankLayerFileName:  "_blank_layer",
		},
	)
	if err != nil {
		t.Fatalf("SaveCEProjectLayerMasksToDirWithOptions() error: %v", err)
	}

	blankData, err := os.ReadFile(filepath.Join(dir, "_blank_layer.tga"))
	if err != nil {
		t.Fatalf("ReadFile(_blank_layer.tga) error: %v", err)
	}

	layerAData, err := os.ReadFile(filepath.Join(dir, "LayerA.tga"))
	if err != nil {
		t.Fatalf("ReadFile(LayerA.tga) error: %v", err)
	}

	layerBData, err := os.ReadFile(filepath.Join(dir, "LayerB.tga"))
	if err != nil {
		t.Fatalf("ReadFile(LayerB.tga) error: %v", err)
	}

	layerCData, err := os.ReadFile(filepath.Join(dir, "LayerC.tga"))
	if err != nil {
		t.Fatalf("ReadFile(LayerC.tga) error: %v", err)
	}

	if !reflect.DeepEqual(layerAData, blankData) {
		t.Fatal("LayerA blank mask bytes should match shared blank layer bytes")
	}

	if !reflect.DeepEqual(layerCData, blankData) {
		t.Fatal("LayerC blank mask bytes should match shared blank layer bytes")
	}

	if reflect.DeepEqual(layerBData, blankData) {
		t.Fatal("LayerB non-empty mask should not match shared blank layer bytes")
	}
}

// TestReexportBlankLayers checks that editing a shared mask leaves its siblings blank.
func TestReexportBlankLayers(t *testing.T) {
	dir := t.TempDir()
	options := maskio.EncodeOptions{
		ReuseBlankLayerFile: true,
		BlankLayerFileName:  "Shared",
	}

	blank, err := areaflags.NewMask(4, 4)
	if err != nil {
		t.Fatal(err)
	}

	masks := map[string]*areaflags.Mask{"A": blank, "B": blank}
	if err := SaveMasksWithOptions(masks, dir, options); err != nil {
		t.Fatal(err)
	}

	filled, err := areaflags.NewMask(4, 4)
	if err != nil {
		t.Fatal(err)
	}

	if err := filled.Set(1, 1, 255); err != nil {
		t.Fatal(err)
	}

	masks["A"] = filled
	if err := SaveMasksWithOptions(masks, dir, options); err != nil {
		t.Fatal(err)
	}

	for name, want := range map[string]*areaflags.Mask{
		"A":      filled,
		"B":      blank,
		"Shared": blank,
	} {
		got, err := maskio.LoadTGA(filepath.Join(dir, name+".tga"))
		if err != nil {
			t.Fatal(err)
		}

		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s after re-export = %+v, want %+v", name, got, want)
		}
	}

	if err := maskio.SaveTGA(filepath.Join(dir, "B.tga"), filled); err != nil {
		t.Fatal(err)
	}

	shared, err := maskio.LoadTGA(filepath.Join(dir, "Shared.tga"))
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(shared, blank) {
		t.Error("saving B directly changed the shared blank mask")
	}
}

// encodeRawMaskCodec writes the RMK1 marker, dimensions and uncompressed test pixels.
func encodeRawMaskCodec(mask *areaflags.Mask, _ maskio.EncodeOptions) ([]byte, error) {
	if mask == nil {
		return nil, errors.New("nil mask")
	}

	if err := mask.Validate(); err != nil {
		return nil, err
	}

	data := make([]byte, 12+len(mask.Pixels))
	copy(data[0:4], "RMK1")
	binary.LittleEndian.PutUint32(data[4:8], mask.Width)
	binary.LittleEndian.PutUint32(data[8:12], mask.Height)
	copy(data[12:], mask.Pixels)

	return data, nil
}

// decodeRawMaskCodec checks the RMK1 header and payload size before copying test pixels.
func decodeRawMaskCodec(data []byte) (*areaflags.Mask, error) {
	if len(data) < 12 {
		return nil, errors.New("payload too short")
	}

	if string(data[0:4]) != "RMK1" {
		return nil, errors.New("invalid codec marker")
	}

	width := binary.LittleEndian.Uint32(data[4:8])
	height := binary.LittleEndian.Uint32(data[8:12])

	mask, err := areaflags.NewMask(width, height)
	if err != nil {
		return nil, err
	}

	if len(data[12:]) != len(mask.Pixels) {
		return nil, errors.New("payload size mismatch")
	}

	copy(mask.Pixels, data[12:])

	return mask, nil
}

// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce_test

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/woozymasta/dzce"
)

// ExamplePatchXML changes scalar fields while preserving a comment and single quotes.
func ExamplePatchXML() {
	input := []byte(`<types><!-- fruit --><type name='Apple'><nominal>10</nominal><cost>1</cost></type></types>`)

	out, err := dzce.PatchXML(dzce.KindTypes, input,
		dzce.XMLEdit{Path: "/type/0/nominal", Value: "25"},
		dzce.XMLEdit{Op: dzce.XMLAdd, Path: "/type/0/min", Value: "5"},
		dzce.XMLEdit{Op: dzce.XMLRemove, Path: "/type/0/cost"},
	)
	if err != nil {
		panic(err)
	}

	fmt.Println(string(out))

	// Output: <types><!-- fruit --><type name='Apple'><nominal>25</nominal><min>5</min></type></types>
}

// ExampleDecode shows how to decode a types catalog and encode the typed result.
func ExampleDecode() {
	kind := dzce.DetectKind("db/types.xml")

	value, err := dzce.Decode(kind, []byte(`<types/>`))
	if err != nil {
		panic(err)
	}

	typesFile := value.(*dzce.TypesFile)

	encoded, err := dzce.Encode(kind, typesFile)
	if err != nil {
		panic(err)
	}

	fmt.Println(kind, len(typesFile.Types), len(encoded) > 0)

	// Output: bi.ce.db.types 0 true
}

// ExampleLoadFile shows how to inspect the detected kind and the concrete model type.
func ExampleLoadFile() {
	dir, err := os.MkdirTemp("", "dzce-example-")
	if err != nil {
		panic(err)
	}

	defer func() {
		if err := os.RemoveAll(dir); err != nil {
			panic(err)
		}
	}()

	path := filepath.Join(dir, "db", "types.xml")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		panic(err)
	}

	if err := os.WriteFile(path, []byte(`<types/>`), 0o600); err != nil {
		panic(err)
	}

	kind, value, err := dzce.LoadFile(path)
	if err != nil {
		panic(err)
	}

	fmt.Printf("%s %T\n", kind, value)

	// Output: bi.ce.db.types *dzce.TypesFile
}

// ExampleLoadFileAs loads a gear preset file by supplying its kind explicitly.
func ExampleLoadFileAs() {
	dir, err := os.MkdirTemp("", "dzce-example-")
	if err != nil {
		panic(err)
	}

	defer func() {
		if err := os.RemoveAll(dir); err != nil {
			panic(err)
		}
	}()

	path := filepath.Join(dir, "custom-presets.json")
	if err := os.WriteFile(path, []byte(`[{"name":"Survivor","spawnWeight":1}]`), 0o600); err != nil {
		panic(err)
	}

	value, err := dzce.LoadFileAs(dzce.KindGameplayGearPresets, path)
	if err != nil {
		panic(err)
	}

	presets := value.(*dzce.GameplayGearPresetsFile)
	fmt.Println(len(*presets), (*presets)[0].Name)

	// Output: 1 Survivor
}

// ExampleValidateContent shows the status and diagnostics for malformed gameplay JSON.
func ExampleValidateContent() {
	result := dzce.ValidateContent(
		"cfgGameplay.json",
		[]byte(`{"version":`),
	)
	fmt.Println(result.Status, result.ErrorCount, len(result.Diagnostics) > 0)

	// Output: invalid 1 true
}

// ExampleValidateContentAs checks an object spawner file with a custom name.
func ExampleValidateContentAs() {
	result := dzce.ValidateContentAs(
		dzce.KindObjectSpawner,
		"village.json",
		[]byte(`{"Objects":[]}`),
	)
	fmt.Println(result.Status, result.ErrorCount)

	// Output: ok 0
}

// ExampleBuildAreaFlagsFromCEProjectMasks encodes an empty map using project dimensions.
func ExampleBuildAreaFlagsFromCEProjectMasks() {
	config := &dzce.CEProjectConfigFile{
		Global: &dzce.CEProjectGlobal{
			Layer: &dzce.CEProjectDimension{Size: "8"},
			World: &dzce.CEProjectDimension{Size: "100"},
		},
		Layers: &dzce.CEProjectLayers{},
	}

	mapFile, err := dzce.BuildAreaFlagsFromCEProjectMasks(config, nil)
	if err != nil {
		panic(err)
	}

	encoded, err := dzce.EncodeAreaFlagsMap(mapFile)
	if err != nil {
		panic(err)
	}

	fmt.Println(mapFile.Header.LayerWidth, len(encoded) > 0)

	// Output: 8 true
}

// ExampleRegisterMaskImageCodec demonstrates automatic detection of a custom mask format.
func ExampleRegisterMaskImageCodec() {
	const format = "example-mask"

	if err := dzce.RegisterMaskImageCodec(format, dzce.MaskImageCodec{
		Decode: func([]byte) (*dzce.MaskImage, error) {
			return &dzce.MaskImage{
				Pixels: []byte{255},
				Width:  1,
				Height: 1,
			}, nil
		},
	}); err != nil {
		panic(err)
	}

	defer dzce.UnregisterMaskImageCodec(format)

	mask, detectedFormat, err := dzce.DecodeMaskImage([]byte("custom image data"))
	if err != nil {
		panic(err)
	}

	fmt.Println(detectedFormat, mask.Width, mask.Height)

	// Output: example-mask 1 1
}

// ExampleLoadMergedEconomyCore inspects the merged types catalog and its source list.
func ExampleLoadMergedEconomyCore() {
	dir, err := os.MkdirTemp("", "dzce-example-")
	if err != nil {
		panic(err)
	}

	defer func() {
		if err := os.RemoveAll(dir); err != nil {
			panic(err)
		}
	}()

	coreDir := filepath.Join(dir, "db")
	if err := os.MkdirAll(coreDir, 0o700); err != nil {
		panic(err)
	}

	if err := os.WriteFile(
		filepath.Join(dir, "cfgeconomycore.xml"),
		[]byte(`<economycore><ce folder="db"><file name="types.xml" type="types"/></ce></economycore>`),
		0o600,
	); err != nil {
		panic(err)
	}

	if err := os.WriteFile(filepath.Join(coreDir, "types.xml"), []byte(`<types/>`), 0o600); err != nil {
		panic(err)
	}

	merged, err := dzce.LoadMergedEconomyCore(filepath.Join(dir, "cfgeconomycore.xml"))
	if err != nil {
		panic(err)
	}

	value, ok := merged.Get(dzce.KindTypes)
	if !ok {
		panic("types document not found")
	}

	fmt.Println(len(merged.Sources), len(value.(*dzce.TypesFile).Types))

	// Output: 1 0
}

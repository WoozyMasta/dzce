// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/woozymasta/dzce"
)

// ExampleDocument_Patch changes scalar fields while preserving a comment and single quotes.
func ExampleDocument_Patch() {
	input := []byte(`<types><!-- fruit --><type name='Apple'><nominal>10</nominal><cost>1</cost></type></types>`)

	doc, err := dzce.ParseDocument(dzce.KindTypes, "types.xml", input)
	if err != nil {
		panic(err)
	}

	out, err := doc.Patch(
		dzce.Edit{Path: "/type/0/nominal", Value: json.RawMessage("25")},
		dzce.Edit{Op: dzce.Add, Path: "/type/0/min", Value: json.RawMessage("5")},
		dzce.Edit{Op: dzce.Remove, Path: "/type/0/cost"},
	)
	if err != nil {
		panic(err)
	}

	fmt.Println(string(out))

	// Output: <types><!-- fruit --><type name='Apple'><nominal>25</nominal><min>5</min></type></types>
}

// ExampleKind_XMLCursor completes a partially typed attribute.
func ExampleKind_XMLCursor() {
	const input = `<types>
  <type name="Apple">
    <usage name="Town"/>
  </type>
</types>`

	caret := strings.LastIndex(input, "name") + len("na")
	if cursor, ok := dzce.KindTypes.XMLCursor([]byte(input[:caret])); ok {
		fmt.Println(cursor.Pointer, cursor.Candidates)
	}

	// Output:
	// /type/0/usage/0 [name]
}

// ExampleKind_JSONCursor offers a missing gameplay property while typing.
func ExampleKind_JSONCursor() {
	const input = `{"WorldsData":{"lightingConfig":2}}`

	caret := strings.Index(input, "lightingConfig") + len("light")
	if cursor, ok := dzce.KindGameplay.JSONCursor([]byte(input[:caret])); ok {
		fmt.Println(cursor.Pointer, cursor.Candidates)
	}

	// Output:
	// /WorldsData [lightingConfig]
}

// ExampleDocument_Symbols distinguishes a declaration from a reference.
func ExampleDocument_Symbols() {
	input := []byte(`<types>
  <type name="Apple">
    <usage name="Town"/>
  </type>
</types>`)

	doc, err := dzce.ParseDocument(dzce.KindTypes, "types.xml", input)
	if err != nil {
		panic(err)
	}

	for _, symbol := range doc.Symbols() {
		fmt.Println(symbol.Binding.Domain, symbol.Name, symbol.Binding.Definition)
	}

	// Output:
	// type Apple true
	// usage Town false
}

// ExampleDecode shows how to decode a types catalog and encode the typed result.
func ExampleDecode() {
	kind := dzce.DetectKind("db/types.xml")

	typesFile, err := dzce.Decode[dzce.TypesFile]([]byte(`<types/>`))
	if err != nil {
		panic(err)
	}

	encoded, err := dzce.Encode(typesFile)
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

// ExampleValidationMode_Validate shows the status and diagnostics for malformed gameplay JSON.
func ExampleValidationMode_Validate() {
	result := dzce.Default.Validate(dzce.KindUnknown,
		"cfgGameplay.json",
		[]byte(`{"version":`),
	)
	fmt.Println(result.Status, result.ErrorCount, len(result.Diagnostics) > 0)

	// Output: invalid 1 true
}

// ExampleValidationMode_Validate_customName checks an object spawner file with a custom name.
func ExampleValidationMode_Validate_customName() {
	result := dzce.Default.Validate(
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

// ExampleOpenProject locates an inherited field and its overriding declaration.
func ExampleOpenProject() {
	project, err := dzce.OpenProject(context.Background(), dzce.ProjectOptions{
		Baseline: []dzce.MergeSource{{Path: "db/types.xml"}},
		Core:     "cfgeconomycore.xml",
		Drafts: map[string][]byte{
			"db/types.xml": []byte(`<types>
  <type name="Apple"><nominal>10</nominal><min>2</min></type>
</types>`),
			"cfgeconomycore.xml": []byte(`<economycore>
  <ce folder="mod"><file name="fruit.xml" type="types"/></ce>
</economycore>`),
			"mod/fruit.xml": []byte(`<types>
  <type name="Apple"><nominal>5</nominal></type>
</types>`),
		},
	})
	if err != nil {
		panic(err)
	}

	definition, _ := project.Definition("type", "Apple")
	origin, _ := project.Origin(dzce.KindTypes, "/type/0/min")
	fmt.Println(definition.Path, origin.Path)

	// Output: mod/fruit.xml db/types.xml
}

// ExampleProject_BuildOverride changes a target count while leaving the minimum inherited.
func ExampleProject_BuildOverride() {
	project, err := dzce.OpenProject(context.Background(), dzce.ProjectOptions{
		Baseline: []dzce.MergeSource{{Path: "types.xml"}},
		Drafts: map[string][]byte{
			"types.xml": []byte(`<types>
  <type name="Apple"><nominal>10</nominal><min>2</min></type>
</types>`),
		},
	})
	if err != nil {
		panic(err)
	}

	desired := []byte(`{"type":[{"name":"Apple","nominal":0,"min":2}]}`)

	data, err := project.BuildOverride(dzce.KindTypes, desired)
	if err != nil {
		panic(err)
	}

	fmt.Print(string(data))

	// Output:
	// <?xml version="1.0" encoding="UTF-8"?>
	// <types>
	//     <type name="Apple">
	//         <nominal>0</nominal>
	//     </type>
	// </types>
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

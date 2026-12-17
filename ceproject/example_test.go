// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package ceproject_test

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/woozymasta/dzce"
	"github.com/woozymasta/dzce/areaflags"
	"github.com/woozymasta/dzce/ceproject"
	"github.com/woozymasta/dzce/model"
)

// ExamplePipeline restores a project and builds a new map from the exported masks.
func ExamplePipeline() {
	dir, err := os.MkdirTemp("", "ceproject-")
	if err != nil {
		panic(err)
	}

	defer func() {
		if err := os.RemoveAll(dir); err != nil {
			panic(err)
		}
	}()

	flow := ceproject.Pipeline{
		ConfigPath:       filepath.Join(dir, "zg-config.xml"),
		LayersDir:        filepath.Join(dir, "layers"),
		AreaFlagsMapPath: filepath.Join(dir, "areaflags.map"),
	}

	// Start with a map containing one usage layer and no project template.
	file := &areaflags.Map{
		Header: areaflags.Header{
			LayerWidth:  32,
			LayerHeight: 32,
			WorldWidth:  100,
			WorldHeight: 100,
			UsageBits:   1,
		},
		Layers: []areaflags.Layer{{Bits: make([]byte, 128)}},
	}
	file.Layers[0].Bits[0] = 1

	if err := dzce.SaveFile(flow.AreaFlagsMapPath, file); err != nil {
		panic(err)
	}

	restored, err := flow.Restore(ceproject.RestoreOptions{})
	if err != nil {
		panic(err)
	}

	flow.AreaFlagsMapPath = filepath.Join(dir, "rebuilt", "areaflags.map")

	built, err := flow.Forward()
	if err != nil {
		panic(err)
	}

	fmt.Println(restored.LayerMaskCount, built.LayerMaskCount)

	// Output: 1 1
}

// ExampleBuild encodes an empty map using project dimensions.
func ExampleBuild() {
	config := &model.CEProjectConfigFile{
		Global: &model.CEProjectGlobal{
			Layer: &model.CEProjectDimension{Size: "8"},
			World: &model.CEProjectDimension{Size: "100"},
		},
		Layers: &model.CEProjectLayers{},
	}

	mapFile, err := ceproject.Build(config, nil)
	if err != nil {
		panic(err)
	}

	encoded, err := areaflags.Encode(mapFile)
	if err != nil {
		panic(err)
	}

	fmt.Println(mapFile.Header.LayerWidth, len(encoded) > 0)

	// Output: 8 true
}

// ExampleBuildConfig recovers the active layer name from the ordered usage flags.
func ExampleBuildConfig() {
	file := &areaflags.Map{
		Header: areaflags.Header{
			LayerWidth:  16,
			LayerHeight: 16,
			WorldWidth:  100,
			WorldHeight: 100,
			UsageBits:   2,
		},
		Layers: []areaflags.Layer{
			{Bits: make([]byte, 32)},
			{Bits: make([]byte, 32)},
		},
	}
	file.Layers[1].Bits[0] = 1

	limits := &model.LimitsDefinitionFile{
		UsageFlags: &model.LimitsUsageList{
			Usages: []model.NamedRef{{Name: "Town"}, {Name: "Farm"}},
		},
	}

	config, err := ceproject.BuildConfig(file, limits)
	if err != nil {
		panic(err)
	}

	masks, err := ceproject.ExportMasks(config, file)
	if err != nil {
		panic(err)
	}

	for _, layer := range config.Layers.Layers {
		fmt.Println(layer.Name, masks[layer.Name].Width)
	}

	// Output: Farm 16
}

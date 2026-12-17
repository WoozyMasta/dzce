// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce_test

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/woozymasta/dzce"
	"github.com/woozymasta/dzce/model"
)

// ExampleDecode shows how to decode a types catalog and encode the typed result.
func ExampleDecode() {
	kind := dzce.DetectKind("db/types.xml")

	typesFile, err := dzce.Decode[model.TypesFile]([]byte(`<types/>`))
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

	if err := dzce.SaveFile(path, &model.TypesFile{}); err != nil {
		panic(err)
	}

	kind, value, err := dzce.LoadFile(path)
	if err != nil {
		panic(err)
	}

	fmt.Printf("%s %T\n", kind, value)

	// Output: bi.ce.db.types *model.TypesFile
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

	presets := value.(*model.GameplayGearPresetsFile)
	fmt.Println(len(*presets), (*presets)[0].Name)

	// Output: 1 Survivor
}

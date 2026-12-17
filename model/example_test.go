// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package model_test

import (
	"fmt"

	"github.com/woozymasta/dzce/model"
)

// ExampleDecodeXML updates a loot target and writes the complete catalog.
func ExampleDecodeXML() {
	input := []byte(`<types><type name="Apple"/></types>`)

	file, err := model.DecodeXML[model.TypesFile](input)
	if err != nil {
		panic(err)
	}

	file.Types[0].Nominal = new(12)

	data, err := model.EncodeXML(file)
	if err != nil {
		panic(err)
	}

	fmt.Print(string(data))

	// Output:
	// <?xml version="1.0" encoding="UTF-8"?>
	// <types>
	//     <type name="Apple">
	//         <nominal>12</nominal>
	//     </type>
	// </types>
}

// ExampleDecodeJSON sets an explicit zero instead of omitting a gameplay option.
func ExampleDecodeJSON() {
	input := []byte(`{"WorldsData":{"lightingConfig":1}}`)

	file, err := model.DecodeJSON[model.GameplayFile](input)
	if err != nil {
		panic(err)
	}

	file.WorldsData.LightingConfig = new(0)

	data, err := model.EncodeJSON(file)
	if err != nil {
		panic(err)
	}

	fmt.Print(string(data))

	// Output:
	// {
	//     "WorldsData": {
	//         "lightingConfig": 0
	//     }
	// }
}

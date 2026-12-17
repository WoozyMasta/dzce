// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package validate_test

import (
	"fmt"

	"github.com/woozymasta/dzce"
	"github.com/woozymasta/dzce/diagnostic"
	"github.com/woozymasta/dzce/editor"
	"github.com/woozymasta/dzce/model"
	"github.com/woozymasta/dzce/validate"
)

// ExampleGenerate creates a native types.xml file from editor data.
func ExampleGenerate() {
	data, err := validate.Generate(dzce.KindTypes, []byte(`{"type":[{"name":"Apple"}]}`))
	if err != nil {
		panic(err)
	}

	file, err := model.DecodeXML[model.TypesFile](data)
	if err != nil {
		panic(err)
	}

	fmt.Println(file.Types[0].Name)

	// Output: Apple
}

// ExampleMode_Bytes shows the status and diagnostics for malformed gameplay JSON.
func ExampleMode_Bytes() {
	result := validate.Default.Bytes(
		dzce.KindUnknown,
		"cfgGameplay.json",
		[]byte(`{"version":`),
	)
	fmt.Println(result.Status, result.ErrorCount, len(result.Diagnostics) > 0)

	// Output: invalid 1 true
}

// ExampleMode_Bytes_customName checks an object spawner file with a custom name.
func ExampleMode_Bytes_customName() {
	result := validate.Default.Bytes(
		dzce.KindObjectSpawner,
		"village.json",
		[]byte(`{"Objects":[]}`),
	)
	fmt.Println(result.Status, result.ErrorCount)

	// Output: ok 0
}

// ExampleMode_Document compares two policies on the same editor revision.
func ExampleMode_Document() {
	input := []byte(`<types><type name="Apple" extra="1"/></types>`)

	doc, err := editor.Parse(dzce.KindTypes, "types.xml", input)
	if err != nil {
		panic(err)
	}

	fmt.Println(validate.Default.Document(doc).Status)

	result := validate.Strict.Document(doc)
	for i := range result.Diagnostics {
		finding := &result.Diagnostics[i]
		if rule, ok := diagnostic.Lookup(finding.Code); ok {
			fmt.Println(result.Status, finding.Path, finding.Start.Line, rule.Name)
		}
	}

	// Output:
	// ok
	// invalid types.xml 1 unknown-xml-attribute
}

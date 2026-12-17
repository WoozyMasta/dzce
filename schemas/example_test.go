// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package schemas_test

import (
	"fmt"

	"github.com/woozymasta/dzce/schemas"
)

// ExampleRead reads an embedded schema by its catalog name.
func ExampleRead() {
	data, err := schemas.Read("economy")
	if err != nil {
		panic(err)
	}

	fmt.Println(len(data) > 0)

	// Output: true
}

// ExampleLookup retrieves a nested field's path, type and example.
func ExampleLookup() {
	field, err := schemas.Lookup(
		"types",
		"lifetime",
		schemas.SearchOptions{IncludeNested: true},
	)
	if err != nil {
		panic(err)
	}

	fmt.Println(field.Path, field.Type, field.Examples[0])

	// Output: $.type[].lifetime integer 14400
}

// ExampleSearch finds a nested field using an abbreviated query.
func ExampleSearch() {
	results, err := schemas.Search(
		"lft",
		schemas.SearchOptions{
			Schema:        "types",
			IncludeNested: true,
		},
	)
	if err != nil {
		panic(err)
	}

	if len(results) == 0 {
		panic("no matching fields")
	}

	fmt.Printf("%s %s %s\n", results[0].Schema, results[0].Name, results[0].Path)

	// Output: types lifetime $.type[].lifetime
}

// ExampleResolve maps an indexed editor field to its schema definition.
func ExampleResolve() {
	field, err := schemas.Resolve("types", "/type/2/lifetime")
	if err != nil {
		panic(err)
	}

	fmt.Println(field.Path, field.Type)

	// Output: $.type[].lifetime integer
}

// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package editor_test

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/woozymasta/dzce"
	"github.com/woozymasta/dzce/editor"
)

// ExampleDocument_JSON connects a form field to its schema and original XML attribute.
func ExampleDocument_JSON() {
	input := []byte(`<types><type name="Apple"/></types>`)

	doc, err := editor.Parse(dzce.KindTypes, "types.xml", input)
	if err != nil {
		panic(err)
	}

	data, err := doc.JSON()
	if err != nil {
		panic(err)
	}

	fmt.Println(string(data))

	const pointer = "/type/0/name"

	field, known := editor.LookupField(doc.Kind(), pointer)
	span, present := doc.Span(pointer)

	if known && present {
		fmt.Println(field.Path, field.Type, string(input[span.Start:span.End]))
	}

	// Output:
	// {"type":[{"name":"Apple"}]}
	// $.type[].name string Apple
}

// ExampleDocument_Patch changes scalar fields while preserving a comment and single quotes.
func ExampleDocument_Patch() {
	input := []byte(
		`<types><!-- fruit --><type name='Apple'><nominal>10</nominal><cost>1</cost></type></types>`,
	)

	doc, err := editor.Parse(dzce.KindTypes, "types.xml", input)
	if err != nil {
		panic(err)
	}

	out, err := doc.Patch(
		editor.Edit{Path: "/type/0/nominal", Value: json.RawMessage("25")},
		editor.Edit{Op: editor.Add, Path: "/type/0/min", Value: json.RawMessage("5")},
		editor.Edit{Op: editor.Remove, Path: "/type/0/cost"},
	)
	if err != nil {
		panic(err)
	}

	fmt.Println(string(out))

	// Output: <types><!-- fruit --><type name='Apple'><nominal>25</nominal><min>5</min></type></types>
}

// ExampleComplete_xml completes a partially typed attribute.
func ExampleComplete_xml() {
	const input = `<types>
  <type name="Apple">
    <usage name="Town"/>
  </type>
</types>`

	caret := strings.LastIndex(input, "name") + len("na")
	if cursor, ok := editor.Complete(dzce.KindTypes, []byte(input[:caret])); ok {
		fmt.Println(cursor.Pointer, cursor.Candidates)
	}

	// Output:
	// /type/0/usage/0 [name]
}

// ExampleComplete_json offers a missing gameplay property while typing.
func ExampleComplete_json() {
	const input = `{"WorldsData":{"lightingConfig":2}}`

	caret := strings.Index(input, "lightingConfig") + len("light")
	if cursor, ok := editor.Complete(dzce.KindGameplay, []byte(input[:caret])); ok {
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

	doc, err := editor.Parse(dzce.KindTypes, "types.xml", input)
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

// ExampleDocument_Plan locates the original JSON value replaced by an editor.
func ExampleDocument_Plan() {
	input := []byte(`{"WorldsData": {"lightingConfig": 1}}`)

	doc, err := editor.Parse(dzce.KindGameplay, "cfggameplay.json", input)
	if err != nil {
		panic(err)
	}

	changes, err := doc.Plan(editor.Edit{
		Path:  "/WorldsData/lightingConfig",
		Value: json.RawMessage("0"),
	})
	if err != nil {
		panic(err)
	}

	for _, change := range changes {
		old := input[change.Span.Start:change.Span.End]
		fmt.Printf("%s -> %s\n", old, change.Text)
	}

	// Output: 1 -> 0
}

// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package project_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/woozymasta/dzce"
	"github.com/woozymasta/dzce/diagnostic"
	"github.com/woozymasta/dzce/model"
	"github.com/woozymasta/dzce/project"
	"github.com/woozymasta/dzce/validate"
)

// ExampleOpen locates an inherited field and its overriding declaration.
func ExampleOpen() {
	mission, err := project.Open(context.Background(), project.Options{
		Baseline: []project.MergeSource{{Path: "db/types.xml"}},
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

	definition, _ := mission.Definition("type", "Apple")
	origin, _ := mission.Origin(dzce.KindTypes, "/type/0/min")
	fmt.Println(definition.Path, origin.Path)

	// Output: mod/fruit.xml db/types.xml
}

// ExampleProject_BuildOverride changes a target count while leaving the minimum inherited.
func ExampleProject_BuildOverride() {
	mission, err := project.Open(context.Background(), project.Options{
		Baseline: []project.MergeSource{{Path: "types.xml"}},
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

	data, err := mission.BuildOverride(dzce.KindTypes, desired)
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

	if err := os.WriteFile(
		filepath.Join(coreDir, "types.xml"), []byte(`<types/>`), 0o600,
	); err != nil {
		panic(err)
	}

	merged, err := project.LoadMergedEconomyCore(
		filepath.Join(dir, "cfgeconomycore.xml"),
	)
	if err != nil {
		panic(err)
	}

	value, ok := merged.Get(dzce.KindTypes)
	if !ok {
		panic("types document not found")
	}

	fmt.Println(len(merged.Sources), len(value.(*model.TypesFile).Types))

	// Output: 1 0
}

// ExampleProject_Validate checks an event against the active item catalog.
func ExampleProject_Validate() {
	mission, err := project.Open(context.Background(), project.Options{
		Baseline: []project.MergeSource{
			{Path: "db/types.xml"},
			{Path: "db/events.xml"},
		},
		Drafts: map[string][]byte{
			"db/types.xml": []byte(`<types><type name="Apple"/></types>`),
			"db/events.xml": []byte(`<events>
  <event name="Fruit">
    <children><child type="Pear"/></children>
  </event>
</events>`),
		},
	})
	if err != nil {
		panic(err)
	}

	findings := mission.Validate(validate.Default)
	for i := range findings {
		finding := &findings[i]
		if finding.Code == diagnostic.CrossRefMissingType {
			fmt.Println(finding.Path, finding.Start.Line, finding.Pointer)
		}
	}

	// Output: db/events.xml 3 /event/0/children/child/0/type
}

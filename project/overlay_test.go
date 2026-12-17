// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package project

import (
	"fmt"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/woozymasta/dzce"
	"github.com/woozymasta/dzce/diagnostic"
	"github.com/woozymasta/dzce/internal/testutil"
	"github.com/woozymasta/dzce/model"
	"github.com/woozymasta/dzce/validate"
)

// TestGlobalsConflictRollback ensures rejected includes cannot affect later siblings.
func TestGlobalsConflictRollback(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	core := filepath.Join(dir, "core.xml")
	testutil.WriteFile(t, core, `<economycore><ce>
    <file name="a.xml" type="globals"/>
    <file name="b.xml" type="globals"/>
    <file name="c.xml" type="globals"/>
</ce></economycore>`)

	testutil.WriteFile(t, filepath.Join(dir, "a.xml"), `<variables>
	<var name="X" type="0" value="1"/>
</variables>`)

	testutil.WriteFile(t, filepath.Join(dir, "b.xml"), `<variables>
	<var name="Y" type="0" value="1"/><var name="X" type="1" value="1"/>
</variables>`)

	testutil.WriteFile(t, filepath.Join(dir, "c.xml"), `<variables>
	<var name="Y" type="1" value="1"/>
</variables>`)

	ds := ValidateEconomyCore(core, validate.Default)
	if len(ds) != 1 ||
		filepath.Base(ds[0].Path) != "b.xml" ||
		ds[0].Code != diagnostic.MergeLoadFailed {
		t.Fatal(ds)
	}
}

// TestWeatherOverlay distinguishes absent switches from explicit zeroes.
func TestWeatherOverlay(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	core := filepath.Join(dir, "core.xml")
	testutil.WriteFile(t, core, `<economycore><ce>
    <file name="a.xml" type="weather"/>
    <file name="b.xml" type="weather"/>
</ce></economycore>`)

	testutil.WriteFile(t, filepath.Join(dir, "a.xml"), `<weather enable="1" reset="1">
	<fog/>
</weather>`)

	testutil.WriteFile(t, filepath.Join(dir, "b.xml"), `<weather reset="0">
	<rain/>
</weather>`)

	cfg, err := LoadMergedEconomyCoreWithOptions(
		core, MergeOptions{RelaxedIncludeTypes: true},
	)
	if err != nil {
		t.Fatal(err)
	}

	w := cfg.Values[dzce.KindWeather].(*model.WeatherFile)
	if w.Reset != 0 || w.Enable != 1 || w.Rain == nil || w.Fog == nil {
		t.Fatalf("wrong overlay: %+v", w)
	}
}

// TestTypesOverlayOrder preserves first-match lookup and incoming order for repeated names.
func TestTypesOverlayOrder(t *testing.T) {
	t.Parallel()

	left := &model.TypesFile{Types: []model.TypeDef{{Name: "A"}, {Name: "A"}}}
	right := &model.TypesFile{Types: []model.TypeDef{
		{Name: "a"},
		{Name: "A", Nominal: new(1)},
		{Name: "a", Min: new(2)},
	}}

	if _, err := mergeTypesValue(left, right); err != nil {
		t.Fatal(err)
	}

	if len(left.Types) != 3 ||
		left.Types[0].Nominal == nil ||
		left.Types[1].Nominal != nil ||
		left.Types[2].Min == nil {
		t.Fatal(left.Types)
	}
}

// BenchmarkMergeTypes measures overlays with all names present in the base.
func BenchmarkMergeTypes(b *testing.B) {
	for _, n := range []int{1000, 2000, 4000} {
		base := new(model.TypesFile)
		overlay := new(model.TypesFile)

		for j := range n {
			x := model.TypeDef{Name: fmt.Sprintf("Item%05d", j)}
			base.Types = append(base.Types, x)
			overlay.Types = append(overlay.Types, x)
		}

		b.Run(strconv.Itoa(n), func(b *testing.B) {
			for b.Loop() {
				if _, err := mergeTypesValue(base, overlay); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package ceproject

import (
	"testing"

	"github.com/woozymasta/dzce/model"
)

// TestRestoreTerritoryAttributes matches repeated names by geometry and rejects ambiguous tuples.
func TestRestoreTerritoryAttributes(t *testing.T) {
	config, err := model.DecodeXML[model.CEProjectConfigFile]([]byte(
		`<zg-config><territory-type-list>
		<territory-type name="herd">
			<territory name="North" visible="1" color="1">
				<zone name="Graze" x="1" d="25"/><zone name="Graze" x="2" d="94"/>
			</territory>
			<territory name="South" visible="0" color="1"><zone name="Graze" x="3" d="48"/></territory>
		</territory-type>
	</territory-type-list></zg-config>`,
	))
	if err != nil {
		t.Fatal(err)
	}

	files := ExtractTerritories(config)
	zones := files["herd"].Territories[0].Zones
	zones[0], zones[1] = zones[1], zones[0]

	ApplyTerritories(config, files)

	got := config.TerritoryTypeList.Types[0].Territories[0]
	if got.Name != "North" ||
		got.Visible != "1" ||
		got.Zones[0].D != "94" ||
		got.Zones[1].D != "25" {
		t.Fatalf("reordered territory = %+v", got)
	}

	zones[1] = zones[0]

	ApplyTerritories(config, files)

	for _, zone := range config.TerritoryTypeList.Types[0].Territories[0].Zones {
		if zone.D != "" {
			t.Fatalf("copied D to ambiguous zone: %+v", zone)
		}
	}
}

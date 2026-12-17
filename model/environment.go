// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package model

// EnvironmentTerritories configures territory spawning systems
// by including territory data files and binding those files to spawn behaviors.
type EnvironmentTerritories struct {
	// Files declare territory files that can be referenced by a territory's usable identifier.
	Files []EnvironmentTerritoryFile `json:"file,omitempty" xml:"file,omitempty"`

	// Territories bind each profile to its behavior, zone files, agent classes and settings.
	Territories []EnvironmentTerritory `json:"territory,omitempty" xml:"territory,omitempty"`
}

// EnvironmentTerritory connects a named territory profile to the behavior
// that consumes its zones and agent definitions.
type EnvironmentTerritory struct {
	// Type selects the territory system category, such as `Herd` or `Ambient`.
	Type string `json:"type,omitempty" xml:"type,attr,omitempty" jsonschema:"example=Herd"`

	// Name identifies the profile used by the corresponding Central Economy spawner or event configuration.
	Name string `json:"name,omitempty" xml:"name,attr,omitempty" jsonschema:"example=Deer"`

	// Behavior names the territory's behavior profile. For Herd territories, CE looks it up in a registry.
	Behavior string `json:"behavior,omitempty" xml:"behavior,attr,omitempty" jsonschema:"example=DZDeerGroupBeh"`

	// Files select zone data by direct path or by the filename stem of a registered file.
	Files []EnvironmentTerritoryFile `json:"file,omitempty" xml:"file,omitempty"`

	// Agents define the agent variants and game classes that may spawn in the territory.
	Agents []EnvironmentAgent `json:"agent,omitempty" xml:"agent,omitempty"`

	// Items provide named, behavior-specific settings as text values.
	Items []EnvironmentItem `json:"item,omitempty" xml:"item,omitempty"`
}

// EnvironmentAgent defines one agent variant and the classes available for that variant in a territory behavior.
type EnvironmentAgent struct {
	// Type is the agent variant used by this block, such as `Male` or `Female`.
	Type string `json:"type,omitempty" xml:"type,attr,omitempty" jsonschema:"example=Male"`

	// Chance is the selection weight for this agent variant.
	Chance string `json:"chance,omitempty" xml:"chance,attr,omitempty" jsonschema:"example=1"`

	// Spawns are the game classes this agent variant can create.
	Spawns []EnvironmentSpawn `json:"spawn,omitempty" xml:"spawn,omitempty"`

	// Items provide agent-specific settings consumed by the selected behavior.
	Items []EnvironmentItem `json:"item,omitempty" xml:"item,omitempty"`
}

// EnvironmentSpawn assigns a game class and selection weight to a territory agent variant.
type EnvironmentSpawn struct {
	// ConfigName is the game class name that may be spawned.
	ConfigName string `json:"configName,omitempty" xml:"configName,attr,omitempty" jsonschema:"example=Animal_GallusGallusDomesticus"`

	// Chance is the selection weight for this class within its agent variant.
	Chance string `json:"chance,omitempty" xml:"chance,attr,omitempty" jsonschema:"example=1"`
}

// EnvironmentItem stores one behavior-specific setting as a named text value.
type EnvironmentItem struct {
	// Name is the setting key interpreted by the selected territory behavior.
	Name string `json:"name,omitempty" xml:"name,attr,omitempty" jsonschema:"example=globalCountMax"`

	// Value is the setting value encoded as text.
	Value string `json:"val,omitempty" xml:"val,attr,omitempty" jsonschema:"example=50"`
}

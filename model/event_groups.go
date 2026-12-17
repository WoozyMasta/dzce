// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package model

// EventGroup defines the objects placed together when a position in cfgeventspawns.xml references this group.
type EventGroup struct {
	// Name is the composition identifier used by the `group` attribute in cfgeventspawns.xml.
	Name string `json:"name" xml:"name,attr" jsonschema:"example=Train_Abandoned_Cherno"`

	// Children are the objects in the composition.
	// Their positions are offsets from the event spawn position.
	Children []EventGroupChild `json:"child,omitempty" xml:"child,omitempty"`
}

// EventGroupChild defines one object and its placement or loot behavior within an event group.
type EventGroupChild struct {
	// Type is the game class spawned as this object in the composition.
	Type string `json:"type" xml:"type,attr" jsonschema:"example=StaticObj_Wreck_Train_742_Red_DE"`

	// Deloot sets the amount of dynamic-event loot requested for this object, overriding the default amount.
	Deloot string `json:"deloot,omitempty" xml:"deloot,attr,omitempty" jsonschema:"example=0"`

	// LootMax is the maximum number of random items requested for this event child.
	LootMax string `json:"lootmax,omitempty" xml:"lootmax,attr,omitempty" jsonschema:"example=3"`

	// LootMin is the minimum number of random items requested for this event child.
	LootMin string `json:"lootmin,omitempty" xml:"lootmin,attr,omitempty" jsonschema:"example=1"`

	// SpawnSecondary controls whether spawning this object starts its secondary infected event.
	SpawnSecondary string `json:"spawnsecondary,omitempty" xml:"spawnsecondary,attr,omitempty" jsonschema:"example=false"`

	// X is the horizontal X offset from the event spawn position.
	X string `json:"x,omitempty" xml:"x,attr,omitempty" jsonschema:"example=0"`

	// Z is the horizontal Z offset from the event spawn position.
	Z string `json:"z,omitempty" xml:"z,attr,omitempty" jsonschema:"example=0"`

	// A records the child object's yaw in degrees.
	// Keep it separate from the event anchor's angle.
	A string `json:"a,omitempty" xml:"a,attr,omitempty" jsonschema:"example=78.123"`

	// Y is the child's vertical offset from the event anchor.
	// Terrain snapping depends on placement.
	Y string `json:"y,omitempty" xml:"y,attr,omitempty" jsonschema:"example=1.9"`
}

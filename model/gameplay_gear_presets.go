// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package model

// GameplayGearPresetsFile defines character equipment presets loaded through
// `cfggameplay.json -> PlayerData.spawnGearPresetFiles`.
//
// The game selects a preset by weight during character creation
// and uses it to override the mission's `StartingEquipSetup` behavior.
// If the mission overrides `CreateCharacter` and chooses a character class there,
// `characterTypes` in these presets is ignored.
//
// The root JSON value is an array of presets.
type GameplayGearPresetsFile []GameplayGearPreset

// GameplayGearPreset defines the character classes, equipment slots,
// and cargo variants available for one starting loadout.
type GameplayGearPreset struct {
	// Name labels the preset for identification in configuration and logs.
	Name string `json:"name,omitempty"`

	// SpawnWeight determines the preset's selection probability relative to the other eligible presets.
	SpawnWeight *int `json:"spawnWeight,omitempty" jsonschema:"minimum=1"`

	// CharacterTypes list the survivor classes the preset can select at random.
	// An absent or empty list keeps the character type supplied at spawn.
	CharacterTypes []string `json:"characterTypes,omitempty"`

	// AttachmentSlotItemSets define weighted equipment choices
	// for character attachment slots such as body, back, and shoulders.
	AttachmentSlotItemSets []GameplayGearAttachmentSlotSet `json:"attachmentSlotItemSets,omitempty"`

	// DiscreteUnsortedItemSets define weighted cargo loadouts
	// added to the character independently of a specific attachment slot.
	DiscreteUnsortedItemSets []GameplayGearUnsortedSet `json:"discreteUnsortedItemSets,omitempty"`
}

// GameplayGearAttachmentSlotSet defines the candidate items for one character attachment slot.
type GameplayGearAttachmentSlotSet struct {
	// SlotName is the inventory slot name from CfgSlots, such as `Body`, `Back`, or `shoulderL`.
	SlotName string `json:"slotName,omitempty"`

	// DiscreteItemSets are the weighted alternative items that may occupy this slot.
	DiscreteItemSets []GameplayGearDiscreteItemSet `json:"discreteItemSets,omitempty"`
}

// GameplayGearDiscreteItemSet defines one weighted item choice and any cargo or attachments created inside it.
type GameplayGearDiscreteItemSet struct {
	// SpawnWeight controls how often this item is selected relative to other choices for the same slot.
	SpawnWeight *int `json:"spawnWeight,omitempty" jsonschema:"minimum=1"`

	// Attributes supplies the health and quantity ranges rolled for this item.
	Attributes *GameplayGearItemAttributes `json:"attributes,omitempty"`

	// QuickBarSlot assigns the item to a quickbar slot; -1 leaves it unassigned.
	QuickBarSlot *int `json:"quickBarSlot,omitempty" jsonschema:"minimum=-1"`

	// SimpleChildrenUseDefaultAttributes keeps the default attributes of simple child items when true.
	// When false, the item set supplies their health and quantity ranges.
	SimpleChildrenUseDefaultAttributes *bool `json:"simpleChildrenUseDefaultAttributes,omitempty"`

	// ItemType is the game class name of the item created in this slot.
	ItemType string `json:"itemType,omitempty"`

	// ComplexChildrenTypes are items created inside the selected item,
	// each with its own attributes, quickbar assignment, and optional simple cargo.
	ComplexChildrenTypes []GameplayGearComplexChild `json:"complexChildrenTypes,omitempty"`

	// SimpleChildrenTypes are game class names of child items created
	// inside the selected item without per-child settings.
	SimpleChildrenTypes []string `json:"simpleChildrenTypes,omitempty"`
}

// GameplayGearUnsortedSet defines one weighted cargo loadout
// that can be selected independently of a character attachment slot.
type GameplayGearUnsortedSet struct {
	// SpawnWeight controls how often this cargo loadout is selected relative to other loadouts.
	SpawnWeight *int `json:"spawnWeight,omitempty" jsonschema:"minimum=1"`

	// Attributes supplies health and quantity ranges for children that inherit the cargo set's settings.
	Attributes *GameplayGearItemAttributes `json:"attributes,omitempty"`

	// SimpleChildrenUseDefaultAttributes keeps the default attributes of simple child items when true.
	// When false, the cargo set supplies their health and quantity ranges.
	SimpleChildrenUseDefaultAttributes *bool `json:"simpleChildrenUseDefaultAttributes,omitempty"`

	// Name identifies the cargo loadout in configuration and diagnostics.
	Name string `json:"name,omitempty"`

	// ComplexChildrenTypes are cargo items with their own attributes,
	// quickbar assignment, and optional simple child items.
	ComplexChildrenTypes []GameplayGearComplexChild `json:"complexChildrenTypes,omitempty"`

	// SimpleChildrenTypes are game class names of cargo items created without per-item settings.
	SimpleChildrenTypes []string `json:"simpleChildrenTypes,omitempty"`
}

// GameplayGearComplexChild defines an item created inside a selected parent item or cargo loadout,
// with optional nested simple cargo.
type GameplayGearComplexChild struct {
	// ItemType is the game class name of the nested item to create.
	ItemType string `json:"itemType,omitempty"`

	// Attributes supplies the health and quantity ranges rolled for this item.
	Attributes *GameplayGearItemAttributes `json:"attributes,omitempty"`

	// QuickBarSlot assigns the item to a quickbar slot; -1 leaves it unassigned.
	QuickBarSlot *int `json:"quickBarSlot,omitempty" jsonschema:"minimum=-1"`

	// SimpleChildrenUseDefaultAttributes keeps the default attributes of simple child items when true.
	// When false, the parent item supplies their health and quantity ranges.
	SimpleChildrenUseDefaultAttributes *bool `json:"simpleChildrenUseDefaultAttributes,omitempty"`

	// SimpleChildrenTypes are game class names of items created inside this item without per-child settings.
	SimpleChildrenTypes []string `json:"simpleChildrenTypes,omitempty"`
}

// GameplayGearItemAttributes defines the inclusive numeric ranges
// from which item health and quantity are selected during spawning.
type GameplayGearItemAttributes struct {
	// HealthMin is the lower endpoint of the random fraction of full health.
	HealthMin *float64 `json:"healthMin,omitempty"`

	// HealthMax is the upper endpoint of the random fraction of full health.
	HealthMax *float64 `json:"healthMax,omitempty"`

	// QuantityMin is the lower fraction of the item's available quantity range.
	QuantityMin *float64 `json:"quantityMin,omitempty"`

	// QuantityMax is the upper fraction of the item's available quantity range.
	QuantityMax *float64 `json:"quantityMax,omitempty"`
}

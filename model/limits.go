// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package model

// LimitsCategoryList declares the category names that item types may use in their Central Economy filters.
type LimitsCategoryList struct {
	// Categories are category identifiers accepted by the economy's item definitions.
	Categories []NamedRef `json:"category,omitempty" xml:"category,omitempty"`
}

// LimitsTagList declares the tag names that item types may use in their Central Economy filters.
type LimitsTagList struct {
	// Tags are tag identifiers accepted by the economy's item definitions.
	Tags []NamedRef `json:"tag,omitempty" xml:"tag,omitempty"`
}

// LimitsUsageList declares location-purpose flags used to restrict where an item type can spawn.
type LimitsUsageList struct {
	// Usages are identifiers assigned to map areas and referenced by item spawn filters.
	Usages []NamedRef `json:"usage,omitempty" xml:"usage,omitempty"`
}

// LimitsValueList declares loot-tier flags used to restrict item spawning by map region or economy value.
type LimitsValueList struct {
	// Values are tier or value identifiers referenced by item spawn filters.
	Values []NamedRef `json:"value,omitempty" xml:"value,omitempty"`
}

// LimitsUserBindingList defines shorthand names that expand
// to several usage or value flags in Central Economy item definitions.
type LimitsUserBindingList struct {
	// Users are the named flag groups available to item definitions.
	Users []LimitsUserBinding `json:"user,omitempty" xml:"user,omitempty"`
}

// LimitsUserBinding maps one shorthand name to the usage or value flags it represents.
type LimitsUserBinding struct {
	// Name identifies a group of base flags. The group does not allocate a new bit.
	Name string `json:"name" xml:"name,attr" jsonschema:"example=TownVillage"`

	// Usages are the location-purpose flags included in this shorthand group.
	Usages []NamedRef `json:"usage,omitempty" xml:"usage,omitempty"`

	// Values are the loot-tier flags included in this shorthand group.
	Values []NamedRef `json:"value,omitempty" xml:"value,omitempty"`
}

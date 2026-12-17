// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package model

// ObjectSpawnerFile is a mission object list loaded through `cfggameplay.json -> WorldsData.objectSpawnersArr`.
// Its entries are spawned into the world when the mission starts.
// Large object lists can affect both server and client performance.
type ObjectSpawnerFile struct {
	// Objects are the map objects to create with the configured class or model, transform, and persistence behavior.
	Objects []ObjectSpawnerEntry `json:"Objects,omitempty"`
}

// ObjectSpawnerEntry defines one object placement created by the mission object spawner.
type ObjectSpawnerEntry struct {
	// Scale multiplies the size of the spawned object or model. The spawner treats zero as unit scale.
	Scale *float64 `json:"scale,omitempty"`

	// EnableCEPersistency enables normal CE lifetime and persistence handling at creation.
	// When disabled, eligible items can become persistent on pickup.
	// Static P3D placements ignore this setting.
	EnableCEPersistency *bool `json:"enableCEPersistency,omitempty"`

	// CustomString carries application-specific data in the placement record passed to the spawned class's
	// OnSpawnByObjectSpawner callback. Direct P3D placements skip the callback.
	CustomString *string `json:"customString,omitempty"`

	// Name is either a game config class name or a P3D model path.
	// P3D spawning is limited to DZ/plants, DZ/plants_bliss, DZ/plants_sakhal,
	// DZ/rocks, DZ/rocks_bliss, and DZ/rocks_sakhal.
	Name string `json:"name,omitempty"`

	// Pos is the object's world position as an X/Y/Z vector in meters; Y is the vertical coordinate.
	Pos []float64 `json:"pos,omitempty" jsonschema:"minItems=3,maxItems=3"`

	// YPR gives yaw, pitch and roll in degrees. Omit the field for the default orientation.
	YPR []float64 `json:"ypr,omitempty" jsonschema:"minItems=3,maxItems=3"`
}

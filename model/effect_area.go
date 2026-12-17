// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package model

// EffectAreaFile configures static world effect areas
// and the global safe destinations used by contaminated-area recovery logic.
// Static areas are created when the mission starts;
// dynamic contaminated areas are managed by Central Economy instead.
type EffectAreaFile struct {
	// Areas define the effect volumes and the script classes that manage them.
	Areas []EffectArea `json:"Areas,omitempty"`

	// SafePositions list world X/Z destinations for players connecting inside a contaminated area.
	// The game selects the nearest point in the horizontal plane and derives height from the terrain.
	SafePositions [][]float64 `json:"SafePositions,omitempty"`
}

// EffectArea binds an area name and geometry to the script classes
// that implement its trigger and gameplay effects.
type EffectArea struct {
	// Data defines the area's position, dimensions, and effect-specific settings.
	Data *EffectAreaData `json:"Data,omitempty"`

	// PlayerData defines optional particles and post-processing applied to players affected by this area.
	PlayerData *EffectAreaPlayerData `json:"PlayerData,omitempty"`

	// AreaName identifies the area in mission configuration and diagnostics.
	AreaName string `json:"AreaName,omitempty" jsonschema:"example=Ship-Bow"`

	// Type selects the script class that implements the area's gameplay behavior,
	// such as a static contaminated area.
	Type string `json:"Type,omitempty" jsonschema:"example=ContaminatedArea_Static"`

	// TriggerType selects the script trigger class that detects players inside the area.
	TriggerType string `json:"TriggerType,omitempty" jsonschema:"example=ContaminatedTrigger"`
}

// EffectAreaData defines the area's cylindrical bounds
// and the particle or timed-effect parameters consumed by its script class.
// Particle emitters are limited to 1,000 per area;
// large emitter counts can affect performance.
type EffectAreaData struct {
	// Radius is the horizontal radius of the area in meters.
	// The game skips the area when this value is zero or negative.
	Radius *float64 `json:"Radius,omitempty" jsonschema:"example=75"`

	// PosHeight is the distance in meters that the area extends above Pos.
	PosHeight *float64 `json:"PosHeight,omitempty" jsonschema:"example=20"`

	// NegHeight is the distance in meters that the area extends below Pos.
	NegHeight *float64 `json:"NegHeight,omitempty" jsonschema:"example=3"`

	// InnerRingCount sets the number of inner emitter rings for effects using ring placement.
	InnerRingCount *int `json:"InnerRingCount,omitempty"`

	// InnerPartDist sets emitter spacing in meters.
	// Static contaminated areas use it to calculate how many rings and emitters fit inside the area.
	InnerPartDist *int `json:"InnerPartDist,omitempty" jsonschema:"example=80"`

	// OuterRingToggle enables a separate outer ring of emitters for ring-based effects.
	OuterRingToggle *bool `json:"OuterRingToggle,omitempty"`

	// OuterPartDist sets the spacing in meters between emitters on the outer ring.
	OuterPartDist *int `json:"OuterPartDist,omitempty"`

	// OuterOffset adjusts the outer edge of the particle layout in meters.
	// Static fill extends coverage outward. Ring placement subtracts the offset from the radius.
	OuterOffset *int `json:"OuterOffset,omitempty" jsonschema:"example=30"`

	// VerticalLayers sets the number of additional vertical emitter layers. Zero disables stacking.
	VerticalLayers *int `json:"VerticalLayers,omitempty"`

	// VerticalOffset sets the vertical separation between emitter layers in meters.
	VerticalOffset *int `json:"VerticalOffset,omitempty"`

	// ParticleName is the resource path for particles emitted by the area.
	ParticleName *string `json:"ParticleName,omitempty" jsonschema:"example=graphics/particles/contaminated_area_gas_bigass"`

	// EffectInterval is the delay, in seconds,
	// between recurring effects for area types that implement timed effects.
	EffectInterval *int `json:"EffectInterval,omitempty" jsonschema:"example=7200"`

	// EffectDuration is how long, in seconds, a recurring effect
	// remains active for area types that implement timed effects.
	EffectDuration *int `json:"EffectDuration,omitempty" jsonschema:"example=180"`

	// EffectModifier enables the behavior variant defined by the area's effect class.
	EffectModifier *bool `json:"EffectModifier,omitempty"`

	// Pos is the area's center or anchor in world X/Y/Z coordinates.
	// It does not need to be placed on the terrain surface.
	Pos []float64 `json:"Pos,omitempty" jsonschema:"minItems=3,maxItems=3"`
}

// EffectAreaPlayerData selects the local visual effects applied to a player
// while the area behavior considers them affected.
type EffectAreaPlayerData struct {
	// AroundPartName is the particle resource rendered around the player.
	AroundPartName string `json:"AroundPartName,omitempty" jsonschema:"example=graphics/particles/contaminated_area_gas_around"`

	// TinyPartName is the particle resource rendered close to the camera.
	TinyPartName string `json:"TinyPartName,omitempty" jsonschema:"example=graphics/particles/contaminated_area_gas_around_tiny"`

	// PPERequesterType is the post-processing requester class used for the player's screen effect.
	PPERequesterType string `json:"PPERequesterType,omitempty" jsonschema:"example=PPERequester_ContaminatedAreaTint"`
}

// JSONSchemaProperty describes fixed coordinate sizes while retaining input lengths for diagnostics.
func (EffectAreaFile) JSONSchemaProperty(name string) any {
	if name == "SafePositions" {
		return [][2]float64(nil)
	}

	return nil
}

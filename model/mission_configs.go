// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package model

// BunkerBroadcastFile configures the bunker locations, broadcast schedule, access-code options, and Morse playback.
// The mission enables broadcasts through WorldsData.bunkerBroadcastEnabled in cfggameplay.json.
type BunkerBroadcastFile struct {
	// BunkerSettings sets how many bunkers participate in a broadcast batch and how their access codes are generated.
	BunkerSettings *BunkerBroadcastBunkerSettings `json:"bunkerSettings,omitempty"`

	// SchedulerSettings controls batch lifetime, report cadence, and the in-game time windows when broadcasts may run.
	SchedulerSettings *BunkerBroadcastSchedulerSettings `json:"schedulerSettings,omitempty"`

	// PlaybackSettings controls Morse tone lengths, pauses, and repetitions.
	PlaybackSettings *BunkerBroadcastPlaybackSettings `json:"playbackSettings,omitempty"`

	// Proxies list the world positions associated with bunker broadcasts.
	Proxies []BunkerBroadcastProxy `json:"proxies,omitempty"`
}

// BunkerBroadcastBunkerSettings controls bunker selection and access-code generation for each broadcast batch.
type BunkerBroadcastBunkerSettings struct {
	// NumberOfActive sets how many bunkers receive fresh codes in each batch.
	NumberOfActive *int `json:"numberOfActive,omitempty" jsonschema:"minimum=1,maximum=30,example=3"`

	// LockCodeLength sets the number of characters in each generated code.
	LockCodeLength *int `json:"lockCodeLength,omitempty" jsonschema:"minimum=3,maximum=6,example=4"`

	// LockCodeMode selects digits only (0) or alphanumeric characters (1).
	LockCodeMode *int `json:"lockCodeMode,omitempty" jsonschema:"enum=0,enum=1,example=0"`
}

// BunkerBroadcastSchedulerSettings configures when broadcasts are scheduled
// and how long each generated batch remains active.
type BunkerBroadcastSchedulerSettings struct {
	// BatchLifetimeLength sets how long a batch remains active in game minutes.
	BatchLifetimeLength *int `json:"batchLifetimeLength,omitempty" jsonschema:"minimum=1,maximum=1000,example=720"`

	// ReportInterval sets the time between scheduler reports in game minutes.
	ReportInterval *int `json:"reportInterval,omitempty" jsonschema:"minimum=1,maximum=120,example=10"`

	// Periods list in-game broadcast windows. A window may continue past midnight.
	Periods []BunkerBroadcastPeriod `json:"periods,omitempty"`
}

// BunkerBroadcastPeriod defines one allowed window on the in-game clock.
type BunkerBroadcastPeriod struct {
	// StartTime opens the broadcast window at the specified in-game time in HHMM format.
	StartTime string `json:"startTime,omitempty" jsonschema:"minLength=4,maxLength=4,example=1745"`

	// EndTime closes the broadcast window at the specified in-game time in HHMM format.
	EndTime string `json:"endTime,omitempty" jsonschema:"minLength=4,maxLength=4,example=0600"`
}

// BunkerBroadcastPlaybackSettings controls the timing and repetition of Morse messages sent by bunker broadcasts.
type BunkerBroadcastPlaybackSettings struct {
	// DotDuration is the sound duration of one Morse dot, in seconds.
	DotDuration *float64 `json:"dotDuration,omitempty" jsonschema:"minimum=0.1,maximum=5,example=0.5"`

	// DashDuration is the sound duration of one Morse dash, in seconds.
	DashDuration *float64 `json:"dashDuration,omitempty" jsonschema:"minimum=0.1,maximum=5,example=1.5"`

	// SymbolGapDuration is the pause between symbols within a Morse character, in seconds.
	SymbolGapDuration *float64 `json:"symbolGapDuration,omitempty" jsonschema:"minimum=0.1,maximum=5,example=0.4"`

	// WordGapDuration is the pause between Morse words, in seconds.
	WordGapDuration *float64 `json:"wordGapDuration,omitempty" jsonschema:"minimum=0.1,maximum=5,example=2.2"`

	// PauseBetweenBunkers is the pause before playback moves to the next bunker, in seconds.
	PauseBetweenBunkers *float64 `json:"pauseBetweenBunkers,omitempty" jsonschema:"minimum=0.5,maximum=10,example=6"`

	// MessageRepetitions counts additional playbacks of the complete message.
	MessageRepetitions *int `json:"messageRepetitions,omitempty" jsonschema:"minimum=0,maximum=5,example=1"`

	// BunkerRepetitions counts additional playbacks for the current bunker before moving to the next.
	BunkerRepetitions *int `json:"bunkerRepetitions,omitempty" jsonschema:"minimum=0,maximum=3,example=0"`
}

// BunkerBroadcastProxy stores a world-space position
// where the game creates a proxy object for the bunker broadcast system.
type BunkerBroadcastProxy struct {
	// Position is the proxy's X, Y, and Z world coordinate.
	// The position should correspond to a bunker location that can be activated by the broadcast.
	Position []float64 `json:"position,omitempty" jsonschema:"minItems=3,maxItems=3"`
}

// ExternalLocksFile configures brute-force protection for external locks.
type ExternalLocksFile struct {
	// LocksSettings contains gameplay limits applied when players try external locks.
	LocksSettings *GameplayExternalLockData `json:"locksSettings,omitempty"`
}

// PlayerRestrictedAreaFile defines a restricted player area and safe positions for that area.
// The file is loaded through `cfggameplay.json -> WorldsData.playerRestrictedAreaFiles`.
type PlayerRestrictedAreaFile struct {
	// AreaName is an optional label used to identify the area in game diagnostics.
	AreaName string `json:"areaName,omitempty" jsonschema:"example=RestrictedAreaWarheadStorage"`

	// PRABoxes define rotated 3D boxes.
	// Each box contains three XYZ vectors in order: size, rotation, and world position.
	PRABoxes [][][]float64 `json:"PRABoxes,omitempty"`

	// PRAPolygons define horizontal boundaries with at least three ordered world X/Z points per polygon.
	PRAPolygons [][][]float64 `json:"PRAPolygons,omitempty"`

	// SafePositions2D list world X/Z destinations whose height is taken from the terrain.
	SafePositions2D [][]float64 `json:"safePositions2D,omitempty"`

	// SafePositions3D list explicit XYZ destinations used when selecting a safe position for this area.
	SafePositions3D [][]float64 `json:"safePositions3D,omitempty"`
}

// JSONSchemaProperty describes the vectors inside each shape without padding malformed input during decoding.
func (PlayerRestrictedAreaFile) JSONSchemaProperty(name string) any {
	switch name {
	case "PRABoxes":
		return [][3][3]float64(nil)

	case "PRAPolygons":
		return [][][2]float64(nil)

	case "safePositions2D":
		return [][2]float64(nil)

	case "safePositions3D":
		return [][3]float64(nil)

	default:
		return nil
	}
}

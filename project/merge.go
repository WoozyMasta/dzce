// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package project

import (
	"fmt"
	"slices"

	"github.com/woozymasta/dzce/areaflags"
	"github.com/woozymasta/dzce/model"
)

// globalTypeConflictError identifies the incoming variable that stopped the merge.
type globalTypeConflictError struct {
	error     // error describes the mismatched types and wraps ErrMergeConflict.
	index int // index is the variable ordinal in the incoming document.
}

// mergeTypesValue merges `types.xml` by type name with override semantics.
func mergeTypesValue(left, right *model.TypesFile) (*model.TypesFile, error) {
	if len(right.Types) == 0 {
		return left, nil
	}

	// Preserve the first occurrence when the base already contains duplicates.
	indices := make(map[string]int, len(left.Types))
	for i := range slices.Backward(left.Types) {
		indices[left.Types[i].Name] = i
	}

	for i := range right.Types {
		inType := &right.Types[i]

		index, found := indices[inType.Name]
		if !found {
			indices[inType.Name] = len(left.Types)
			left.Types = append(left.Types, *inType)

			continue
		}

		mergeTypeDef(&left.Types[index], inType)
	}

	return left, nil
}

// mergeEventsValue merges `events.xml` by event name.
func mergeEventsValue(left, right *model.EventsFile) (*model.EventsFile, error) {
	for i := range right.Events {
		inEvent := &right.Events[i]

		index := findEventDefByName(left.Events, inEvent.Name)
		if index == -1 {
			left.Events = append(left.Events, *inEvent)

			continue
		}

		mergeEventDef(&left.Events[index], inEvent)
	}

	return left, nil
}

// mergeEconomyValue overlays `economy.xml` section pointers.
func mergeEconomyValue(left, right *model.EconomyFile) (*model.EconomyFile, error) {
	replaceIfNonNil(&left.Dynamic, right.Dynamic)
	replaceIfNonNil(&left.Animals, right.Animals)
	replaceIfNonNil(&left.Zombies, right.Zombies)
	replaceIfNonNil(&left.Vehicles, right.Vehicles)
	replaceIfNonNil(&left.Randoms, right.Randoms)
	replaceIfNonNil(&left.Custom, right.Custom)
	replaceIfNonNil(&left.Building, right.Building)
	replaceIfNonNil(&left.Player, right.Player)

	return left, nil
}

// mergeGlobalsValue merges globals variables by name.
func mergeGlobalsValue(left, right *model.GlobalsFile) (*model.GlobalsFile, error) {
	// Tree analysis continues after a conflict. Publish only complete overlays.
	vars := slices.Clone(left.Vars)
	for i, inVar := range right.Vars {
		index := findGlobalVarByName(vars, inVar.Name)
		if index == -1 {
			vars = append(vars, inVar)

			continue
		}

		if vars[index].Type != inVar.Type {
			err := fmt.Errorf(
				"%w: globals variable %q type mismatch (%d != %d)",
				ErrMergeConflict,
				inVar.Name,
				vars[index].Type,
				inVar.Type,
			)

			return nil, &globalTypeConflictError{index: i, error: err}
		}

		vars[index].Value = inVar.Value
	}

	left.Vars = vars

	return left, nil
}

// mergeMessagesValue appends messages entries.
func mergeMessagesValue(left, right *model.MessagesFile) (*model.MessagesFile, error) {
	left.Messages = append(left.Messages, right.Messages...)

	return left, nil
}

// mergeSpawnableTypesValue merges `cfgspawnabletypes.xml` by type name.
func mergeSpawnableTypesValue(left, right *model.SpawnableTypesFile) (*model.SpawnableTypesFile, error) {
	for _, inType := range right.Types {
		index := findSpawnableTypeDefByName(left.Types, inType.Name)
		if index == -1 {
			left.Types = append(left.Types, inType)

			continue
		}

		left.Types[index] = mergeSpawnableTypeDef(left.Types[index], inType)
	}

	return left, nil
}

// mergeTypeDef overlays one type definition with include payload values.
func mergeTypeDef(merged, incoming *model.TypeDef) {
	merged.Name = incoming.Name

	replaceIfNonNil(&merged.Nominal, incoming.Nominal)
	replaceIfNonNil(&merged.Lifetime, incoming.Lifetime)
	replaceIfNonNil(&merged.Restock, incoming.Restock)
	replaceIfNonNil(&merged.Min, incoming.Min)
	replaceIfNonNil(&merged.QuantityMin, incoming.QuantityMin)
	replaceIfNonNil(&merged.QuantityMax, incoming.QuantityMax)
	replaceIfNonNil(&merged.Cost, incoming.Cost)
	replaceIfNonNil(&merged.Flags, incoming.Flags)

	if len(incoming.Categories) > 0 {
		merged.Categories = incoming.Categories
	}

	if len(incoming.Usages) > 0 {
		merged.Usages = incoming.Usages
	}

	if len(incoming.Tags) > 0 {
		merged.Tags = incoming.Tags
	}

	if len(incoming.Values) > 0 {
		merged.Values = incoming.Values
	}
}

// findEventDefByName returns index of event entry by name.
func findEventDefByName(items []model.EventDef, name string) int {
	for index := range items {
		if items[index].Name == name {
			return index
		}
	}

	return -1
}

// mergeEventDef overlays one event definition with include payload values.
func mergeEventDef(merged, incoming *model.EventDef) {
	merged.Name = incoming.Name

	replaceIfNonNil(&merged.Nominal, incoming.Nominal)
	replaceIfNonNil(&merged.Min, incoming.Min)
	replaceIfNonNil(&merged.Max, incoming.Max)
	replaceIfNonNil(&merged.Lifetime, incoming.Lifetime)
	replaceIfNonNil(&merged.Restock, incoming.Restock)
	replaceIfNonNil(&merged.SafeRadius, incoming.SafeRadius)
	replaceIfNonNil(&merged.DistanceRadius, incoming.DistanceRadius)
	replaceIfNonNil(&merged.CleanupRadius, incoming.CleanupRadius)
	replaceIfNonNil(&merged.Secondary, incoming.Secondary)
	replaceIfNonNil(&merged.Flags, incoming.Flags)
	replaceIfNonNil(&merged.Position, incoming.Position)
	replaceIfNonNil(&merged.Limit, incoming.Limit)
	replaceIfNonNil(&merged.Active, incoming.Active)

	if incoming.Children == nil {
		return
	}

	if merged.Children == nil {
		merged.Children = &model.EventChildren{}
	}

	for _, inChild := range incoming.Children.Children {
		childIndex := findEventChildByType(merged.Children.Children, inChild.Type)
		if childIndex == -1 {
			merged.Children.Children = append(merged.Children.Children, inChild)

			continue
		}

		merged.Children.Children[childIndex] = mergeEventChild(
			merged.Children.Children[childIndex],
			inChild,
		)
	}
}

// findEventChildByType returns child index by type name.
func findEventChildByType(items []model.EventChild, name string) int {
	for index := range items {
		if items[index].Type == name {
			return index
		}
	}

	return -1
}

// mergeEventChild overlays one event child entry.
func mergeEventChild(current model.EventChild, incoming model.EventChild) model.EventChild {
	merged := current
	merged.Type = incoming.Type

	replaceIfNonNil(&merged.LootMax, incoming.LootMax)
	replaceIfNonNil(&merged.LootMin, incoming.LootMin)
	replaceIfNonNil(&merged.Max, incoming.Max)
	replaceIfNonNil(&merged.Min, incoming.Min)

	return merged
}

// findGlobalVarByName returns index of globals variable by name.
func findGlobalVarByName(items []model.GlobalVar, name string) int {
	for index := range items {
		if items[index].Name == name {
			return index
		}
	}

	return -1
}

// findSpawnableTypeDefByName returns index of spawnable type entry by name.
func findSpawnableTypeDefByName(items []model.SpawnableTypeDef, name string) int {
	for index := range items {
		if items[index].Name == name {
			return index
		}
	}

	return -1
}

// mergeSpawnableTypeDef overlays one spawnable type definition.
func mergeSpawnableTypeDef(
	current model.SpawnableTypeDef,
	incoming model.SpawnableTypeDef,
) model.SpawnableTypeDef {
	merged := current
	merged.Name = incoming.Name

	replaceIfNonNil(&merged.Damage, incoming.Damage)

	if incoming.Hoarder != nil || incoming.Unique != nil {
		merged.Hoarder = nil
		merged.Unique = nil
		merged.Hoarder = incoming.Hoarder
		merged.Unique = incoming.Unique
	}

	if len(incoming.Tags) > 0 {
		merged.Tags = incoming.Tags
	}

	if len(incoming.Cargo) > 0 {
		merged.Cargo = incoming.Cargo
	}

	if len(incoming.Attachments) > 0 {
		merged.Attachments = incoming.Attachments
	}

	return merged
}

// mergeRandomPresetsValue appends random preset entries.
func mergeRandomPresetsValue(left, right *model.RandomPresetsFile) (*model.RandomPresetsFile, error) {
	left.Cargo = append(left.Cargo, right.Cargo...)
	left.Attachments = append(left.Attachments, right.Attachments...)

	return left, nil
}

// mergeEnvironmentValue appends environment territories and file refs.
func mergeEnvironmentValue(left, right *model.EnvironmentFile) (*model.EnvironmentFile, error) {
	if right.Territories == nil {
		return left, nil
	}

	if left.Territories == nil {
		left.Territories = &model.EnvironmentTerritories{}
	}

	left.Territories.Files = append(left.Territories.Files, right.Territories.Files...)
	left.Territories.Territories = append(
		left.Territories.Territories,
		right.Territories.Territories...,
	)

	return left, nil
}

// mergeEventSpawnsValue appends event position entries.
func mergeEventSpawnsValue(left, right *model.EventSpawnsFile) (*model.EventSpawnsFile, error) {
	left.Events = append(left.Events, right.Events...)

	return left, nil
}

// mergeEventGroupsValue appends event group entries.
func mergeEventGroupsValue(left, right *model.EventGroupsFile) (*model.EventGroupsFile, error) {
	left.Groups = append(left.Groups, right.Groups...)

	return left, nil
}

// mergePlayerSpawnPointsValue overlays player spawn profiles.
func mergePlayerSpawnPointsValue(left, right *model.PlayerSpawnPointsFile) (*model.PlayerSpawnPointsFile, error) {
	if right.Fresh != nil {
		left.Fresh = right.Fresh
	}

	if right.Hop != nil {
		left.Hop = right.Hop
	}

	if right.Travel != nil {
		left.Travel = right.Travel
	}

	return left, nil
}

// mergeWeatherValue overlays weather branches.
func mergeWeatherValue(left, right *model.WeatherFile) (*model.WeatherFile, error) {
	if right.Overcast != nil {
		left.Overcast = right.Overcast
	}

	if right.Fog != nil {
		left.Fog = right.Fog
	}

	if right.Rain != nil {
		left.Rain = right.Rain
	}

	if right.WindMagnitude != nil {
		left.WindMagnitude = right.WindMagnitude
	}

	if right.WindDirection != nil {
		left.WindDirection = right.WindDirection
	}

	if right.Snowfall != nil {
		left.Snowfall = right.Snowfall
	}

	if right.Storm != nil {
		left.Storm = right.Storm
	}

	left.Reset = right.Reset
	left.Enable = right.Enable

	return left, nil
}

// mergeLimitsDefinitionValue appends limits categories/tags/usages/values.
func mergeLimitsDefinitionValue(left, right *model.LimitsDefinitionFile) (*model.LimitsDefinitionFile, error) {
	if right.Categories != nil {
		if left.Categories == nil {
			left.Categories = &model.LimitsCategoryList{}
		}

		left.Categories.Categories = append(
			left.Categories.Categories,
			right.Categories.Categories...,
		)
	}

	if right.Tags != nil {
		if left.Tags == nil {
			left.Tags = &model.LimitsTagList{}
		}

		left.Tags.Tags = append(left.Tags.Tags, right.Tags.Tags...)
	}

	if right.UsageFlags != nil {
		if left.UsageFlags == nil {
			left.UsageFlags = &model.LimitsUsageList{}
		}

		left.UsageFlags.Usages = append(
			left.UsageFlags.Usages,
			right.UsageFlags.Usages...,
		)
	}

	if right.ValueFlags != nil {
		if left.ValueFlags == nil {
			left.ValueFlags = &model.LimitsValueList{}
		}

		left.ValueFlags.Values = append(
			left.ValueFlags.Values,
			right.ValueFlags.Values...,
		)
	}

	return left, nil
}

// mergeLimitsDefinitionUserValue appends user alias usage/value entries.
func mergeLimitsDefinitionUserValue(
	left, right *model.LimitsDefinitionUserFile,
) (*model.LimitsDefinitionUserFile, error) {
	if right.UsageFlags != nil {
		if left.UsageFlags == nil {
			left.UsageFlags = &model.LimitsUserBindingList{}
		}

		left.UsageFlags.Users = append(left.UsageFlags.Users, right.UsageFlags.Users...)
	}

	if right.ValueFlags != nil {
		if left.ValueFlags == nil {
			left.ValueFlags = &model.LimitsUserBindingList{}
		}

		left.ValueFlags.Users = append(left.ValueFlags.Users, right.ValueFlags.Users...)
	}

	return left, nil
}

// mergeIgnoreListValue appends ignored class names.
func mergeIgnoreListValue(left, right *model.IgnoreListFile) (*model.IgnoreListFile, error) {
	left.Types = append(left.Types, right.Types...)

	return left, nil
}

// mergeTerritoryValue appends territory blocks.
func mergeTerritoryValue(left, right *model.TerritoryFile) (*model.TerritoryFile, error) {
	left.Territories = append(left.Territories, right.Territories...)

	return left, nil
}

// mergeUndergroundTriggersValue appends underground trigger entries.
func mergeUndergroundTriggersValue(left, right *model.UndergroundTriggersFile) (*model.UndergroundTriggersFile, error) {
	left.Triggers = append(left.Triggers, right.Triggers...)

	return left, nil
}

// mergeEffectAreaValue appends effect areas and safe positions.
func mergeEffectAreaValue(left, right *model.EffectAreaFile) (*model.EffectAreaFile, error) {
	left.Areas = append(left.Areas, right.Areas...)
	left.SafePositions = append(left.SafePositions, right.SafePositions...)

	return left, nil
}

// mergeGameplayValue overlays top-level cfggameplay branches.
func mergeGameplayValue(left, right *model.GameplayFile) (*model.GameplayFile, error) {
	replaceIfNonNil(&left.Version, right.Version)
	replaceIfNonNil(&left.GeneralData, right.GeneralData)
	replaceIfNonNil(&left.PlayerData, right.PlayerData)
	replaceIfNonNil(&left.WorldsData, right.WorldsData)
	replaceIfNonNil(&left.BaseBuildingData, right.BaseBuildingData)
	replaceIfNonNil(&left.UIData, right.UIData)
	replaceIfNonNil(&left.MapData, right.MapData)
	replaceIfNonNil(&left.VehicleData, right.VehicleData)
	replaceIfNonNil(&left.ExternalLockData, right.ExternalLockData)
	replaceIfNonNil(&left.SandstormData, right.SandstormData)

	return left, nil
}

// mergeGameplayGearPresetsValue appends gameplay gear presets.
func mergeGameplayGearPresetsValue(left, right *model.GameplayGearPresetsFile) (*model.GameplayGearPresetsFile, error) {
	*left = append(*left, (*right)...)

	return left, nil
}

// mergeObjectSpawnerValue appends object spawner entries.
func mergeObjectSpawnerValue(left, right *model.ObjectSpawnerFile) (*model.ObjectSpawnerFile, error) {
	left.Objects = append(left.Objects, right.Objects...)

	return left, nil
}

// mergeCEProjectConfigValue replaces previous CEProject config with incoming payload.
func mergeCEProjectConfigValue(_, right *model.CEProjectConfigFile) (*model.CEProjectConfigFile, error) {
	return right, nil
}

// mergeAreaFlagsMapValue replaces previous `areaflags.map` payload.
func mergeAreaFlagsMapValue(_, right *areaflags.Map) (*areaflags.Map, error) {
	return right, nil
}

// mergeMapGroupProtoValue appends map group prototype data.
func mergeMapGroupProtoValue(left, right *model.MapGroupProtoFile) (*model.MapGroupProtoFile, error) {
	mergeMapPrototypeContent(left, right)

	return left, nil
}

// mergeMapClusterProtoValue appends map cluster prototype data.
func mergeMapClusterProtoValue(left, right *model.MapClusterProtoFile) (*model.MapClusterProtoFile, error) {
	mergeMapPrototypeContent((*model.MapGroupProtoFile)(left), (*model.MapGroupProtoFile)(right))

	return left, nil
}

// mergeMapGroupPosValue appends map group position entries.
func mergeMapGroupPosValue(left, right *model.MapGroupPosFile) (*model.MapGroupPosFile, error) {
	left.Groups = append(left.Groups, right.Groups...)

	return left, nil
}

// mergeMapGroupDirtValue appends map group dirt entries.
func mergeMapGroupDirtValue(left, right *model.MapGroupDirtFile) (*model.MapGroupDirtFile, error) {
	left.Groups = append(left.Groups, right.Groups...)

	return left, nil
}

// mergeMapGroupClusterValue appends map group cluster entries.
func mergeMapGroupClusterValue(left, right *model.MapGroupClusterFile) (*model.MapGroupClusterFile, error) {
	left.Groups = append(left.Groups, right.Groups...)

	return left, nil
}

// mergeMapPrototypeContent merges fields shared by map prototype files.
func mergeMapPrototypeContent(left, right *model.MapGroupProtoFile) {
	if right.Defaults != nil {
		if left.Defaults == nil {
			left.Defaults = &model.MapPrototypeDefaults{}
		}

		leftDefaults := left.Defaults
		leftDefaults.Defaults = append(
			leftDefaults.Defaults,
			right.Defaults.Defaults...,
		)
	}

	if right.Clusters != nil {
		if left.Clusters == nil {
			left.Clusters = &model.MapPrototypeExports{}
		}

		leftClusters := left.Clusters
		leftClusters.Exports = append(
			leftClusters.Exports,
			right.Clusters.Exports...,
		)
	}

	left.Groups = append(left.Groups, right.Groups...)
	left.ClusterGroups = append(left.ClusterGroups, right.ClusterGroups...)
}

// replaceIfNonNil overwrites target pointer when incoming pointer is non-nil.
func replaceIfNonNil[T any](target **T, incoming *T) {
	if incoming == nil {
		return
	}

	*target = incoming
}

// Unwrap preserves errors.Is checks for ErrMergeConflict.
func (e *globalTypeConflictError) Unwrap() error {
	return e.error
}

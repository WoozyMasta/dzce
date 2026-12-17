// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package project

import (
	"fmt"

	"github.com/woozymasta/dzce"
	"github.com/woozymasta/dzce/model"
)

// mergeHandlers selects the merge policy for subsequent documents of each kind.
var mergeHandlers = map[dzce.Kind]mergeValueFunc{
	dzce.KindTypes:                mergeWith(mergeTypesValue),
	dzce.KindEvents:               mergeWith(mergeEventsValue),
	dzce.KindEconomy:              mergeWith(mergeEconomyValue),
	dzce.KindGlobals:              mergeWith(mergeGlobalsValue),
	dzce.KindMessages:             mergeWith(mergeMessagesValue),
	dzce.KindSpawnableTypes:       mergeWith(mergeSpawnableTypesValue),
	dzce.KindRandomPresets:        mergeWith(mergeRandomPresetsValue),
	dzce.KindEnvironment:          mergeWith(mergeEnvironmentValue),
	dzce.KindEventSpawns:          mergeWith(mergeEventSpawnsValue),
	dzce.KindEventGroups:          mergeWith(mergeEventGroupsValue),
	dzce.KindPlayerSpawnPoints:    mergeWith(mergePlayerSpawnPointsValue),
	dzce.KindWeather:              mergeWith(mergeWeatherValue),
	dzce.KindLimitsDefinition:     mergeWith(mergeLimitsDefinitionValue),
	dzce.KindLimitsDefinitionUser: mergeWith(mergeLimitsDefinitionUserValue),
	dzce.KindIgnoreList:           mergeWith(mergeIgnoreListValue),
	dzce.KindTerritories:          mergeWith(mergeTerritoryValue),
	dzce.KindUndergroundTriggers:  mergeWith(mergeUndergroundTriggersValue),
	dzce.KindEffectArea:           mergeWith(mergeEffectAreaValue),
	dzce.KindGameplay:             mergeWith(mergeGameplayValue),
	dzce.KindGameplayGearPresets:  mergeWith(mergeGameplayGearPresetsValue),
	dzce.KindObjectSpawner:        mergeWith(mergeObjectSpawnerValue),
	dzce.KindCEProjectConfig:      mergeWith(mergeCEProjectConfigValue),
	dzce.KindAreaFlagsMap:         mergeWith(mergeAreaFlagsMapValue),
	dzce.KindMapGroupProto:        mergeWith(mergeMapGroupProtoValue),
	dzce.KindMapClusterProto:      mergeWith(mergeMapClusterProtoValue),
	dzce.KindMapGroupPos:          mergeWith(mergeMapGroupPosValue),
	dzce.KindMapGroupDirt:         mergeWith(mergeMapGroupDirtValue),
	dzce.KindMapGroupCluster:      mergeWith(mergeMapGroupClusterValue),
}

// mergeValueFunc is one per-kind merge implementation.
type mergeValueFunc func(kind dzce.Kind, current, incoming any) (any, error)

// mergeKindValue merges source payload into already merged payload by kind.
func mergeKindValue(kind dzce.Kind, current any, incoming any) (any, error) {
	if current == nil {
		return incoming, nil
	}

	handler, ok := mergeHandlers[kind]
	if !ok {
		return nil, fmt.Errorf("%w: %q", dzce.ErrUnsupportedKind, kind)
	}

	return handler(kind, current, incoming)
}

// mergeWith checks both decoded pointers once at the dynamic dispatch boundary.
func mergeWith[T any](merge func(*T, *T) (*T, error)) mergeValueFunc {
	return func(kind dzce.Kind, current, incoming any) (any, error) {
		left, ok := current.(*T)
		right, valid := incoming.(*T)

		if !ok || !valid || left == nil || right == nil {
			return nil, fmt.Errorf("%w for %s", model.ErrUnsupportedValue, kind)
		}

		return merge(left, right)
	}
}

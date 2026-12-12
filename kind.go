// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"path/filepath"
	"strings"

	"github.com/woozymasta/bimime"
)

const (
	// KindUnknown is used when file kind cannot be detected.
	KindUnknown Kind = ""

	// KindTypes maps to db/types.xml.
	KindTypes Kind = "bi.ce.db.types"

	// KindEvents maps to db/events.xml.
	KindEvents Kind = "bi.ce.db.events"

	// KindEconomy maps to db/economy.xml.
	KindEconomy Kind = "bi.ce.db.economy"

	// KindGlobals maps to db/globals.xml.
	KindGlobals Kind = "bi.ce.db.globals"

	// KindMessages maps to db/messages.xml.
	KindMessages Kind = "bi.ce.db.messages"

	// KindSpawnableTypes maps to cfgspawnabletypes.xml.
	KindSpawnableTypes Kind = "bi.ce.cfgspawnabletypes"

	// KindRandomPresets maps to cfgrandompresets.xml.
	KindRandomPresets Kind = "bi.ce.cfgrandompresets"

	// KindEconomyCore maps to cfgeconomycore.xml.
	KindEconomyCore Kind = "bi.ce.cfgeconomycore"

	// KindEnvironment maps to cfgenvironment.xml.
	KindEnvironment Kind = "bi.ce.cfgenvironment"

	// KindEventSpawns maps to cfgeventspawns.xml.
	KindEventSpawns Kind = "bi.ce.cfgeventspawns"

	// KindEventGroups maps to cfgeventgroups.xml.
	KindEventGroups Kind = "bi.ce.cfgeventgroups"

	// KindPlayerSpawnPoints maps to cfgplayerspawnpoints.xml.
	KindPlayerSpawnPoints Kind = "bi.ce.cfgplayerspawnpoints"

	// KindWeather maps to cfgweather.xml.
	KindWeather Kind = "bi.ce.cfgweather"

	// KindLimitsDefinition maps to cfglimitsdefinition.xml.
	KindLimitsDefinition Kind = "bi.ce.cfglimitsdefinition"

	// KindLimitsDefinitionUser maps to cfglimitsdefinitionuser.xml.
	KindLimitsDefinitionUser Kind = "bi.ce.cfglimitsdefinitionuser"

	// KindIgnoreList maps to cfgignorelist.xml.
	KindIgnoreList Kind = "bi.ce.cfgignorelist"

	// KindTerritories maps to env/*_territories.xml files.
	KindTerritories Kind = "bi.ce.env.territories"

	// KindUndergroundTriggers maps to cfgundergroundtriggers.json.
	KindUndergroundTriggers Kind = "bi.ce.cfgundergroundtriggers"

	// KindEffectArea maps to cfgeffectarea.json.
	KindEffectArea Kind = "bi.ce.cfgeffectarea"

	// KindGameplay maps to cfggameplay.json.
	KindGameplay Kind = "bi.ce.cfggameplay"

	// KindBunkerBroadcast maps to cfgbunkerbroadcast.json.
	KindBunkerBroadcast Kind = "bi.ce.cfgbunkerbroadcast"

	// KindExternalLocks maps to cfgexternallocks.json.
	KindExternalLocks Kind = "bi.ce.cfgexternallocks"

	// KindGameplayGearPresets maps to JSON payloads listed in
	// `cfggameplay.json -> PlayerData.spawnGearPresetFiles`.
	KindGameplayGearPresets Kind = "bi.ce.gameplay-gear-presets"

	// KindObjectSpawner maps to JSON payloads listed in
	// `cfggameplay.json -> WorldsData.objectSpawnersArr`.
	KindObjectSpawner Kind = "bi.ce.object-spawner"

	// KindPlayerRestrictedArea maps to JSON payloads listed in
	// `cfggameplay.json -> WorldsData.playerRestrictedAreaFiles`.
	KindPlayerRestrictedArea Kind = "bi.ce.player-restricted-area"

	// KindCEProjectConfig maps to CEProject `mapname.xml` (`<zg-config>`).
	KindCEProjectConfig Kind = "bi.ce.ceproject-config"

	// KindAreaFlagsMap maps to `areaflags.map` binary payload.
	KindAreaFlagsMap Kind = "bi.world.areaflags-map"

	// KindMapGroupProto maps to mapgroupproto.xml.
	KindMapGroupProto Kind = "bi.ce.mapgroupproto"

	// KindMapClusterProto maps to mapclusterproto.xml.
	KindMapClusterProto Kind = "bi.ce.mapclusterproto"

	// KindMapGroupPos maps to mapgrouppos.xml.
	KindMapGroupPos Kind = "bi.ce.mapgrouppos"

	// KindMapGroupDirt maps to mapgroupdirt.xml.
	KindMapGroupDirt Kind = "bi.ce.mapgroupdirt"

	// KindMapGroupCluster maps to mapgroupcluster*.xml.
	KindMapGroupCluster Kind = "bi.ce.mapgroupcluster"
)

// Kind describes supported CE configuration file kind.
type Kind string

// KindFromEconomyCoreType maps `<file type="...">` from economycore to Kind.
//
// According to DayZ CE wiki mission file modding docs, include `type` values are limited to:
// types, spawnabletypes, globals, economy, events, messages.
// `economycore` is additionally accepted for recursive include expansion.
func KindFromEconomyCoreType(value string) Kind {
	return includes[lowerTrim(value)]
}

// ParseKind resolves a canonical identifier or a short alias.
// Use [KindFromEconomyCoreType] for strict include tokens.
func ParseKind(value string) Kind {
	key := lowerTrim(value)
	if _, ok := formats[Kind(key)]; ok {
		return Kind(key)
	}

	if kind := aliases[key]; kind != KindUnknown {
		return kind
	}

	return includes[key]
}

// DetectKind uses the filename alone.
func DetectKind(path string) Kind {
	if kind := filenames[strings.ToLower(filepath.Base(path))]; kind != KindUnknown {
		return kind
	}

	result := bimime.Analyze(path, nil, bimime.ProfileFast)

	return ParseKind(string(result.Type))
}

// DetectContent prefers recognized file names and inspects custom names by content.
func DetectContent(path string, data []byte) Kind {
	if kind := DetectKind(path); kind != KindUnknown {
		return kind
	}

	result := bimime.Analyze(path, data, bimime.ProfileNormal)
	kind := ParseKind(string(result.Type))

	if kind != KindUnknown {
		return kind
	}

	switch strings.ToLower(filepath.Ext(path)) {
	case ".json":
		// Gameplay references can give restricted areas arbitrary filenames.
		// Only top-level shape keys distinguish them from other mission data.
		if bytes.Contains(data, []byte(`"PRABoxes"`)) ||
			bytes.Contains(data, []byte(`"PRAPolygons"`)) {
			var fields map[string]json.RawMessage

			if json.Unmarshal(data, &fields) == nil &&
				(fields["PRABoxes"] != nil || fields["PRAPolygons"] != nil) {
				return KindPlayerRestrictedArea
			}
		}

	case ".xml":
		var root xml.Name

		if err := xml.Unmarshal(data, &root); err == nil {
			return roots[lowerTrim(root.Local)]
		}
	}

	return KindUnknown
}

// lowerTrim normalizes string token for maps and comparisons.
func lowerTrim(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

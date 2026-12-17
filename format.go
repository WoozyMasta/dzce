// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"fmt"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/woozymasta/dzce/areaflags"
	"github.com/woozymasta/dzce/model"
)

// catalog is the single list of supported file models, in display order.
var catalog = []*codec{
	xmlCodec[model.TypesFile](
		KindTypes, "types", "db/types.xml", "types"),
	xmlCodec[model.EventsFile](
		KindEvents, "events", "db/events.xml", "events"),
	xmlCodec[model.EconomyFile](
		KindEconomy, "economy", "db/economy.xml", "economy"),
	xmlCodec[model.GlobalsFile](
		KindGlobals, "globals", "db/globals.xml", "globals"),
	xmlCodec[model.MessagesFile](
		KindMessages, "messages", "db/messages.xml", "messages"),
	xmlCodec[model.SpawnableTypesFile](
		KindSpawnableTypes, "spawnable-types", "cfgspawnabletypes.xml", "spawnabletypes"),
	xmlCodec[model.RandomPresetsFile](
		KindRandomPresets, "random-presets", "cfgrandompresets.xml", ""),
	xmlCodec[model.EconomyCoreFile](
		KindEconomyCore, "economy-core", "cfgeconomycore.xml", "economycore"),
	xmlCodec[model.EnvironmentFile](
		KindEnvironment, "environment", "cfgenvironment.xml", ""),
	xmlCodec[model.EventSpawnsFile](
		KindEventSpawns, "event-spawns", "cfgeventspawns.xml", ""),
	xmlCodec[model.EventGroupsFile](
		KindEventGroups, "event-groups", "cfgeventgroups.xml", ""),
	xmlCodec[model.PlayerSpawnPointsFile](
		KindPlayerSpawnPoints, "player-spawn-points", "cfgplayerspawnpoints.xml", ""),
	xmlCodec[model.WeatherFile](
		KindWeather, "weather", "cfgweather.xml", ""),
	xmlCodec[model.LimitsDefinitionFile](
		KindLimitsDefinition, "limits-definition", "cfglimitsdefinition.xml", ""),
	xmlCodec[model.LimitsDefinitionUserFile](
		KindLimitsDefinitionUser, "limits-definition-user", "cfglimitsdefinitionuser.xml", ""),
	xmlCodec[model.IgnoreListFile](
		KindIgnoreList, "ignore-list", "cfgignorelist.xml", ""),
	xmlCodec[model.TerritoryFile](
		KindTerritories, "territory", "env/*_territories.xml", ""),
	xmlCodec[model.MapGroupProtoFile](
		KindMapGroupProto, "map-group-proto", "mapgroupproto.xml", ""),
	xmlCodec[model.MapClusterProtoFile](
		KindMapClusterProto, "map-cluster-proto", "mapclusterproto.xml", ""),
	xmlCodec[model.MapGroupPosFile](
		KindMapGroupPos, "map-group-pos", "mapgrouppos.xml", ""),
	xmlCodec[model.MapGroupDirtFile](
		KindMapGroupDirt, "map-group-dirt", "mapgroupdirt.xml", ""),
	xmlCodec[model.MapGroupClusterFile](
		KindMapGroupCluster, "map-group-cluster", "mapgroupcluster*.xml", ""),
	xmlCodec[model.CEProjectConfigFile](
		KindCEProjectConfig, "ce-project-config", "", ""),

	jsonCodec[model.UndergroundTriggersFile](
		KindUndergroundTriggers, "underground-triggers", "cfgundergroundtriggers.json"),
	jsonCodec[model.EffectAreaFile](
		KindEffectArea, "effect-area", "cfgeffectarea.json"),
	jsonCodec[model.GameplayFile](
		KindGameplay, "gameplay", "cfggameplay.json"),
	jsonCodec[model.BunkerBroadcastFile](
		KindBunkerBroadcast, "bunker-broadcast", "cfgbunkerbroadcast.json"),
	jsonCodec[model.ExternalLocksFile](
		KindExternalLocks, "external-locks", "cfgexternallocks.json"),
	jsonCodec[model.GameplayGearPresetsFile](
		KindGameplayGearPresets, "gameplay-gear-presets", ""),
	jsonCodec[model.ObjectSpawnerFile](
		KindObjectSpawner, "object-spawner", ""),
	jsonCodec[model.PlayerRestrictedAreaFile](
		KindPlayerRestrictedArea, "player-restricted-area", ""),

	fileCodec(
		Format{Kind: KindAreaFlagsMap, Encoding: "binary", Path: "areaflags.map"},
		areaflags.Decode,
		areaflags.Encode,
	),
}

// formats and the secondary indexes are immutable after package initialization.
var (
	formats    = make(map[Kind]*codec)
	modelKinds = make(map[reflect.Type]Kind)
	filenames  = make(map[string]Kind)
	roots      = make(map[string]Kind)
	aliases    = make(map[string]Kind)
	includes   = make(map[string]Kind)
)

// Format describes one native file and its JSON model.
type Format struct {
	// Model is the non-pointer Go type used for native decoding.
	Model reflect.Type `json:"-"`

	// Kind is the canonical file identifier.
	Kind Kind `json:"kind"`

	// Encoding is "xml", "json" or "binary".
	Encoding string `json:"encoding"`

	// Path is the conventional mission path or pattern, empty for arbitrary filenames.
	Path string `json:"path,omitempty"`

	// Schema selects the embedded schema by name. Binary files have no schema.
	Schema string `json:"schema,omitempty"`

	// XMLRoot is the local element name, which may be shared by multiple formats.
	XMLRoot string `json:"xmlRoot,omitempty"`

	// IncludeType is the preferred economycore token, empty for unsupported includes.
	IncludeType string `json:"includeType,omitempty"`
}

// codec binds metadata and both directions of conversion to the same root model.
type codec struct {
	decode func([]byte) (any, error) // decode creates a fresh model pointer.
	encode func(any) ([]byte, error) // encode accepts either a model or its pointer.
	Format                           // Format is copied on public lookup.
}

// init indexes fixed names separately from patterns handled by bimime.
func init() {
	for _, c := range catalog {
		formats[c.Kind] = c
		modelKinds[c.Model] = c.Kind
		alias := strings.ReplaceAll(c.Schema, "-", "")

		switch c.Kind {
		case KindTerritories:
			alias = "territories"

		case KindAreaFlagsMap:
			alias = "areaflagsmap"

		case KindBunkerBroadcast, KindExternalLocks:
			aliases["cfg"+alias] = c.Kind
		}

		aliases[alias] = c.Kind

		if c.Path != "" && !strings.Contains(c.Path, "*") {
			filenames[filepath.Base(c.Path)] = c.Kind
		}

		if c.XMLRoot != "" {
			root := lowerTrim(c.XMLRoot)
			if _, found := roots[root]; found {
				// A custom map or prototype requires an explicit kind.
				roots[root] = KindUnknown
			} else {
				roots[root] = c.Kind
			}
		}

		if c.IncludeType != "" {
			includes[c.IncludeType] = c.Kind
			if strings.HasPrefix(c.Path, "cfg") {
				includes["cfg"+c.IncludeType] = c.Kind
			}
		}
	}
}

// Formats returns a detached catalog in stable order.
func Formats() []Format {
	out := make([]Format, len(catalog))
	for i, c := range catalog {
		out[i] = c.Format
	}

	return out
}

// Format looks up a canonical kind.
func (k Kind) Format() (Format, bool) {
	c, ok := formats[k]
	if !ok {
		return Format{}, false
	}

	return c.Format, true
}

// xmlCodec derives the root name from the native XML model.
func xmlCodec[T any](kind Kind, name, path, include string) *codec {
	typ := reflect.TypeFor[T]()
	field, _ := typ.FieldByName("XMLName")

	return fileCodec(Format{
		Kind:        kind,
		Encoding:    "xml",
		Schema:      name,
		Path:        path,
		XMLRoot:     field.Tag.Get("xml"),
		IncludeType: include,
	}, model.DecodeXML[T], model.EncodeXML[T])
}

// jsonCodec binds a native JSON file to its schema.
func jsonCodec[T any](kind Kind, name, path string) *codec {
	return fileCodec(Format{
		Kind:     kind,
		Encoding: "json",
		Schema:   name,
		Path:     path,
	}, model.DecodeJSON[T], model.EncodeJSON[T])
}

// fileCodec confines dynamic type conversion to catalog dispatch.
func fileCodec[T any](info Format, decode func([]byte) (*T, error), encode func(*T) ([]byte, error)) *codec {
	info.Model = reflect.TypeFor[T]()
	c := &codec{Format: info}

	c.decode = func(data []byte) (any, error) {
		value, err := decode(data)
		if err != nil {
			return nil, fmt.Errorf("decode %s: %w", info.Kind, err)
		}

		return value, nil
	}
	c.encode = func(value any) ([]byte, error) {
		target, ok := value.(*T)
		if !ok {
			if direct, valid := value.(T); valid {
				target = &direct
			}
		}

		if target == nil {
			return nil, fmt.Errorf("%w for %s", model.ErrUnsupportedValue, info.Kind)
		}

		data, err := encode(target)
		if err != nil {
			return nil, fmt.Errorf("encode %s: %w", info.Kind, err)
		}

		return data, nil
	}

	return c
}

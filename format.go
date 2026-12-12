// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
)

// catalog is the single list of supported file models, in display order.
var catalog = []*codec{
	xmlCodec[TypesFile](
		KindTypes, "types", "db/types.xml", "types"),
	xmlCodec[EventsFile](
		KindEvents, "events", "db/events.xml", "events"),
	xmlCodec[EconomyFile](
		KindEconomy, "economy", "db/economy.xml", "economy"),
	xmlCodec[GlobalsFile](
		KindGlobals, "globals", "db/globals.xml", "globals"),
	xmlCodec[MessagesFile](
		KindMessages, "messages", "db/messages.xml", "messages"),
	xmlCodec[SpawnableTypesFile](
		KindSpawnableTypes, "spawnable-types", "cfgspawnabletypes.xml", "spawnabletypes"),
	xmlCodec[RandomPresetsFile](
		KindRandomPresets, "random-presets", "cfgrandompresets.xml", ""),
	xmlCodec[EconomyCoreFile](
		KindEconomyCore, "economy-core", "cfgeconomycore.xml", "economycore"),
	xmlCodec[EnvironmentFile](
		KindEnvironment, "environment", "cfgenvironment.xml", ""),
	xmlCodec[EventSpawnsFile](
		KindEventSpawns, "event-spawns", "cfgeventspawns.xml", ""),
	xmlCodec[EventGroupsFile](
		KindEventGroups, "event-groups", "cfgeventgroups.xml", ""),
	xmlCodec[PlayerSpawnPointsFile](
		KindPlayerSpawnPoints, "player-spawn-points", "cfgplayerspawnpoints.xml", ""),
	xmlCodec[WeatherFile](
		KindWeather, "weather", "cfgweather.xml", ""),
	xmlCodec[LimitsDefinitionFile](
		KindLimitsDefinition, "limits-definition", "cfglimitsdefinition.xml", ""),
	xmlCodec[LimitsDefinitionUserFile](
		KindLimitsDefinitionUser, "limits-definition-user", "cfglimitsdefinitionuser.xml", ""),
	xmlCodec[IgnoreListFile](
		KindIgnoreList, "ignore-list", "cfgignorelist.xml", ""),
	xmlCodec[TerritoryFile](
		KindTerritories, "territory", "env/*_territories.xml", ""),
	xmlCodec[MapGroupProtoFile](
		KindMapGroupProto, "map-group-proto", "mapgroupproto.xml", ""),
	xmlCodec[MapClusterProtoFile](
		KindMapClusterProto, "map-cluster-proto", "mapclusterproto.xml", ""),
	xmlCodec[MapGroupPosFile](
		KindMapGroupPos, "map-group-pos", "mapgrouppos.xml", ""),
	xmlCodec[MapGroupDirtFile](
		KindMapGroupDirt, "map-group-dirt", "mapgroupdirt.xml", ""),
	xmlCodec[MapGroupClusterFile](
		KindMapGroupCluster, "map-group-cluster", "mapgroupcluster*.xml", ""),
	xmlCodec[CEProjectConfigFile](
		KindCEProjectConfig, "ce-project-config", "", ""),

	jsonCodec[UndergroundTriggersFile](
		KindUndergroundTriggers, "underground-triggers", "cfgundergroundtriggers.json"),
	jsonCodec[EffectAreaFile](
		KindEffectArea, "effect-area", "cfgeffectarea.json"),
	jsonCodec[GameplayFile](
		KindGameplay, "gameplay", "cfggameplay.json"),
	jsonCodec[BunkerBroadcastFile](
		KindBunkerBroadcast, "bunker-broadcast", "cfgbunkerbroadcast.json"),
	jsonCodec[ExternalLocksFile](
		KindExternalLocks, "external-locks", "cfgexternallocks.json"),
	jsonCodec[GameplayGearPresetsFile](
		KindGameplayGearPresets, "gameplay-gear-presets", ""),
	jsonCodec[ObjectSpawnerFile](
		KindObjectSpawner, "object-spawner", ""),
	jsonCodec[PlayerRestrictedAreaFile](
		KindPlayerRestrictedArea, "player-restricted-area", ""),

	fileCodec(
		Format{Kind: KindAreaFlagsMap, Encoding: "binary", Path: "areaflags.map"},
		DecodeAreaFlagsMap,
		EncodeAreaFlagsMap,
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
	model  reflect.Type              // model is the non-pointer Go type.
	xml    *xmlElement               // xml maps XML names to model fields for XML documents.
	schema func() *jsonCheck         // schema lazily loads the model's embedded constraints.
	decode func([]byte) (any, error) // decode creates a fresh model pointer.
	encode func(any) ([]byte, error) // encode accepts either a model or its pointer.
	Format                           // Format is copied on public lookup.
}

// init indexes fixed names separately from patterns handled by bimime.
func init() {
	for _, c := range catalog {
		formats[c.Kind] = c
		modelKinds[c.model] = c.Kind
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

// xmlCodec derives the root and field metadata from the native XML model.
func xmlCodec[T any](kind Kind, name, path, include string) *codec {
	typ := reflect.TypeFor[T]()
	field, _ := typ.FieldByName("XMLName")
	c := fileCodec(Format{
		Kind:        kind,
		Encoding:    "xml",
		Schema:      name,
		Path:        path,
		XMLRoot:     field.Tag.Get("xml"),
		IncludeType: include,
	}, decodeXML[T], encodeXML[T])
	c.xml = describeXML(typ, make(map[reflect.Type]*xmlElement))

	return c
}

// jsonCodec binds a native JSON file to its schema.
func jsonCodec[T any](kind Kind, name, path string) *codec {
	return fileCodec(Format{
		Kind:     kind,
		Encoding: "json",
		Schema:   name,
		Path:     path,
	}, decodeJSON[T], encodeJSON[T])
}

// fileCodec confines dynamic type conversion to catalog dispatch.
func fileCodec[T any](info Format, decode func([]byte) (*T, error), encode func(*T) ([]byte, error)) *codec {
	c := &codec{Format: info, model: reflect.TypeFor[T]()}
	if info.Schema != "" {
		c.schema = jsonSchema[T](info.Schema)
	}

	c.decode = func(data []byte) (any, error) {
		value, err := decode(data)
		if err != nil {
			return nil, fmt.Errorf("decode %s: %w", info.Kind, err)
		}

		return value, nil
	}
	c.encode = func(value any) ([]byte, error) {
		target, ok := castValue[T](value)
		if !ok || target == nil {
			return nil, fmt.Errorf("%w for %s", ErrUnsupportedValue, info.Kind)
		}

		data, err := encode(target)
		if err != nil {
			return nil, fmt.Errorf("encode %s: %w", info.Kind, err)
		}

		return data, nil
	}

	return c
}

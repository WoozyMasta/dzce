# Documentation

References for the dzce package, its supported CE models, and generated schemas.

## Guides

* [Area flags and CEProject format](AREAFLAGS.md)
* [Lint rules](RULES.md)

## Generated model references

Each reference describes the JSON representation of a Go model.
For XML files, the XML codec handles the document root.
For example, the JSON representation of `<types><type name="Apple"/></types>`
is `{"type":[{"name":"Apple"}]}`.
The root name and namespace stay in XML.

Weather settings `reset` and `enable` serialize as JSON integers `0` and `1`.
The decoder also accepts legacy strings using the XML toggle syntax.

Schema defaults document game settings.
Decoding preserves omitted fields and explicit zero
or false values where the model uses pointers.

The object spawner accepts an empty `ypr` as an omitted orientation.
Encoding drops the empty array.
The schema describes the encoded form,
where a supplied orientation has three components.
For restricted areas, the schema checks coordinate dimensions
and the validator also checks that each polygon has at least three vertices.

### Schemas

<!-- BEGIN schema references (make schema-gen) -->

* [db/types.xml](schemas/types.md) -
  [JSON Schema](../schemas/data/types.schema.json)
* [db/events.xml](schemas/events.md) -
  [JSON Schema](../schemas/data/events.schema.json)
* [db/economy.xml](schemas/economy.md) -
  [JSON Schema](../schemas/data/economy.schema.json)
* [db/globals.xml](schemas/globals.md) -
  [JSON Schema](../schemas/data/globals.schema.json)
* [db/messages.xml](schemas/messages.md) -
  [JSON Schema](../schemas/data/messages.schema.json)
* [cfgspawnabletypes.xml](schemas/spawnable-types.md) -
  [JSON Schema](../schemas/data/spawnable-types.schema.json)
* [cfgrandompresets.xml](schemas/random-presets.md) -
  [JSON Schema](../schemas/data/random-presets.schema.json)
* [cfgeconomycore.xml](schemas/economy-core.md) -
  [JSON Schema](../schemas/data/economy-core.schema.json)
* [cfgenvironment.xml](schemas/environment.md) -
  [JSON Schema](../schemas/data/environment.schema.json)
* [cfgeventspawns.xml](schemas/event-spawns.md) -
  [JSON Schema](../schemas/data/event-spawns.schema.json)
* [cfgeventgroups.xml](schemas/event-groups.md) -
  [JSON Schema](../schemas/data/event-groups.schema.json)
* [cfgplayerspawnpoints.xml](schemas/player-spawn-points.md) -
  [JSON Schema](../schemas/data/player-spawn-points.schema.json)
* [cfgweather.xml](schemas/weather.md) -
  [JSON Schema](../schemas/data/weather.schema.json)
* [cfglimitsdefinition.xml](schemas/limits-definition.md) -
  [JSON Schema](../schemas/data/limits-definition.schema.json)
* [cfglimitsdefinitionuser.xml](schemas/limits-definition-user.md) -
  [JSON Schema](../schemas/data/limits-definition-user.schema.json)
* [cfgignorelist.xml](schemas/ignore-list.md) -
  [JSON Schema](../schemas/data/ignore-list.schema.json)
* [env/*_territories.xml](schemas/territory.md) -
  [JSON Schema](../schemas/data/territory.schema.json)
* [mapgroupproto.xml](schemas/map-group-proto.md) -
  [JSON Schema](../schemas/data/map-group-proto.schema.json)
* [mapclusterproto.xml](schemas/map-cluster-proto.md) -
  [JSON Schema](../schemas/data/map-cluster-proto.schema.json)
* [mapgrouppos.xml](schemas/map-group-pos.md) -
  [JSON Schema](../schemas/data/map-group-pos.schema.json)
* [mapgroupdirt.xml](schemas/map-group-dirt.md) -
  [JSON Schema](../schemas/data/map-group-dirt.schema.json)
* [mapgroupcluster*.xml](schemas/map-group-cluster.md) -
  [JSON Schema](../schemas/data/map-group-cluster.schema.json)
* [CEProject mapname.xml](schemas/ce-project-config.md) -
  [JSON Schema](../schemas/data/ce-project-config.schema.json)
* [cfgundergroundtriggers.json](schemas/underground-triggers.md) -
  [JSON Schema](../schemas/data/underground-triggers.schema.json)
* [cfgeffectarea.json](schemas/effect-area.md) -
  [JSON Schema](../schemas/data/effect-area.schema.json)
* [cfggameplay.json](schemas/gameplay.md) -
  [JSON Schema](../schemas/data/gameplay.schema.json)
* [cfgbunkerbroadcast.json](schemas/bunker-broadcast.md) -
  [JSON Schema](../schemas/data/bunker-broadcast.schema.json)
* [cfgexternallocks.json](schemas/external-locks.md) -
  [JSON Schema](../schemas/data/external-locks.schema.json)
* [Gameplay gear preset JSON](schemas/gameplay-gear-presets.md) -
  [JSON Schema](../schemas/data/gameplay-gear-presets.schema.json)
* [Object spawner JSON](schemas/object-spawner.md) -
  [JSON Schema](../schemas/data/object-spawner.schema.json)
* [Player restricted area JSON](schemas/player-restricted-area.md) -
  [JSON Schema](../schemas/data/player-restricted-area.schema.json)

<!-- END schema references -->

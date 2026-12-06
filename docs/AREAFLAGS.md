# DayZ CE AreaFlags Format Notes

This document is a format-level reference for DayZ Central Economy area data.
It describes CE project `zg-config`, `areaflags.map`, and their relationship.

## Purpose

The goal is to explain:

* what data is authored in CE project files
* what data is actually encoded into `areaflags.map`
* why reverse reconstruction from `map` is not always identical to source

This is not a gameplay design guide and not a package API manual.

## CE Project Artifacts

Typical CE project contains:

* `mapname.xml` (`<zg-config>`)
* `layers/<layer-name>.<ext>` source masks
* `map/<mapname>.map` compiled areaflags binary
* `territoryTypes/*_territories.xml` territory data

`territoryTypes` data is related CE content, but it is not encoded into
`areaflags.map`.

## zg-config Parts Relevant to AreaFlags

Relevant subtree in `<zg-config>`:

* `global/layer/@size`: raster size (width and height)
* `global/world/@size`: world size metadata
* `areas/usages/usage[]`: usage flag names (UI labels)
* `areas/values/value[]`: value flag names (UI labels)
* `layers/layer[]`: layer definitions and flag masks

Important `layers/layer` attributes:

* `name`: logical layer name
* `usage_flags`: decimal usage bitmask
* `value_flags`: decimal value bitmask
* `color`, `visible`: editor/UI metadata

`visible` controls editor visibility only. It does not affect map encoding.

## Usage and Value Flags

CE Editor writes `usage_flags` and `value_flags` as signed decimal integers.
The bit patterns are 32 bits wide. Bit 31 alone is written as `-2147483648`.
dzce also reads the unsigned form `2147483648` from older projects.

Examples:

* `usage_flags="32"` means usage bit #5 (`1 << 5`)
* `value_flags="16"` means value bit #4 (`1 << 4`)

At one pixel, a layer contributes bits only when its source pixel is ON.

## Per-Pixel Write Model

Per pixel, encoded map stores:

* `U`: usage bitfield
* `V`: value bitfield

For a layer with bitmasks `UL` and `VL`:

* if source pixel is OFF: no contribution
* if source pixel is ON:
  `U = U OR UL`
  `V = V OR VL`

Encoding is OR-accumulation across all layers.

## Why Reverse Is Not One-to-One

`areaflags.map` stores final bits, not provenance of source layers.

Because of this, `map -> layers` is generally not one-to-one:

* multiple source masks may write into the same bit
* different layers may use identical `(usage_flags, value_flags)` pairs
* `usage_flags=0` and `value_flags=0` layers write nothing to map

So reverse reconstruction can restore logical masks by current bit rules, but
not always original independent author masks.

## Restoring from flag dictionaries

Use `CERestoreOptions.LimitsDefinitionPath`
with the mission's `cfglimitsdefinition.xml`.
For an already decoded map and limits definition,
the same operation is available in memory.

```go
config, err := dzce.BuildCEProjectConfigFromAreaFlags(file, limits)
if err != nil {
    return err
}

masks, err := dzce.ExportCEProjectLayerMasksFromAreaFlags(config, file)
if err != nil {
    return err
}
```

Passing `nil` for `limits` generates `usage_bit_00`,
`value_bit_00` and similar names for every plane.
With a dictionary, the project keeps every usage and value
in source order but creates layers only for bits set in at least one cell.
Usage layers precede value layers.
Within each section the layers follow bit order.
Colors are generated deterministically.

For example, if the usages are Town, Village and Military and Village is unused,
Military still has mask `4`. Categories,
tags and aliases from `cfglimitsdefinitionuser.xml` do not allocate bits.

The rounded dictionary depths must match the map.
Any set bit without a definition is an error.
Names must be valid filename stems, and active layer names
must be unique across both sections ignoring case.

Use the dictionary from the same mission revision.
The map contains no names,
so swapping two definitions can produce incorrect labels even
when the rebuilt map is byte-for-byte identical.

## Special Case: Zero/Zero Layers

Layers with:

* `usage_flags="0"`
* `value_flags="0"`

are not encoded into `areaflags.map`.

These layers can hold editor overlays. When restoring with a template,
`CEPipeline.Restore` reads their existing masks from `LayersDir`
and preserves the pixel values. A missing mask becomes blank.
An unreadable mask or a size mismatch
stops the restore before output is written.

The template's raster and world sizes must match both axes of the map.
Its dictionaries must produce the same section depths as the map.
Each layer mask must fit its section, including when a source image is absent.
Restore checks that the template can reproduce every active flag at each pixel.
For example, a layer combining two flags
can only represent pixels where both are set.
If one occurs alone, another layer must cover that pixel.

Layer lookup ignores case and prefers TGA.
Multiple matching files with the same priority are ambiguous.
Missing layers still count as empty.
Layer names and territory filenames must be portable and unique ignoring case.
Territory names with and without the XML extension refer to the same output.

With `ReuseBlankLayerFile`, empty masks share one file per raster size.
Additional sizes use numbered suffixes to avoid layer name conflicts.
The pipeline replaces files individually.
An I/O failure can leave earlier outputs updated.
Use a separate output directory for an all-or-nothing publication step.

## Binary Layout: areaflags.map

On-disk layout:

* `u32 layerWidth`
* `u32 layerHeight`
* `u32 worldWidth`
* `u32 worldHeight`
* `u32 usageBits` marker
* `usageSection` payload
* `u32 valueBits` marker
* `valueSection` payload

Section byte sizes:

* `usageSectionBytes = layerWidth * layerHeight * usageBits / 8`
* `valueSectionBytes = layerWidth * layerHeight * valueBits / 8`

For ChernarusPlus:

* `layer=4096`, `usageBits=32`, `valueBits=8`
* total size = `83886104` bytes

## Packed Section Rules

Round each dictionary length up to a power of two independently.
An empty dictionary writes a zero depth marker and no payload.
Each nonempty section uses 32-bit words and fixed-width slots.

Rules:

* `bitsPerPixel` is section bit depth (`usageBits` or `valueBits`)
* `bitsPerPixel` must be power of two and divide `32`
* `slotsPerWord = 32 / bitsPerPixel`
* raster width must be divisible by `slotsPerWord`
* one word stores `slotsPerWord` neighboring X pixels
* rows are packed in row-major order

## Coordinate Mapping

Source layer masks use top-left origin.
Packed map uses opposite Y orientation.

Mapping:

* `mapX = layerX`
* `mapY = layerHeight - 1 - layerY`

So X is direct, Y is flipped.

## Restoring territories

Exported territory XML omits the territory name,
visibility and zone stacking order (`d`).
These values are also absent from `areaflags.map`.

With a project template, `CEPipeline.Restore` keeps the original territories
when no territory files are supplied.
Otherwise the supplied files replace the territory list.
Within each type, an unchanged sequence of territories
keeps its original metadata by position.
After edits, a unique intact block retains its name, visibility and zone order
values even if it is empty or contains repeated zones.
For reordered zones, restore uses the territory color
and all exported zone attributes to recover `d` from unique matches.
Names and visibility require a complete territory match.
Attribute comparisons use the XML text,
so changing the spelling of a number can prevent a match.

## Practical Implications

For deterministic automation:

* keep layer bit assignments stable
* avoid accidental flag collisions when independent restoration is required
* treat `zero/zero` layers as source-dependent artifacts
* treat `territoryTypes` as separate data stream from areaflags binary

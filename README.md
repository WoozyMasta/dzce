# dzce

Go package with typed models and codecs for DayZ Central Economy (CE) files.

## Install

```bash
go get github.com/woozymasta/dzce@latest
```

## What It Covers

Main CE families:

* XML (`types`, `events`, `economy`, `globals`, `messages`, and others)
* JSON (`cfggameplay.json`, `cfgeffectarea.json`, etc.)
* binary `areaflags.map`
* CE project `zg-config` (`mapname.xml`)

Single-file XML diagnostics use half-open byte ranges in the original input.
Offsets start at zero. Lines and byte columns start at one.
Value checks highlight attribute contents or trimmed element text,
excluding quotes and CDATA delimiters.
Missing fields and split text use the enclosing opening tag.
These ranges are for display and may cover more than one field.

`AnalyzeLintEconomyCoreTree` uses the same ranges across includes.
Event references point to the file that supplied each field after merging.
Type overrides include ranges for earlier definitions in `RelatedLocations`.
Missing files and cycles point to the declaring
`file` element's `name` attribute.
If the source cannot be indexed, only the path is available.

JSON validation uses `schemadoc/constraints` with the embedded schemas
for numeric bounds, enums, string lengths and array sizes.
CE rules handle broadcast times,
polygon cardinality and optional empty rotations.
Unknown properties remain accepted.

Documentation and generated schema references are listed in
[docs/README.md](docs/README.md).

## Quick Start

### Decoding and encoding by kind

```go
kind := dzce.DetectKind("db/types.xml")

value, err := dzce.Decode(kind, input)
if err != nil {
    return err
}

out, err := dzce.Encode(kind, value)
if err != nil {
    return err
}

_ = out
```

### Editing XML values

`PatchXML` accepts JSON Pointers into the typed model.
Omit the XML root name and use zero-based indices for arrays.
The model's XML tags determine whether a property
is an attribute or element text.

```go
updated, err := dzce.PatchXML(dzce.KindTypes, input,
    dzce.XMLEdit{Path: "/type/0/nominal", Value: "25"},
    dzce.XMLEdit{Path: "/type/0/flags/count_in_map", Value: "1"},
)
if err != nil {
    return err
}

result := dzce.ValidateContentAs(dzce.KindTypes, "types.xml", updated)
_ = result
```

Pass unescaped strings. The patch preserves attribute delimiters, CDATA
wrappers, surrounding text whitespace and every byte outside the edits.
CDATA replacements cannot contain `]]>` or a carriage return.

All paths refer to the same input. Choose an operation with `XMLEdit.Op`.

* `XMLReplace` (default) changes an existing value.
* `XMLAdd` appends a missing attribute or scalar element to an existing parent.
  New fields follow request order within each group.
  Adding a child expands a self-closing parent.
* `XMLRemove` deletes an existing scalar field. Leave `Value` empty.
  Removal fails if the element contains comments, attributes or children.

The original bytes stay untouched.
Duplicate scalar paths, ambiguous targets and overlapping edits fail the batch.
The result must decode as the selected kind. Semantic validation is separate.

### Editing XML arrays

Pass a JSON object in `Record` for an insertion.
Use the same property names and types as the corresponding model.
Leave `Value` empty.

```go
updated, err := dzce.PatchXML(dzce.KindTypes, input,
    dzce.XMLEdit{Op: dzce.XMLRemove, Path: "/type/0"},
    dzce.XMLEdit{
        Op:     dzce.XMLAdd,
        Path:   "/type/-",
        Record: json.RawMessage(`{"name":"Apple","nominal":25}`),
    },
)
if err != nil {
    return err
}

_ = updated
```

An insertion at `/type/1` goes before the original second record.
The original array length and `-` both append.
Multiple additions at `/type/-` follow request order.
All indices refer to the original document,
including edits inside nested arrays such as `/type/0/usage/-`.

Only the new record is serialized.
Unknown or repeated JSON keys and `null` values fail the batch.
Insertion into mixed content is ambiguous.
Removing a record containing comments or unmodeled XML also fails.
To update an existing record, patch its individual fields.

### Loading and saving files

```go
kind, value, err := dzce.LoadFile("path/to/db/types.xml")
if err != nil {
    return err
}

_ = kind

if err := dzce.SaveFile("path/to/db/types.xml", value); err != nil {
    return err
}
```

## CE project Pipeline

Forward build:

```go
pipeline := dzce.CEPipeline{
    ConfigPath:       "ceproject/MyMap/mymap.xml",
    LayersDir:        "ceproject/MyMap/layers",
    TerritoriesDir:   "ceproject/MyMap/territoryTypes",
    AreaFlagsMapPath: "ceproject/MyMap/map/mymap.map",
}

if _, err := pipeline.Forward(); err != nil {
    return err
}
```

Reverse restore:

```go
pipeline := dzce.CEPipeline{
    ConfigPath:       "ceproject/MyMap/mymap.xml",
    LayersDir:        "ceproject/MyMap/layers",
    TerritoriesDir:   "ceproject/MyMap/territoryTypes",
    AreaFlagsMapPath: "ceproject/MyMap/map/mymap.map",
}

_, err := pipeline.Restore(dzce.CERestoreOptions{
    TemplateConfigPath: "backup/mymap.xml",
    LayerImageOptions: dzce.MaskImageEncodeOptions{
        Format:              dzce.MaskImageFormatTGA,
        ReuseBlankLayerFile: true,
        BlankLayerFileName:  "_blank",
    },
})
if err != nil {
    return err
}
```

Notes:

* map-only restore cannot reconstruct independent `usage=0/value=0` layers
* restore reuses existing masks for those layers from `LayersDir`
* a template must match the raster size,
  world size and section depths and represent every active flag at each pixel
* layer names and territory filenames must be unique ignoring case
* each output file is replaced atomically.
  An I/O error can leave a partially updated project
* synthetic restore (without template) uses deterministic pseudo-random colors
* territory XML omits editor names, visibility and the zone attribute `d`.
  Restore keeps the template's territories when no files are supplied.
  See [territory matching](docs/AREAFLAGS.md#restoring-territories)
  for how restore recovers these fields from a template.

## EconomyCore Merge

Merge `cfgeconomycore.xml` include tree:

```go
merged, err := dzce.LoadMergedEconomyCore("path/to/cfgeconomycore.xml")
if err != nil {
    return err
}

_ = merged
```

Relaxed include mode:

```go
merged, err := dzce.LoadMergedEconomyCoreWithOptions(
    "path/to/cfgeconomycore.xml",
    dzce.MergeOptions{RelaxedIncludeTypes: true},
)
if err != nil {
    return err
}

_ = merged
```

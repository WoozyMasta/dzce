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

### Formats and models

Use the root model when the format is known.

```go
types, err := dzce.Decode[dzce.TypesFile](input)
if err != nil {
    return err
}

out, err := dzce.Encode(types)
if err != nil {
    return err
}

_ = out
```

For dynamic input, use `kind := dzce.DetectContent(path, input)`,
then `kind.Decode(input)` and `kind.Encode(value)`.
`dzce.Formats()` lists the built-in formats.
`kind.Format()` returns the metadata for one kind,
including its schema name for `schemas.Read`.
Supply the kind explicitly for custom files
with a shared XML root such as `map` or `prototype`.

### Editing XML and JSON

`ParseDocument` copies a single source revision and indexes its fields.
Use `KindUnknown` for detection. An explicit kind overrides the filename.
Syntax must be valid. A patch can repair an invalid typed value.

```go
doc, err := dzce.ParseDocument(dzce.KindTypes, "types.xml", input)
if err != nil {
    return err
}

updated, err := doc.Patch(
    dzce.Edit{Path: "/type/0/nominal", Value: json.RawMessage("25")},
    dzce.Edit{Op: dzce.Remove, Path: "/type/0/cost"},
    dzce.Edit{
        Op:    dzce.Add,
        Path:  "/type/-",
        Value: json.RawMessage(`{"name":"Apple","nominal":25}`),
    },
)
if err != nil {
    return err
}

result := dzce.ValidateContentAs(doc.Kind(), "types.xml", updated)
_ = result
```

All paths are JSON Pointers into the original model. Omit the XML root.
Supply one JSON value for each addition or replacement.
XML scalar fields also accept unescaped strings for lexical forms like `"yes"`.
For example, the same API accepts this batch for `cfggameplay.json`.

```json
[
  {"path": "/version", "value": 123},
  {"op": "add", "path": "/WorldsData/objectSpawnersArr/-", "value": "town.json"}
]
```

* `Replace` updates an existing value. Edit XML records field by field.
* `Add` creates a missing field or inserts before an original array index.
  The original length and `-` append. Repeated appends at `-` keep order.
  The parent must exist.
* `Remove` takes no value. XML removal protects comments and unmodeled data.

Ambiguous paths, overlapping edits and undecodable results fail the batch.
Untouched bytes retain formatting, comments and extensions.
XML scalar edits preserve attribute quotes and CDATA wrappers.
CDATA replacements cannot contain `]]>` or a carriage return.

For an editor, `doc.Plan(edits...)` returns checked source replacements
in ascending byte order. Apply them from last to first.
`doc.Span(pointer)` reports source presence and a half-open byte range.
`doc.Validate(options)` checks the indexed revision.
Parse the updated bytes to get a new revision.
For incomplete syntax use `ValidateContentAs`.

### Generating a complete file

`doc.JSON()` projects the decoded model for a schema-driven form.
Omitted fields follow the Go model's JSON tags.
Use `Span` to distinguish a missing field from an explicit zero in the source.
`kind.Generate(modelJSON)` validates against the embedded schema
and creates a fresh native file.
Full generation discards original layout and XML comments.
Binary maps use the typed codec directly.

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

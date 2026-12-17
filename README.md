# dzce

[dzce][] is a Go library for DayZ Central Economy files.  
Build mission editors, check server configs before deployment,
and generate loot tables from typed Go models.

## Install

```bash
go get github.com/woozymasta/dzce@latest
```

## Packages

* [dzce][]
  detects file formats and reads or writes complete mission files.
  Use the format catalog to select a Go model at runtime.
* [dzce/editor][]
  indexes XML and JSON for editors and language servers.
  Get completion suggestions, locate fields by JSON Pointer
  and apply targeted edits while preserving comments and formatting.
* [dzce/model][]
  reads and writes complete XML and JSON files as typed Go structs.
  Use it when you know the [file format][]
  and want to work directly with the data.
* [dzce/schemas][]
  provides the embedded [JSON Schemas][]
  for building forms and field documentation.
  Look up descriptions, constraints and examples by field name or JSON Pointer.
* [dzce/validate][]
  checks individual files, with optional strict checks
  for unknown fields and duplicates.
  It also generates native XML or JSON files from model JSON
  after checking it against the schema.
* [dzce/diagnostic][]
  defines the findings returned by file and project checks.
  Use rule codes, severity levels and source ranges
  to display issues in an editor or a build report.
* [dzce/lint][]
  connects CE diagnostics to [lintkit][].
  It exposes the [lint rules][] and converts findings
  for use in a linting pipeline.
* [dzce/project][]
  resolves mission includes and merges overrides.
  Trace a value to its source, find broken references across files
  or generate an XML override for the changes you want.
* [dzce/areaflags][]
  reads, validates and writes binary `areaflags.map` files.
  Extract individual layers as masks,
  edit pixels in memory and write the masks back to the map.
* [dzce/areaflags/mask][]
  loads and saves layer masks as image files.
  TGA support is built in. Register codecs for other image formats.
* [dzce/ceproject][]
  builds `areaflags.map` and territory XML files
  from a CE Editor project and its layer masks.
  It can also reconstruct the project and masks from mission files.
  See [CEProject and area flags][].

## Read and write `types.xml`

```go
types, err := model.DecodeXML[model.TypesFile](input)
if err != nil {
    return nil, err
}

return model.EncodeXML(types)
```

<!-- links -->
[dzce]: https://pkg.go.dev/github.com/woozymasta/dzce
[dzce/editor]: https://pkg.go.dev/github.com/woozymasta/dzce/editor
[dzce/model]: https://pkg.go.dev/github.com/woozymasta/dzce/model
[dzce/schemas]: https://pkg.go.dev/github.com/woozymasta/dzce/schemas
[dzce/validate]: https://pkg.go.dev/github.com/woozymasta/dzce/validate
[dzce/diagnostic]: https://pkg.go.dev/github.com/woozymasta/dzce/diagnostic
[dzce/lint]: https://pkg.go.dev/github.com/woozymasta/dzce/lint
[dzce/project]: https://pkg.go.dev/github.com/woozymasta/dzce/project
[dzce/areaflags]: https://pkg.go.dev/github.com/woozymasta/dzce/areaflags
[dzce/areaflags/mask]: https://pkg.go.dev/github.com/woozymasta/dzce/areaflags/mask
[dzce/ceproject]: https://pkg.go.dev/github.com/woozymasta/dzce/ceproject

[lintkit]: https://pkg.go.dev/github.com/woozymasta/lintkit/lint
[lint rules]: ./docs/RULES.md
[file format]: ./docs/README.md#generated-model-references
[JSON Schemas]: ./schemas/data/README.md
[CEProject and area flags]: ./docs/AREAFLAGS.md

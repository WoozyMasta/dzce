# dzce

[dzce][] is a Go library for DayZ Central Economy files.
Build mission editors, check server configs before deployment,
and generate loot tables from typed Go models.

## Install

```bash
go get github.com/woozymasta/dzce@latest
```

## Read and write `types.xml`

```go
types, err := dzce.Decode[dzce.TypesFile](input)
if err != nil {
    return nil, err
}

return dzce.Encode(types)
```

## What you can build

* **Mission checks**: catch invalid settings,
  missing includes and broken event references before publishing.
  See the [lint rules][].
* **Config editors**: change individual XML or JSON fields
  while preserving comments and formatting.
  Use the [file reference][] and [JSON Schemas][]
  to build forms and field hints.
* **Mod previews**: follow `cfgeconomycore.xml` includes
  and inspect how overrides change the merged loot tables.
* **Map tools**: build `areaflags.map` from editor layers
  or recover masks and territories from mission files.
  See [CEProject and area flags][].

<!-- links -->
[dzce]: https://pkg.go.dev/github.com/woozymasta/dzce
[lint rules]: ./docs/RULES.md
[file reference]: ./docs/README.md#schemas
[JSON Schemas]: ./schemas/data/
[CEProject and area flags]: ./docs/AREAFLAGS.md

<!-- markdownlint-disable MD024 -->
# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog][],
and this project adheres to [Semantic Versioning][].

<!--
## Unreleased

### Added
### Changed
### Removed
-->

## Unreleased

### Added

* Add mission snapshots with ordered baseline files, nested includes,
  gameplay and territory dependencies and in-memory drafts.
  Resolve definitions, references and merged field origins.
  Validate active dictionary,
  preset and territory references when their catalogs are available.
* Complete unfinished JSON keys and values and track
  only the open element path for XML completion.
  Keep previously parsed identifiers available
  for navigation when an XML draft has a syntax error.
* Add `Document.PatchFile` to save edits atomically
  and reject stale revisions before replacement.
* Generate and replay XML overrides for the six standard include kinds.
  Reject edits that the merge cannot reproduce.
* Add opt-in strict JSON validation for unknown,
  miscapitalized and repeated keys and explicit nulls in typed values.
* Add opt-in strict XML validation for individual documents
  and economy core trees, including unknown elements,
  unknown attributes, unexpected text in containers,
  repeated single elements and empty numbers.
* Add an immutable `editor.Document` for XML and JSON with source spans,
  validation, model projection and atomic edits by JSON Pointer.
  Return byte edits for editors or a complete patched buffer.
* Expose the format catalog
  and generate native files from model JSON with `validate.Generate`.
* Preserve `carDecayMultiplier` and `motorbikeDecayMultiplier`
  in gameplay vehicle settings, including explicit zero values.
* Test available mission files and seasonal overlays
  from the official DayZ Central Economy repository
  or a local directory with `make test-integration`.
* Add `FieldSchema.NumericBounds` for exact numeric limits,
  including signed 64-bit network IDs.
  Refresh weather and underground trigger schemas.
* Look up fields by JSON Pointer or source offset.
  Expose completion candidates, duplicate spans and local CE symbols.
  Support completion in unfinished XML start tags.
* Preserve effect area ring, layer and modifier settings,
  restricted area polygons and 2D safe positions.
  Validate coordinate shapes and broadcast playback limits.
* Recover editor metadata from matching CEProject template territories,
  including empty territories and repeated zones.
* Restore named active layers from `cfglimitsdefinition.xml` through
  `ceproject.RestoreOptions.LimitsDefinitionPath` or `ceproject.BuildConfig`.

### Changed

* **Breaking**
  Split typed codecs, binary maps, image codecs,
  CEProject conversion and mission loading into separate packages.
  Move source editing to `editor` so the root codecs
  no longer depend on embedded schemas or source indexes.
  Use `model` and `areaflags` without third-party dependencies.
  Keep the original schema IDs and embedded JSON files.
* **Breaking**
  Serialize `project.MergeSource` as `kind` and `path`.
  Reuse one revision per path and reject conflicting kind declarations.
* **Breaking**
  Separate single-file checks in `validate` from cross-file checks in `project`.
  Both report `diagnostic.Finding` with numeric codes and field pointers.
  Only the optional `lint` adapter imports lintkit.
* **Breaking** Replace per-format text codecs with `Decode[T]` and `Encode`.
  Move runtime dispatch to `Kind.Decode` and `Kind.Encode`.
  Replace the public registry and reader/writer wrappers
  with catalog lookup and byte-oriented codecs.
* Speed up `areaflags.map` decoding and encoding by processing eight pixels
  at a time in aligned 8-, 16- and 32-bit sections.
* Require Go 1.26 and use `schemadoc/constraints`
  for structural JSON diagnostics.
  Bind model fields once per JSON codec.
  Preserve CE-specific checks, codes and source locations.
* Report single-file XML and JSON findings in source order with byte ranges.
  Point XML findings at attribute values, element text or misspelled names.
  Preserve original offsets in XML files with a leading UTF-8 BOM.
  Include indexed property paths in JSON constraint messages.
* Match CE Editor section depths, including empty usage and value sections.
  Write signed XML masks and accept legacy unsigned masks.
* Return an error for a missing explicit restore template
  instead of silently generating a synthetic project.
* Preserve source overlay pixels during in-place restore and reject
  inconsistent template dimensions, section depths and layer masks.
* Correct field descriptions and document verified gameplay defaults.
  Allow fractional sandstorm chance multipliers.
* Model effect area spacing, offsets and timing
  as integers to match the script input format.

### Fixed

* Report conflicting type and event limits inherited
  across includes with locations for both fields.
  Keep independent checks and merged views available when another input fails.
* Preserve external lock and sandstorm settings in gameplay overlays.
* Reject additional XML roots and text outside the root
  when decoding files and loading economy includes.
* Report both conflicting edit paths for grouped XML insertions.
  Reject unpaired UTF-16 surrogates in JSON records before XML encoding.
* Discard all changes from a conflicting globals include
  and preserve omitted weather switches in relaxed merges.
  Index type overrides by exact name while preserving first-match behavior.
* Report malformed numeric economy core defaults
  and ignore empty broadcast times from superseded JSON schedules.
* Reject CEProject templates that would lose active map flags on restore.
  Resolve mixed-case TGA extensions
  and reject ambiguous masks and conflicting output names.
* Replace CEProject outputs atomically per file
  and share blank masks only when their dimensions match.
  Saving a previously shared mask leaves other layers intact.
* Report economycore include failures once and continue checking siblings.
  Point missing files and cycles at the include declaration.
  Locate unresolved references in the XML that supplied the merged field.
  Check secondary event references even when no types file is included.
* Match class and event names exactly in merge and lint checks.
  Report type overrides in stable name order with source ranges
  for both the winning and earlier definitions.
* Validate XML field casing in context and reject duplicate attributes
  and multiple roots even in unrecognized XML documents.
* Report missing or blank XML identifiers in class roots, named references,
  flag aliases, event and spawn groups, event children and map includes.
* Warn about invalid HHMM times in bunker broadcast schedules.
  Allow omitted endpoints and windows that cross midnight.
* Encode weather toggles as JSON integers and accept
  both numeric values and legacy strings when decoding.
* Check damage bounds on nested spawnable and random preset items.
  Count unit weights toward the group total without treating them as evidence
  of mixed probability and percentage scales.

### Removed

* Omit XML root metadata from JSON payloads and schemas.
  XML files keep their original root elements.
* Removed duplicate YAML tags from CE models,
  analysis results, and schema types.

## [0.3.0][] - 2026-10-22

### Added

* Generated JSON Schemas and Markdown references for supported CE models,
  with a typed catalog, exact field lookup,
  and ranked search with weighted aliases for common and technical terms.
* Models current official mission JSON and XML schemas
  and validates `areaflags.map` files in integration tests.
* Validates declared numeric, enum, and length constraints
  in modeled CE configuration files.
* Adds content and file analysis results
  with status, error counts, and diagnostics.

### Changed

* Saves individual CE files atomically and preserves existing file permissions.
* Validates spawnable candidate chances as probabilities
  or percentage weights within each cargo or attachment group.

### Fixed

* Rejects overflowing `areaflags.map` section sizes before allocating layers.

[0.3.0]: https://github.com/WoozyMasta/dzce/compare/v0.2.0...v0.3.0

## [0.2.0][] - 2026-04-07

### Added

* Linting support via `lintkit` for CE configuration.

### Changed

* File kind detection now uses `bimime` as primary source
  (extension/path and content-aware detection).

[0.2.0]: https://github.com/WoozyMasta/dzce/compare/v0.1.0...v0.2.0

## [0.1.0][] - 2026-03-17

### Added

* First public release

[0.1.0]: https://github.com/WoozyMasta/dzce/tree/v0.1.0

<!--links-->
[Keep a Changelog]: https://keepachangelog.com/en/1.1.0/
[Semantic Versioning]: https://semver.org/spec/v2.0.0.html

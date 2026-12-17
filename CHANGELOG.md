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

## [0.4.0][] - 2026-12-17

### Added

* Edit XML and JSON by JSON Pointer with `editor.Document`
  while preserving comments and formatting.
  Return byte edits or a complete buffer,
  or save atomically with `PatchFile`, which rejects stale revisions.
* Look up fields by source offset, complete unfinished XML and JSON,
  and navigate symbols even in partially parsed XML drafts.
* Open mission snapshots with nested includes and unsaved drafts.
  Find definitions and references, trace merged fields to their sources
  and generate verified XML overrides for the six standard include kinds.
* Add opt-in strict XML and JSON checks for unknown
  and duplicate fields, empty XML numbers
  and explicit JSON nulls in typed fields.
* Generate native files from schema-checked JSON with `validate.Generate`.
  Read exact numeric limits with `schemas.FieldSchema.NumericBounds`.
* Restore named layers `cfglimitsdefinition.xml` without a CEProject template.
  Recover territory metadata when a matching template is available.
* Support car and motorbike decay multipliers, effect area rings,
  layers and modifiers, restricted area polygons and 2D safe positions.

### Changed

* **Breaking** Require Go 1.26.
* **Breaking**
  Move CE types to `model`, binary maps to `areaflags`,
  image codecs to `areaflags/mask` and CE Editor conversion to `ceproject`.
  Replace per-format codecs and reader/writer with `Decode[T]` and `Encode`.
  Use the format catalog and `Kind.Decode`, `Kind.Encode` for runtime dispatch.
* **Breaking**
  Move file validation to `validate` and mission loading,
  merging and cross-file checks to `project`.
  Both packages return `diagnostic.Finding`
  with numeric codes and source ranges. Use `lint` for lintkit integration.
* **Breaking**
  Serialize `project.MergeSource` with `kind` and `path`
  instead of `Kind` and `Path`.
* **Breaking**
  Omit XML root metadata from model JSON and schemas.
  Remove YAML tags from CE models, analysis results and schema types.
* **Breaking**
  Encode weather toggles as JSON integers while accepting legacy strings input.
  Use integers for effect area spacing, offsets and timing.
* Match CE Editor section depths, including empty usage and value sections.
  Write signed XML masks and accept legacy unsigned masks.
* Speed up `areaflags.map` decoding
  and encoding for 8-, 16- and 32-bit sections.

### Fixed

* Reject economy core includes that escape the mission root.
  Locate missing files and cycles at the include declaration
  and continue checking independent files.
* Match class and event names exactly.
  Report conflicting limits across includes with both source locations
  and trace unresolved references to the file that supplied the value.
* Discard conflicting globals includes in full.
  Preserve omitted weather switches and gameplay lock
  and sandstorm settings when merging overlays.
* Reject multiple XML roots and text outside the root.
  Report duplicate attributes, incorrect casing and missing/blank identifiers.
* Check nested spawnable and preset damage bounds, unit chance weights,
  bunker broadcast times and coordinate shapes.
  Allow fractional sandstorm chance multipliers.
* Fail if a specified CEProject template is missing or incompatible.
  Reject ambiguous mask paths and preserve overlay pixels
  and shared blank masks during export.
  Replace each output file atomically.

[0.4.0]: https://github.com/WoozyMasta/dzce/compare/v0.3.0...v0.4.0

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

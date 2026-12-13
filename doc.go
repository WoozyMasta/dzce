// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

/*
Package dzce reads, writes, and validates DayZ Central Economy (CE)
mission files.

# Reading and writing files

[LoadFile] and [SaveFile] detect the format from the file path.
Use [LoadFileAs] to specify the format for a custom filename.
Use [Decode] and [Encode] for known Go models.
For dynamic input, use [DetectContent], [Kind.Decode] and [Kind.Encode].
[Formats] lists built-in kinds and their embedded schema names.

# Editing and generation

  - [ParseDocument] indexes one immutable XML or JSON revision.
  - [Document.Patch] applies edits by JSON Pointer.
  - [Document.PatchFile] replaces a file after checking its original bytes.
  - [Document.Plan] returns the corresponding byte edits for an editor buffer.
  - [Document.JSON] exposes the typed model.
  - [Kind.Generate] creates a complete native file from schema-validated JSON.

# Editor queries

[Document.Cursor] maps a UTF-8 byte offset to a field and completion candidates.
For unfinished input, pass the bytes before the caret to [Kind.XMLCursor] or [Kind.JSONCursor].
The resulting spans refer to that prefix.
[Kind.Field] resolves a JSON Pointer to schema documentation and CE bindings.
[Document.Spans] keeps duplicate occurrences.
[Document.Symbols] lists local declarations and references in source order.

# Validation

Use [ValidationMode.Validate] for buffers,
[ValidationMode.ValidateFile] for files and [Document.Validate] for indexed revisions.
Pass [KindUnknown] to detect the format.
[Default] allows extensions.
[Strict] enables both [StrictXML] and [StrictJSON].

Each [Finding] carries a rule code and, when available, a source range,
a JSON Pointer and related locations. [NewLintProvider] converts findings
to lintkit diagnostics.

# Mission projects

[OpenProject] reads an explicit baseline, optional economy core,
active gameplay references and territory files declared in the environment.
Drafts take precedence over disk or virtual files.
[Project.Validate] combines file and project checks on that snapshot.

Use [Project.Names] for completion.
Resolve a [Project.SymbolAt] result with [Project.Definition] or [Project.References].
Complete XML identifiers before a syntax error remain available for navigation.
[Project.Origin] traces a [Project.Merged] field back to the file that supplied it.
[Project.BuildOverride] produces an XML include from the desired model JSON.
Reopen with the include and the edited core in Drafts to preview changes.

# Economy core includes

[LoadMergedEconomyCore] merges the files included by cfgeconomycore.xml.
The result contains only the included data.
[MergedConfig.Get] retrieves a merged document by kind.

[ValidationMode.ValidateEconomyCore] checks includes, type overrides and
event references. [StrictXML] also checks XML structure throughout the tree.
Diagnostics point to the source files that supplied the values.

# CEProject maps

[CEPipeline.Forward] builds areaflags.map and territory XML files
from a CEProject configuration and layer masks.
[CEPipeline.Restore] reconstructs the configuration and masks from compiled map data.
*/
package dzce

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
  - [Document.Plan] returns the corresponding byte edits for an editor buffer.
  - [Document.JSON] exposes the typed model.
  - [Kind.Generate] creates a complete native file from schema-validated JSON.

# Validation

[ValidateFile] checks a file on disk.
[ValidateContent] checks data in memory.
Both report parsing errors and rule violations in [AnalysisResult].
Use [ValidateFileAs] or [ValidateContentAs] to override format detection.
Enable [ValidationOptions.StrictXML] to report unknown fields, unexpected text,
repeated single elements and empty numbers.
Enable [ValidationOptions.StrictJSON] to check key spelling,
duplicates and explicit nulls in typed JSON values.

# Economy core includes

[LoadMergedEconomyCore] merges the files included by cfgeconomycore.xml.
The result contains only the included data.
[MergedConfig.Get] retrieves a merged document by kind.

[AnalyzeLintEconomyCoreTree] checks includes, type overrides, and event references.
Use [ValidationOptions.AnalyzeLintEconomyCoreTree]
with StrictXML to check XML structure throughout the tree.
Diagnostics point to the source files that supplied the values.

# CEProject maps

[CEPipeline.Forward] builds areaflags.map and territory XML files
from a CEProject configuration and layer masks.
[CEPipeline.Restore] reconstructs the configuration and masks from compiled map data.
*/
package dzce

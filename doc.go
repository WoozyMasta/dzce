// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

/*
Package dzce reads, writes, and validates DayZ Central Economy (CE)
mission files.

# Reading and writing files

[LoadFile] and [SaveFile] detect the format from the file path.
Use [LoadFileAs] to specify the format for a custom filename.
For data in memory, use [Decode] and [Encode] with an explicit [Kind].
[PatchXML] edits fields, objects and array records while preserving comments and formatting.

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

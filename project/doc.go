// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

/*
Package project resolves DayZ mission includes and overrides.
Use it to inspect effective values, check references or build
an editor that navigates between files.

[Open] reads the baseline, economy core and referenced files into one snapshot.
[Options.Drafts] lets unsaved buffers override files on disk.
Call [Project.Validate] for file and cross-file checks.
For just the includes in cfgeconomycore.xml, use [LoadMergedEconomyCore] or [ValidateEconomyCore].

[Project.Merged] returns the effective document.
[Project.Origin] traces a field to its source.
Use [Project.Names] for completion, [Project.SymbolAt]
and [Project.Definition] for navigation, and [Project.References] for usages.

[Project.BuildOverride] compares the desired model JSON
with the merged document and produces an XML include for supported kinds.
*/
package project

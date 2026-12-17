// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

/*
Package ceproject converts between CE Editor projects and DayZ mission files.
Use it to build a mission from layer images
or recover an editable project from compiled map data.

Set the paths on [Pipeline] and call [Pipeline.Forward]
to write areaflags.map and optional territory XML files.
[Pipeline.Restore] performs the reverse conversion.
Use [RestoreOptions] to supply a project template
or recover flag names from cfglimitsdefinition.xml.

For in-memory conversions, [Build] combines a project configuration and masks into a map.
[BuildConfig] reconstructs the configuration and [ExportMasks] extracts the layer images.
[ExtractTerritories] and [ApplyTerritories] handle territory definitions separately.
*/
package ceproject

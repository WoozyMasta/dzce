// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

/*
Package schemas provides the JSON Schemas embedded for DayZ Central Economy models.

Use them to build forms, field help and searchable references without reading schema files from disk.

Start with [Catalog] to discover schema names and [Read] to get the JSON.
For an editor, [Resolve] follows a JSON Pointer through arrays and nested definitions.
The returned [Field] includes constraints, examples and help text.

Use [Lookup] for an exact field key or [Search] for ranked matches.
Set [SearchOptions.IncludeNested] to include fields below the root.
*/
package schemas

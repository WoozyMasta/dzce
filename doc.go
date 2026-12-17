// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

/*
Package dzce identifies, reads and writes DayZ Central Economy files.

[Formats] lists the supported XML, JSON and binary formats,
their conventional paths and the Go types used to represent them.

[LoadFile] selects a format by path and content.
Use [LoadFileAs] for an explicit file kind and [SaveFile] to write a complete file.

For in-memory data, use [Decode] and [Encode] with a known model type.
When the format depends on the input,
use [DetectContent] followed by [Kind.Decode] and [Kind.Encode].

Use [editor] for targeted changes that preserve source formatting,
[validate] for file checks and [project] for mission includes and overrides.

[editor]: https://pkg.go.dev/github.com/woozymasta/dzce/editor
[validate]: https://pkg.go.dev/github.com/woozymasta/dzce/validate
[project]: https://pkg.go.dev/github.com/woozymasta/dzce/project
*/
package dzce

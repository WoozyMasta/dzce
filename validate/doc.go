// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

/*
Package validate checks a single DayZ configuration and generates native files from model JSON.

Use it for build checks or feedback in an editor.

Start with [Default] and call [Mode.File] for a path,
[Mode.Bytes] for a buffer or [Mode.Document] to reuse an indexed revision.
Check [Result.Status] and report [Result.Diagnostics].
File read errors are returned separately.

[Strict] also flags unknown and duplicate fields.
Use [StrictXML] or [StrictJSON] to enable the extra checks for just one format.

[Generate] checks model JSON against the embedded schema and encodes a new XML or JSON file.
For references between files, use the [project package].

[project package]: https://pkg.go.dev/github.com/woozymasta/dzce/project
*/
package validate

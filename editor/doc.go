// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

/*
Package editor indexes and edits DayZ XML and JSON files
while preserving comments, formatting and content outside the Go model.

[Parse] creates an immutable document revision.
[Document.JSON] supplies model data for a form.
Use the same JSON Pointer with [LookupField] for schema metadata
and [Document.Span] for the original source range.

# Editing

[Document.Plan] produces byte edits for an editor buffer.
[Document.Patch] returns the patched bytes.
[Document.PatchFile] checks that the original bytes are still on disk before replacing the file.
Parse the result to start a new revision.

# Completion and navigation

Use [Document.Cursor] and [Document.Symbols] on a complete document.
For unfinished input, pass the bytes before the caret to [Complete].
[ParseError] retains identifiers recognized before an XML syntax error.
Offsets and spans count UTF-8 bytes.

Use [project] to resolve references across files
and [validate] to check a revision without rebuilding its index.

[project]: https://pkg.go.dev/github.com/woozymasta/dzce/project
[validate]: https://pkg.go.dev/github.com/woozymasta/dzce/validate
*/
package editor

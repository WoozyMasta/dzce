// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

/*
Package model defines Go types and codecs for DayZ XML and JSON files.
Use it to read or generate complete files when you know the format.

Pass the file type to [DecodeXML] or [DecodeJSON].
For example, [TypesFile] represents types.xml and [GameplayFile] represents cfggameplay.json.
[DecodeXMLWithDefaults] starts with caller-supplied values for omitted fields.

Edit the returned struct and pass it to [EncodeXML] or [EncodeJSON].
Encoding writes the modeled data with fresh formatting.
To preserve comments and unmodeled content, use [editor.Document.Patch].

[editor.Document.Patch]: https://pkg.go.dev/github.com/woozymasta/dzce/editor#Document.Patch
*/
package model

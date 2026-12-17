// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

/*
Package diagnostic describes problems reported by DayZ file and project checks.
Use it to display findings in an editor, build log or custom report.

A [Finding] identifies the rule, severity and source file.
When a range is available, [Finding.Start] and [Finding.End]
delimit the affected bytes, excluding the end.
Lines and byte columns start at one.
Offsets start at zero.

Use [Lookup] to explain a rule, [Token] to print its code and [Catalog] to list all rules.
[Sort] orders findings from one file by source position.
*/
package diagnostic

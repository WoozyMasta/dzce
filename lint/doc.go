// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

/*
Package lint connects DayZ Central Economy checks to [lintkit].
Use it to report file and project findings through an existing lint engine.

Create a provider with [NewLintProvider] and register it with the engine.
The provider's Catalog describes the CE rules.
Pass findings from validate or project to its Convert method
to get lintkit diagnostics with rule IDs, severity levels and source locations.

[lintkit]: https://pkg.go.dev/github.com/woozymasta/lintkit/linting
*/
package lint

// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package diagnostic

import "fmt"

// Token renders public code token for dzce diagnostics.
func Token(code Code) string {
	return fmt.Sprintf("DZCE%d", code)
}

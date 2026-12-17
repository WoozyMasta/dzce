// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package validate

import (
	"testing"

	"github.com/woozymasta/dzce"
)

// TestFindingPointers verifies field identity independently of message formatting.
func TestFindingPointers(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		kind           dzce.Kind
		input, pointer string
	}{
		{
			kind:    dzce.KindTypes,
			input:   `<types><type/></types>`,
			pointer: "/type/0/name",
		},
		{
			kind: dzce.KindTypes,
			input: `<types><type name="A">
  <flags crafted="3" count_in_map="0" count_in_cargo="0"
         count_in_hoarder="0" count_in_player="0" deloot="0"/>
</type></types>`,
			pointer: "/type/0/flags/crafted",
		},
		{
			kind:    dzce.KindGameplay,
			input:   `{"WorldsData":{"environmentMinTemps":[1]}}`,
			pointer: "/WorldsData/environmentMinTemps",
		},
		{
			kind:    dzce.KindGameplay,
			input:   `{"a/b~":1}`,
			pointer: "/a~1b~0",
		},
		{
			kind:    dzce.KindGameplay,
			input:   `{"version":"bad"}`,
			pointer: "/version",
		},
		{
			kind:    dzce.KindBunkerBroadcast,
			input:   `{"schedulerSettings":{"periods":[{"startTime":"2460"}]}}`,
			pointer: "/schedulerSettings/periods/0/startTime",
		},
	} {
		result := Strict.Bytes(tc.kind, "example", []byte(tc.input))
		if len(result.Diagnostics) != 1 || result.Diagnostics[0].Pointer != tc.pointer {
			t.Errorf("%s: %+v", tc.input, result)
		}
	}
}

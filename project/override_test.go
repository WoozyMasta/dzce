// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package project

import (
	"bytes"
	"errors"
	"fmt"
	"testing"

	"github.com/woozymasta/dzce"
	"github.com/woozymasta/dzce/model"
	"github.com/woozymasta/dzce/validate"
)

// TestProjectOverride reloads the generated file as the final real include.
// The resulting model must match the request without freezing inherited fields.
func TestProjectOverride(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		kind                                        dzce.Kind
		token, base, desired, inherited, impossible string
	}{
		{
			kind:  dzce.KindTypes,
			token: "types",
			base: `<types>
  <type name="A"><nominal>1</nominal><min>0</min></type>
</types>`,
			desired:    `{"type":[{"name":"A","nominal":0,"min":0},{"name":"B"}]}`,
			inherited:  "<min>",
			impossible: `{"type":[{"name":"A","nominal":0}]}`,
		},
		{
			kind:  dzce.KindEvents,
			token: "events",
			base: `<events>
  <event name="E"><children><child type="A" min="2" max="4"/></children></event>
</events>`,
			desired:    `{"event":[{"name":"E","children":{"child":[{"type":"A","min":2,"max":5}]}}]}`,
			inherited:  "min=",
			impossible: `{"event":[{"name":"E"}]}`,
		},
		{
			kind:  dzce.KindSpawnableTypes,
			token: "spawnabletypes",
			base: `<spawnabletypes>
  <type name="A"><hoarder/><tag name="Tag"/></type>
</spawnabletypes>`,
			desired:    `{"type":[{"name":"A","unique":{},"tag":[{"name":"Tag"}]}]}`,
			inherited:  "<tag",
			impossible: `{"type":[{"name":"A"}]}`,
		},
		{
			kind:  dzce.KindGlobals,
			token: "globals",
			base: `<variables>
  <var name="X" type="0" value="1"/><var name="Y" type="0" value="2"/>
</variables>`,
			desired:    `{"var":[{"name":"X","type":0,"value":"0"},{"name":"Y","type":0,"value":"2"}]}`,
			inherited:  `name="Y"`,
			impossible: `{"var":[{"name":"X","type":1,"value":"0"},{"name":"Y","type":0,"value":"2"}]}`,
		},
		{
			kind:  dzce.KindEconomy,
			token: "economy",
			base: `<economy>
  <dynamic init="1" load="1"/><animals init="0"/>
</economy>`,
			desired:    `{"dynamic":{"init":0},"animals":{"init":0}}`,
			inherited:  "<animals",
			impossible: `{"animals":{"init":0}}`,
		},
		{
			kind:       dzce.KindMessages,
			token:      "messages",
			base:       "<messages><message><text>one</text></message></messages>",
			desired:    `{"message":[{"text":"one"},{"text":"two"}]}`,
			inherited:  "one",
			impossible: `{"message":[{"text":"changed"}]}`,
		},
	} {
		t.Run(tc.token, func(t *testing.T) {
			t.Parallel()

			opts := Options{
				Baseline: []MergeSource{{Kind: tc.kind, Path: "base"}},
				Drafts:   map[string][]byte{"base": []byte(tc.base)},
			}

			p, err := Open(t.Context(), opts)
			if err != nil {
				t.Fatal(err)
			}

			delta, err := p.BuildOverride(tc.kind, []byte(tc.desired))
			if err != nil || bytes.Contains(delta, []byte(tc.inherited)) {
				t.Fatalf("override: %s %v", delta, err)
			}

			opts.Core = "core"
			opts.Drafts["core"] = fmt.Appendf(nil, `<economycore>
  <ce folder=""><file name="patch" type="%s"/></ce>
</economycore>`, tc.token)
			opts.Drafts["patch"] = delta

			preview, err := Open(t.Context(), opts)
			if err != nil {
				t.Fatal(err)
			}

			view, err := preview.Merged(tc.kind)
			if err != nil {
				t.Fatal(err)
			}

			want, err := validate.Generate(tc.kind, []byte(tc.desired))
			if err != nil || !bytes.Equal(view.Bytes(), want) {
				t.Fatalf("view: %s, expected %s, %v", view.Bytes(), want, err)
			}

			if data, err := p.BuildOverride(
				tc.kind,
				[]byte(tc.impossible),
			); data != nil ||
				!errors.Is(err, ErrUnrepresentableOverride) {
				t.Fatalf("impossible override: %s %v", data, err)
			}
		})
	}
}

// TestProjectOverrideRejectsLoss checks edits that would silently keep base values.
func TestProjectOverrideRejectsLoss(t *testing.T) {
	t.Parallel()

	p, err := Open(t.Context(), Options{
		Baseline: []MergeSource{{Path: "types.xml"}},
		Drafts: map[string][]byte{"types.xml": []byte(`<types>
  <type name="A"/><type name="B"/>
</types>`)},
	})
	if err != nil {
		t.Fatal(err)
	}

	for _, desired := range []string{
		`{"type":[{"name":"B"},{"name":"A"}]}`,
		`{"type":[{"name":"A"}]}`,
		`{"type":[{"name":"A"},{"name":"C"}]}`,
	} {
		if data, err := p.BuildOverride(
			dzce.KindTypes,
			[]byte(desired),
		); data != nil ||
			!errors.Is(err, ErrUnrepresentableOverride) {
			t.Fatal(desired, err)
		}
	}

	if _, err := p.BuildOverride(
		dzce.KindTypes,
		[]byte(`{"type":[{"name":"A","extra":0}]}`),
	); !errors.Is(
		err,
		model.ErrUnsupportedValue,
	) {
		t.Fatal(err)
	}

	if _, err := p.BuildOverride(
		dzce.KindGameplay, []byte("{}"),
	); !errors.Is(err, dzce.ErrUnsupportedKind) {
		t.Fatal(err)
	}
}

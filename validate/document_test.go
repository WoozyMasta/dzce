// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package validate

import (
	"reflect"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/woozymasta/dzce"
	"github.com/woozymasta/dzce/editor"
	"github.com/woozymasta/dzce/internal/revision"
	"github.com/woozymasta/dzce/model"
)

// TestSharedDecode checks that readers share one model and callers own their edits.
func TestSharedDecode(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32

	format, _ := dzce.KindTypes.Format()

	state, err := revision.Parse(
		format,
		"types.xml",
		[]byte(`<types><type name="Apple"/></types>`),
		func(raw []byte) (any, error) {
			calls.Add(1)

			return model.DecodeXML[model.TypesFile](raw)
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	doc := (*editor.Document)(state)

	var readers sync.WaitGroup

	for _, mode := range []Mode{Default, Strict} {
		readers.Go(func() {
			if result := mode.Document(doc); result.ErrorCount != 0 {
				t.Error(result.Diagnostics)
			}
		})
	}

	readers.Wait()

	value, err := doc.Decode()
	if err != nil {
		t.Fatal(err)
	}

	value.(*model.TypesFile).Types[0].Name = "Pear"

	data, err := doc.JSON()
	if err != nil || string(data) != `{"type":[{"name":"Apple"}]}` || calls.Load() != 1 {
		t.Fatalf("projection %s, error %v, shared decodes %d", data, err, calls.Load())
	}
}

// TestDocumentRevision checks concurrent readers, presence and diagnostic parity.
func TestDocumentRevision(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct{ path, input, pointer, missing, text string }{
		{
			path:    "types.xml",
			input:   `<types><type name=""><min>0</min><mod/></type></types>`,
			pointer: "/type/0/name",
			missing: "/type/0/nominal",
			text:    "",
		},
		{
			path:    "cfgweather.xml",
			input:   `<weather enable="0"/>`,
			pointer: "/enable",
			missing: "/reset",
			text:    "0",
		},
		{
			path:    "cfggameplay.json",
			input:   `{"version":0,"unknown":true}`,
			pointer: "/version",
			missing: "/GeneralData",
			text:    "0",
		},
	} {
		input := []byte(tc.input)

		doc, err := editor.Parse(dzce.KindUnknown, tc.path, input)
		if err != nil {
			t.Fatal(err)
		}

		clear(input)
		clear(doc.Bytes())

		span, ok := doc.Span(tc.pointer)
		if !ok || tc.input[span.Start:span.End] != tc.text {
			t.Fatalf("%s: %+v", tc.pointer, span)
		}

		if _, ok := doc.Span(tc.missing); ok {
			t.Fatal(tc.missing)
		}

		var group sync.WaitGroup

		for i := range 6 {
			group.Go(func() {
				strict := i%2 == 0
				opts := Default

				if strict {
					opts = Strict
				}

				got := opts.Document(doc)
				want := opts.Bytes(dzce.KindUnknown, tc.path, []byte(tc.input))

				if !reflect.DeepEqual(got, want) {
					t.Errorf("%s: got %+v, want %+v", tc.path, got, want)
				}

				clear(got.Diagnostics)

				if got, err := doc.Patch(); err != nil || string(got) != tc.input {
					t.Errorf("%s: %s %v", tc.path, got, err)
				}
			})
		}

		group.Wait()
	}
}

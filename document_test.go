// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"sync"
	"testing"
)

// TestCatalogRoundTrip checks every text model against its actual embedded schema.
func TestCatalogRoundTrip(t *testing.T) {
	t.Parallel()

	list := Formats()
	if len(list) != 32 || len(modelKinds) != len(list) {
		t.Fatalf("catalog: %d formats, %d models", len(list), len(modelKinds))
	}

	for _, info := range list {
		t.Run(string(info.Kind), func(t *testing.T) {
			t.Parallel()

			k := info.Kind
			if found, ok := k.Format(); !ok || found != info || ParseKind(string(k)) != k {
				t.Fatalf("lookup: %+v", info)
			}

			if info.IncludeType != "" && KindFromEconomyCoreType(info.IncludeType) != k {
				t.Fatal(info.IncludeType)
			}

			if k == KindAreaFlagsMap {
				if _, err := k.Generate([]byte("{}")); !errors.Is(err, ErrUnsupportedKind) {
					t.Fatal(err)
				}

				return
			}

			var raw []byte

			switch k {
			case KindExternalLocks, KindBunkerBroadcast:
				raw = []byte("{}")

			case KindPlayerRestrictedArea:
				raw = []byte(`{"safePositions2D":[[1,2]]}`)

			default:
				raw = readSampleByKind(t, k)
			}

			checkDocumentRoundTrip(t, k, info.Path, raw)
		})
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

		doc, err := ParseDocument(KindUnknown, tc.path, input)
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
				opts := ValidationOptions{StrictXML: strict, StrictJSON: strict}
				got := doc.Validate(opts)
				want := opts.ValidateContent(tc.path, []byte(tc.input))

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

// TestDocumentSyntax checks that bad input never becomes a writable revision.
func TestDocumentSyntax(t *testing.T) {
	t.Parallel()

	for _, input := range []string{
		"", "{", "{} {}", `{"a":"\ud800"}`, "{\"a\":\"\xff\"}",
	} {
		if doc, err := ParseDocument(
			KindGameplay, "", []byte(input),
		); err == nil || doc != nil {
			t.Errorf("accepted %q", input)
		}
	}
}

// TestDocumentGeneration rejects input that a typed decoder could silently discard.
func TestDocumentGeneration(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		kind Kind
		raw  string
	}{
		{kind: KindTypes, raw: `{"type":[{"Name":"A"}]}`},
		{kind: KindTypes, raw: `{"type":[{"name":"A","name":"B"}]}`},
		{kind: KindTypes, raw: `{"type":[{"name":"A","min":null}]}`},
		{kind: KindTypes, raw: `{"type":[{"name":"A","flags":{"crafted":3}}]}`},
		{kind: KindTypes, raw: `{"type":[{"name":"\u0000"}]}`},
		{kind: KindGameplay, raw: `{"version":1,"version":2}`},
		{kind: KindGameplay, raw: `{"version":1,"typo":1}`},
		{kind: KindGameplay, raw: `null`},
	} {
		if out, err := tc.kind.Generate([]byte(tc.raw)); err == nil || out != nil {
			t.Errorf("accepted %s", tc.raw)
		}
	}

	if _, err := Decode[struct{}]([]byte("{}")); !errors.Is(err, ErrUnsupportedValue) {
		t.Fatal(err)
	}

	if _, err := Encode[TypesFile](nil); !errors.Is(err, ErrUnsupportedValue) {
		t.Fatal(err)
	}
}

// checkDocumentRoundTrip compares model JSON after a complete native regeneration.
func checkDocumentRoundTrip(t *testing.T, k Kind, path string, raw []byte) {
	t.Helper()

	doc, err := ParseDocument(k, path, raw)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}

	model, err := doc.JSON()
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}

	out, err := k.Generate(model)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}

	other, err := ParseDocument(k, path, out)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}

	got, err := other.JSON()
	if err != nil || !bytes.Equal(got, model) {
		t.Fatalf("%s: model changed after generation (%v)", path, err)
	}
}

// patchDocument exercises parsing and patching as one operation.
func patchDocument(kind Kind, data []byte, edits ...Edit) ([]byte, error) {
	doc, err := ParseDocument(kind, "", data)
	if err != nil {
		return nil, err
	}

	return doc.Patch(edits...)
}

// quoted passes a lexical XML value through the JSON edit contract.
func quoted(value string) json.RawMessage {
	raw, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}

	return raw
}

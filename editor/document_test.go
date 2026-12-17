// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package editor

import (
	"encoding/json"
	"errors"
	"sync"
	"testing"

	"github.com/woozymasta/dzce"
	"github.com/woozymasta/dzce/internal/revision"
	"github.com/woozymasta/dzce/internal/xmlindex"
	"github.com/woozymasta/dzce/model"
)

// TestDocumentPositions shares the lazy line index between readers of one revision.
func TestDocumentPositions(t *testing.T) {
	t.Parallel()

	const input = "<types>\r\n  <type name='Я'/>\n</types>"

	doc, err := Parse(dzce.KindTypes, "types.xml", []byte(input))
	if err != nil {
		t.Fatal(err)
	}

	root := (*revision.Snapshot)(doc).Root()
	if root.Spans("type") != nil ||
		doc.Position(-1).Line != 0 ||
		doc.Position(len(input)+1).Line != 0 {
		t.Fatal("invalid pointer or offset resolved")
	}

	var group sync.WaitGroup

	for range 8 {
		group.Go(func() {
			for child := range root.Children("type") {
				loc := child.Location(doc.Path(), "@name")
				if loc.Start.Line != 2 ||
					loc.Start.Column != 15 ||
					loc.End.Column != 17 ||
					doc.Position(loc.Start.Offset) != loc.Start ||
					input[loc.Start.Offset:loc.End.Offset] != "Я" {
					t.Errorf("unexpected location %+v", loc)
				}
			}
		})
	}

	group.Wait()
}

// TestForeignOffset ignores errors from a different revision.
func TestForeignOffset(t *testing.T) {
	t.Parallel()

	for _, raw := range []string{"{}", "{\"field\":null}"} {
		doc, err := Parse(dzce.KindGameplay, "cfggameplay.json", []byte(raw))
		if err != nil {
			t.Fatal(err)
		}

		state := (*revision.Snapshot)(doc)
		for _, cause := range []error{model.ErrInvalidJSONRoot, &json.SyntaxError{Offset: 1024}} {
			if loc := state.Failure(cause, false); loc.Start.Line != 0 || loc.End.Line != 0 {
				t.Fatalf("unexpected position for %v in %s", cause, raw)
			}
		}
	}
}

// TestRevisionRoot keeps non-XML results safe for generic source queries.
func TestRevisionRoot(t *testing.T) {
	t.Parallel()

	doc, err := Parse(dzce.KindGameplay, "cfggameplay.json", []byte("{}"))
	if err != nil {
		t.Fatal(err)
	}

	root := (*revision.Snapshot)(doc).Root()
	if root != (xmlindex.Element{}) || root.Pointer("@name") != "" {
		t.Fatal("unexpected XML root")
	}
}

// TestDocumentSyntax checks that bad input never becomes a writable revision.
func TestDocumentSyntax(t *testing.T) {
	t.Parallel()

	for _, input := range []string{
		"", "{", "{} {}", `{"a":"\ud800"}`, "{\"a\":\"\xff\"}",
	} {
		if doc, err := Parse(
			dzce.KindGameplay, "", []byte(input),
		); err == nil || doc != nil {
			t.Errorf("accepted %q", input)
		}
	}
}

// TestDecodeXMLDocument checks the same root boundaries as the editor index.
func TestDecodeXMLDocument(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		raw  string
		want error
	}{
		{"\uFEFF<?xml version='1.0'?><types/>\n<!-- end --><?done?>", nil},
		{"<!-- no root -->", model.ErrXMLRootCount},
		{"<types/>\n<types/>", model.ErrXMLMultipleRootElements},
		{"before<types/>", model.ErrXMLTextOutsideRoot},
		{"<types/>after", model.ErrXMLTextOutsideRoot},
	} {
		data := []byte(tc.raw)
		_, decodeErr := dzce.Decode[model.TypesFile](data)
		_, indexErr := Parse(dzce.KindTypes, "", data)

		if !errors.Is(decodeErr, tc.want) || !errors.Is(indexErr, tc.want) {
			t.Errorf("%q: decode %v, index %v, want %v", tc.raw, decodeErr, indexErr, tc.want)
		}
	}

	if _, err := dzce.KindTypes.Decode([]byte("<types/><!--")); err == nil {
		t.Fatal("accepted malformed trailing comment")
	}
}

// patchDocument exercises parsing and patching as one operation.
func patchDocument(kind dzce.Kind, data []byte, edits ...Edit) ([]byte, error) {
	doc, err := Parse(kind, "", data)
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

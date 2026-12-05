// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"bytes"
	"encoding/xml"
	"errors"
	"iter"
	"reflect"
	"strings"

	"github.com/woozymasta/lintkit/lint"
)

// xmlNode indexes one element in document order without retaining decoder buffers.
// All spans refer to the unmodified bytes in validationSource.data.
type xmlNode struct {
	model *xmlElement // model is nil for scalar or unknown elements.
	open  sourceSpan  // open includes the opening tag and its attributes.
	text  sourceSpan  // text is the sole nonblank character token, or negative end for split content.
	end   int         // end includes the closing tag (equal to open.end for an empty tag).
	next  int         // next skips the entire subtree in the flat node slice.
}

// xmlRef is stable across growth of the index while scanning.
type xmlRef struct {
	source *validationSource // source owns the input and the index.
	index  int               // index is the element's position in preorder.
}

// xmlAttrSpan separates the qualified name and the raw bytes inside the quotes.
type xmlAttrSpan struct {
	name  sourceSpan // name includes any prefix.
	value sourceSpan // value excludes both quotes, even for an empty string.
}

// xmlLocation survives a merge without keeping the input or its index alive.
type xmlLocation struct {
	path  string        // path identifies the declaring document even when indexing failed.
	start lint.Position // start includes the first byte of the field.
	end   lint.Position // end points just past the field.
}

// xmlRoot starts navigation at the document element after a successful scan.
func (s *validationSource) xmlRoot() xmlRef {
	return xmlRef{source: s}
}

// node resolves a reference only for the duration of a lookup.
func (r xmlRef) node() *xmlNode {
	return &r.source.nodes[r.index]
}

// name locates the qualified name immediately after the opening angle bracket.
func (r xmlRef) name() sourceSpan {
	open := r.node().open
	start := open.start + 1
	end := bytes.IndexAny(r.source.data[start:open.end], " \t\r\n/>")

	return sourceSpan{start: start, end: start + end}
}

// local matches encoding/xml's unqualified field tags.
func (r xmlRef) local(span sourceSpan) []byte {
	raw := r.source.data[span.start:span.end]

	return raw[bytes.LastIndexByte(raw, ':')+1:]
}

// attributes resolves offsets lazily.
// Token has already checked XML syntax,
// so a matching literal quote terminates a value and an entity never does.
func (r xmlRef) attributes() iter.Seq[xmlAttrSpan] {
	return func(yield func(xmlAttrSpan) bool) {
		tag := r.node().open
		data := r.source.data[:tag.end]

		for pos := r.name().end; pos < tag.end; {
			i := bytes.IndexAny(data[pos:], "'\"")
			if i < 0 {
				return
			}

			quote := pos + i
			key := bytes.Trim(data[pos:quote], " \r\n\t=")
			start := pos + bytes.Index(data[pos:quote], key)
			end := quote + 1 + bytes.IndexByte(data[quote+1:], data[quote])

			if end <= quote {
				return
			}

			if !yield(xmlAttrSpan{
				name:  sourceSpan{start: start, end: start + len(key)},
				value: sourceSpan{start: quote + 1, end: end},
			}) {
				return
			}

			pos = end + 1
		}
	}
}

// attributeAt matches the decoder's attribute ordinal, including namespace declarations.
func (r xmlRef) attributeAt(index int) xmlAttrSpan {
	for attr := range r.attributes() {
		if index == 0 {
			return attr
		}

		index--
	}

	return xmlAttrSpan{name: r.node().open, value: r.node().open}
}

// attribute returns the last matching local name, as in typed XML decoding.
func (r xmlRef) attribute(name string) (sourceSpan, bool) {
	attr, _ := r.attributeSpan(name)

	return attr.value, attr.name.start != 0
}

// attributeSpan retains the last occurrence for decoding and flags ambiguous writes.
func (r xmlRef) attributeSpan(name string) (xmlAttrSpan, bool) {
	var (
		match    xmlAttrSpan
		repeated bool
	)

	for attr := range r.attributes() {
		raw := r.source.data[attr.name.start:attr.name.end]
		if !bytes.HasPrefix(raw, []byte("xmlns:")) && string(r.local(attr.name)) == name {
			repeated = match.name.start != 0
			match = attr
		}
	}

	return match, repeated
}

// scalar returns a contiguous value only for a leaf with one meaningful text token.
// Keep entity spelling and exclude CDATA delimiters from the value.
func (r xmlRef) scalar() (sourceSpan, bool) {
	n := r.node()
	span := n.text

	if n.next != r.index+1 || span.end <= 0 {
		return sourceSpan{}, false
	}

	return r.source.xmlTextSpan(span), true
}

// xmlTextSpan excludes CDATA delimiters from a single character token.
func (s *validationSource) xmlTextSpan(span sourceSpan) sourceSpan {
	raw := s.data[span.start:span.end]
	if bytes.HasPrefix(raw, []byte("<![CDATA[")) {
		span.start += len("<![CDATA[")
		span.end -= len("]]>")
	}

	return span
}

// textTarget narrows a diagnostic to the trimmed scalar while the index retains its full spelling.
// Empty or mixed values use the opening tag.
func (r xmlRef) textTarget() sourceSpan {
	span, ok := r.scalar()
	if !ok || r.node().model != nil {
		return r.node().open
	}

	raw := r.source.data[span.start:span.end]
	trimmed := bytes.TrimSpace(raw)
	start := span.start + bytes.Index(raw, trimmed)

	return sourceSpan{start: start, end: start + len(trimmed)}
}

// children iterates over direct children, skipping complete unrelated subtrees.
func (r xmlRef) children(name string) iter.Seq[xmlRef] {
	return func(yield func(xmlRef) bool) {
		if r.source == nil {
			return
		}

		for i := r.index + 1; i < r.node().next; i = r.source.nodes[i].next {
			child := xmlRef{source: r.source, index: i}
			if string(child.local(child.name())) == name && !yield(child) {
				return
			}
		}
	}
}

// records pairs decoded entries with occurrences, never with potentially duplicated names.
// Repeated wrappers append to the same decoded slice.
func (r xmlRef) records(path string, count int) iter.Seq2[int, xmlRef] {
	return func(yield func(int, xmlRef) bool) {
		if count == 0 {
			return
		}

		i := 0
		emit := func(child xmlRef) bool {
			more := yield(i, child)
			i++

			return more && i < count
		}
		name, inner, wrapped := strings.Cut(path, "/")

		for child := range r.children(name) {
			if wrapped {
				for sub := range child.children(inner) {
					if !emit(sub) {
						return
					}
				}
			} else if !emit(child) {
				return
			}
		}

		// An unmatched entry must not suppress validation of the decoded model.
		for ; i < count; i++ {
			if !yield(i, r) {
				return
			}
		}
	}
}

// target resolves a diagnostic selector.
// Missing values use the containing opening tag.
// Repeated structs merge attributes during decoding.
func (r xmlRef) target(field string) sourceSpan {
	span := r.node().open
	if field == "" {
		return span
	}

	if name, ok := strings.CutPrefix(field, "@"); ok {
		if value, found := r.attribute(name); found {
			return value
		}

		return span
	}

	child, attr, isAttr := strings.Cut(field, "/@")
	found := false

	for item := range r.children(child) {
		if !isAttr {
			span = item.textTarget()
		} else if value, ok := item.attribute(attr); ok {
			span = value
			found = true
		} else if !found {
			span = item.node().open
		}
	}

	return span
}

// location resolves positions before the source index is released.
func (r xmlRef) location(path, field string) xmlLocation {
	loc := xmlLocation{path: path}

	if r.source != nil {
		span := r.target(field)
		loc.start = r.source.position(path, span.start)
		loc.end = r.source.position(path, span.end)
	}

	return loc
}

// diagnostic restores a saved source range on a tree finding.
func (loc xmlLocation) diagnostic(code lint.Code, message string) lint.Diagnostic {
	d := newDiagnostic(code, loc.path, message)
	d.Start, d.End = loc.start, loc.end

	return d
}

// diagnostic attaches a single finding at the point where its field is known.
func (r xmlRef) diagnostic(field string, code lint.Code, path, message string) lint.Diagnostic {
	return r.location(path, field).diagnostic(code, message)
}

// locateXMLError uses the typed decoder cursor to distinguish element text conversion
// (after the closing tag) from attribute conversion (after open).
func (s *validationSource) locateXMLError(failure []lint.Diagnostic, err error) {
	decode, ok := errors.AsType[*xmlDecodeError](err)
	if !ok {
		return
	}

	span := sourceSpan{start: decode.offset, end: decode.offset}

	for i := range s.nodes {
		node := &s.nodes[i]
		ref := xmlRef{source: s, index: i}

		switch decode.offset {
		case node.open.end:
			span = ref.invalidAttribute()

		case node.end:
			span = ref.textTarget()

		default:
			continue
		}

		break
	}

	s.locate(failure, span)
}

// invalidAttribute replays single attributes with the original model only after a conversion failure.
// This also handles custom text unmarshallers.
func (r xmlRef) invalidAttribute() sourceSpan {
	n := r.node()
	if n.model == nil {
		return n.open
	}

	data := r.source.data
	name := data[n.open.start:r.name().end]
	// A mismatched XMLName fails even without attributes.
	if r.index == 0 && xml.Unmarshal(
		append(bytes.Clone(name), '/', '>'),
		reflect.New(n.model.typ).Interface(),
	) != nil {
		return n.open
	}

	for attr := range r.attributes() {
		if _, ok := n.model.attributes[string(r.local(attr.name))]; !ok {
			continue
		}

		tag := bytes.Clone(name)
		tag = append(tag, ' ')
		tag = append(tag, data[attr.name.start:attr.value.end+1]...)
		tag = append(tag, '/', '>')

		if err := xml.Unmarshal(tag, reflect.New(n.model.typ).Interface()); err != nil {
			return attr.value
		}
	}

	return n.open
}

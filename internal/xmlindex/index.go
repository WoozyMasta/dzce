// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

// Package xmlindex indexes, queries and edits DayZ XML without rewriting unrelated bytes.
package xmlindex

import (
	"bytes"
	"encoding/xml"
	"errors"
	"iter"
	"reflect"
	"sort"
	"strconv"
	"strings"

	"github.com/woozymasta/dzce/diagnostic"
	"github.com/woozymasta/dzce/internal/source"
	"github.com/woozymasta/dzce/model"
)

// node indexes one element in document order without retaining decoder buffers.
// All spans refer to the unmodified bytes in the source buffer.
type node struct {
	model   *Shape      // model is nil for scalar or unknown elements.
	parent  int         // parent identifies the enclosing element, or -1 at the root.
	ordinal int         // ordinal is the original sibling index for repeated model fields.
	open    source.Span // open includes the opening tag and its attributes.
	text    source.Span // text is the sole nonblank character token, or negative end for split content.
	End     int         // End includes the closing tag (equal to open.End for an empty tag).
	next    int         // next skips the entire subtree in the flat node slice.
}

// Element is a read-only view of an indexed XML element.
// Its zero value represents a missing element.
type Element struct {
	source *Index // source owns the input and the index.
	index  int    // index is the element's position in preorder.
}

// attrSpan separates the qualified name and the raw bytes inside the quotes.
type attrSpan struct {
	name  source.Span // name includes any prefix.
	value source.Span // value excludes both quotes, even for an empty string.
}

// Children iterates over direct children, skipping complete unrelated subtrees.
func (r Element) Children(name string) iter.Seq[Element] {
	return func(yield func(Element) bool) {
		if r.source == nil {
			return
		}

		for i := r.index + 1; i < r.node().next; i = r.source.nodes[i].next {
			child := Element{source: r.source, index: i}
			if string(child.local(child.name())) == name && !yield(child) {
				return
			}
		}
	}
}

// Records pairs decoded entries with occurrences, never with potentially duplicated names.
//
// Use a local name or wrapper/child. If fewer than count elements are present,
// the remaining records use the enclosing element for diagnostics.
func (r Element) Records(path string, count int) iter.Seq2[int, Element] {
	return func(yield func(int, Element) bool) {
		if count <= 0 {
			return
		}

		i := 0
		emit := func(child Element) bool {
			more := yield(i, child)
			i++

			return more && i < count
		}
		name, inner, wrapped := strings.Cut(path, "/")

		for child := range r.Children(name) {
			if wrapped {
				for sub := range child.Children(inner) {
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

// Location resolves a child name, @attribute or child/@attribute.
// An empty or missing field selects the opening tag.
func (r Element) Location(path, field string) source.Location {
	loc := source.Location{Path: path}

	if r.source != nil {
		span := r.target(field)
		if strings.HasPrefix(field, "@") {
			loc.Pointer = r.Pointer(field)
		} else {
			loc.Pointer = r.source.xmlPointer(span)
		}

		loc.Start = r.source.Position(path, span.Start)
		loc.End = r.source.Position(path, span.End)
	}

	return loc
}

// Diagnostic attaches a single finding at the point where its field is known.
func (r Element) Diagnostic(field string, code diagnostic.Code, path, message string) diagnostic.Finding {
	return r.Location(path, field).Diagnostic(code, message)
}

// Pointer returns the model path of this element or its @attribute.
// Pass an empty string for the element itself.
func (r Element) Pointer(attr string) string {
	var b strings.Builder

	if r.source == nil || !r.appendPointer(&b, false) {
		return ""
	}

	if attr != "" {
		shape := r.node().model
		if shape == nil || shape.tokens[attr] == "" {
			return ""
		}

		b.WriteByte('/')
		b.WriteString(shape.tokens[attr])
	}

	return b.String()
}

// Spans locates XML fields relative to this element.
func (r Element) Spans(pointer string) []source.Span {
	if r.source == nil || (pointer != "" && !strings.HasPrefix(pointer, "/")) {
		return nil
	}

	return r.spans(pointer, nil)
}

// ChildField reports whether a property is modeled and has an authored child element.
func (r Element) ChildField(token string) (known, present bool) {
	if r.source == nil || r.node().model == nil {
		return false, false
	}

	prop, ok := r.node().model.properties[token]
	if !ok || prop.attr {
		return ok, false
	}

	for range r.Children(prop.name) {
		return true, true
	}

	return true, false
}

// Root starts navigation at the document element after a successful scan.
func (s *Index) Root() Element {
	if len(s.nodes) == 0 {
		return Element{}
	}

	return Element{source: s}
}

// node resolves a reference only for the duration of a lookup.
func (r Element) node() *node {
	return &r.source.nodes[r.index]
}

// name locates the qualified name immediately after the opening angle bracket.
func (r Element) name() source.Span {
	open := r.node().open
	start := open.Start + 1
	end := bytes.IndexAny(r.source.Data[start:open.End], " \t\r\n/>")

	return source.Span{Start: start, End: start + end}
}

// local matches encoding/xml's unqualified field tags.
func (r Element) local(span source.Span) []byte {
	raw := r.source.Data[span.Start:span.End]

	return raw[bytes.LastIndexByte(raw, ':')+1:]
}

// attributeName excludes namespace declarations from CE field lookup.
func (r Element) attributeName(attr attrSpan) string {
	raw := r.source.Data[attr.name.Start:attr.name.End]
	if bytes.Equal(raw, []byte("xmlns")) || bytes.HasPrefix(raw, []byte("xmlns:")) {
		return ""
	}

	return string(r.local(attr.name))
}

// attributes resolves offsets lazily.
// Token has already checked XML syntax,
// so a matching literal quote terminates a value and an entity never does.
func (r Element) attributes() iter.Seq[attrSpan] {
	return func(yield func(attrSpan) bool) {
		tag := r.node().open
		data := r.source.Data[:tag.End]

		for pos := r.name().End; pos < tag.End; {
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

			if !yield(attrSpan{
				name:  source.Span{Start: start, End: start + len(key)},
				value: source.Span{Start: quote + 1, End: end},
			}) {
				return
			}

			pos = end + 1
		}
	}
}

// attributeAt matches the decoder's attribute ordinal, including namespace declarations.
func (r Element) attributeAt(index int) attrSpan {
	for attr := range r.attributes() {
		if index == 0 {
			return attr
		}

		index--
	}

	return attrSpan{name: r.node().open, value: r.node().open}
}

// attribute returns the last matching local name, as in typed XML decoding.
func (r Element) attribute(name string) (source.Span, bool) {
	attr, _ := r.attributeSpan(name)

	return attr.value, attr.name.Start != 0
}

// attributeSpan retains the last occurrence for decoding and flags ambiguous writes.
func (r Element) attributeSpan(name string) (attrSpan, bool) {
	var (
		match    attrSpan
		repeated bool
	)

	for attr := range r.attributes() {
		if r.attributeName(attr) == name {
			repeated = match.name.Start != 0
			match = attr
		}
	}

	return match, repeated
}

// scalar returns a contiguous value only for a leaf with one meaningful text token.
// Keep entity spelling and exclude CDATA delimiters from the value.
func (r Element) scalar() (source.Span, bool) {
	n := r.node()
	span := n.text

	if n.next != r.index+1 || span.End <= 0 {
		return source.Span{}, false
	}

	return r.source.xmlTextSpan(span), true
}

// xmlTextSpan excludes CDATA delimiters from a single character token.
func (s *Index) xmlTextSpan(span source.Span) source.Span {
	raw := s.Data[span.Start:span.End]
	if bytes.HasPrefix(raw, []byte("<![CDATA[")) {
		span.Start += len("<![CDATA[")
		span.End -= len("]]>")
	}

	return span
}

// textTarget narrows a diagnostic to the trimmed scalar while the index retains its full spelling.
// Empty or mixed values use the opening tag.
func (r Element) textTarget() source.Span {
	span, ok := r.scalar()
	if !ok || r.node().model != nil {
		return r.node().open
	}

	raw := r.source.Data[span.Start:span.End]
	trimmed := bytes.TrimSpace(raw)
	start := span.Start + bytes.Index(raw, trimmed)

	return source.Span{Start: start, End: start + len(trimmed)}
}

// target resolves a diagnostic selector.
// Missing values use the containing opening tag.
// Repeated structs merge attributes during decoding.
func (r Element) target(field string) source.Span {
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

	for item := range r.Children(child) {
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

// LocateError uses the typed decoder cursor to distinguish element text conversion
// (after the closing tag) from attribute conversion (after open).
func (s *Index) LocateError(failure []diagnostic.Finding, err error) {
	decode, ok := errors.AsType[*model.XMLDecodeError](err)
	if !ok || decode.Offset < 0 || decode.Offset > len(s.Data) {
		return
	}

	span := source.Span{Start: decode.Offset, End: decode.Offset}

	for i := range s.nodes {
		node := &s.nodes[i]
		ref := Element{source: s, index: i}

		switch decode.Offset {
		case node.open.End:
			span = ref.invalidAttribute()

		case node.End:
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
func (r Element) invalidAttribute() source.Span {
	n := r.node()
	if n.model == nil {
		return n.open
	}

	data := r.source.Data
	name := data[n.open.Start:r.name().End]
	// A mismatched XMLName fails even without attributes.
	if r.index == 0 && xml.Unmarshal(
		append(bytes.Clone(name), '/', '>'),
		reflect.New(n.model.typ).Interface(),
	) != nil {
		return n.open
	}

	for attr := range r.attributes() {
		if _, ok := n.model.attributes[r.attributeName(attr)]; !ok {
			continue
		}

		tag := bytes.Clone(name)
		tag = append(tag, ' ')
		tag = append(tag, data[attr.name.Start:attr.value.End+1]...)
		tag = append(tag, '/', '>')

		if err := xml.Unmarshal(tag, reflect.New(n.model.typ).Interface()); err != nil {
			return attr.value
		}
	}

	return n.open
}

// xmlAt finds the innermost element containing a byte, including its tags.
// An open node has no end offset yet while streaming structural diagnostics.
func (s *Index) xmlAt(offset int) (Element, bool) {
	i := sort.Search(len(s.nodes), func(i int) bool { return s.nodes[i].open.Start > offset }) - 1
	for i >= 0 {
		node := &s.nodes[i]
		if node.End == 0 || offset < node.End {
			return Element{source: s, index: i}, true
		}

		i = node.parent
	}

	return Element{}, false
}

// xmlPointer maps exact attribute or element ranges to the original model.
func (s *Index) xmlPointer(span source.Span) string {
	r, ok := s.xmlAt(span.Start)
	if !ok {
		return ""
	}

	if span.Start > r.name().End && span.Start < r.node().open.End {
		for attr := range r.attributes() {
			if span == attr.name || span == attr.value {
				return r.Pointer("@" + r.attributeName(attr))
			}
		}
	}

	return r.Pointer("")
}

// appendPointer writes ancestors first without allocating an intermediate path per level.
func (r Element) appendPointer(b *strings.Builder, pattern bool) bool {
	if r.index == 0 {
		return true
	}

	parent := Element{source: r.source, index: r.node().parent}
	shape := parent.node().model

	if shape == nil {
		return false
	}

	key := shape.tokens[string(r.local(r.name()))]
	if key == "" || !parent.appendPointer(b, pattern) {
		return false
	}

	if pattern {
		b.WriteByte('.')
	} else {
		b.WriteByte('/')
	}

	b.WriteString(key)

	if shape.properties[key].typ.Kind() == reflect.Slice {
		if pattern {
			b.WriteString("[]")

			return true
		}

		b.WriteByte('/')
		b.WriteString(strconv.Itoa(r.node().ordinal))
	}

	return true
}

// attributeValue decodes entity references using the same XML decoder as the model.
func (r Element) attributeValue(attr attrSpan) string {
	data := r.source.Data
	raw := data[attr.value.Start:attr.value.End]

	if !bytes.ContainsAny(raw, "&\r") {
		return string(raw)
	}

	open := r.node().open
	decoder := xml.NewDecoder(bytes.NewReader(data[open.Start:open.End]))

	token, err := decoder.Token()
	if err != nil {
		return ""
	}

	tag := token.(xml.StartElement)
	for i, a := range tag.Attr {
		if r.attributeAt(i) == attr {
			return a.Value
		}
	}

	return ""
}

// spans follows authored XML occurrences without materializing absent fields.
func (r Element) spans(pointer string, out []source.Span) []source.Span {
	node := r.node()
	if pointer == "" {
		return append(out, source.Span{Start: node.open.Start, End: node.End})
	}

	if node.model == nil {
		return out
	}

	key, tail := source.SplitPointer(pointer)
	prop, ok := node.model.properties[key]

	if !ok {
		return out
	}

	if prop.attr {
		if tail == "" {
			for attr := range r.attributes() {
				if r.attributeName(attr) == prop.name {
					out = append(out, attr.value)
				}
			}
		}

		return out
	}

	index := -1

	if prop.typ.Kind() == reflect.Slice {
		if tail == "" {
			return out
		}

		key, tail = source.SplitPointer(tail)

		var err error

		index, err = source.ArrayIndex(key)
		if err != nil {
			return out
		}
	}

	for child := range r.Children(prop.name) {
		if index >= 0 && child.node().ordinal != index {
			continue
		}

		out = child.spans(tail, out)

		if index >= 0 {
			break
		}
	}

	return out
}

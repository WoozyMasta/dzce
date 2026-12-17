// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package xmlindex

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"reflect"
	"slices"
	"strings"

	"github.com/woozymasta/dzce/diagnostic"
	"github.com/woozymasta/dzce/internal/source"
	"github.com/woozymasta/dzce/model"
)

// xmlScalar marks a known text field during strict scanning.
// Unlike an unknown subtree, it still needs checks for attributes and nested tags.
var xmlScalar = &Shape{}

// xmlEmptyNumber marks a numeric element until the decoder sees character data.
var xmlEmptyNumber = &Shape{}

// Shape describes the local names decoded at one level of a CE document.
type Shape struct {
	root       string              // root records the expected document element.
	typ        reflect.Type        // typ identifies the model for typed attribute conversion.
	children   map[string]*Shape   // children maps element names to their nested fields.
	attributes map[string]bool     // attributes maps attribute names to whether they are numeric.
	single     map[string]bool     // single maps non-list child names to whether they are numeric.
	tokens     map[string]string   // tokens maps native names (attributes start with @) to escaped JSON keys.
	properties map[string]property // properties maps JSON Pointer tokens to XML fields.
	required   []string            // required lists the attributes checked by existing CE rules.
}

// xmlSiblings reuses a name index at each depth.
// Parent indices distinguish neighboring records without a new allocation for each one.
type xmlSiblings []map[string]xmlOccurrence

// xmlOccurrence counts siblings of one name under the current parent.
type xmlOccurrence struct {
	parent int // parent changes when the scanner enters the next record.
	count  int // count is the next zero-based sibling index.
}

// take assigns the same index as the decoded slice without rescanning siblings.
func (seen *xmlSiblings) take(depth, parent int, name string) int {
	for len(*seen) <= depth {
		*seen = append(*seen, nil)
	}

	if (*seen)[depth] == nil {
		(*seen)[depth] = make(map[string]xmlOccurrence)
	}

	names := (*seen)[depth]
	last := names[name]

	if last.parent != parent {
		last = xmlOccurrence{parent: parent}
	}

	last.count++
	names[name] = last

	return last.count - 1
}

// scan checks the entire token stream, including content after the root.
func (s *Index) scan(path string, shape *Shape) ([]diagnostic.Finding, error) {
	decoder := xml.NewDecoder(bytes.NewReader(s.Data))
	s.nodes = make([]node, 0, min(bytes.Count(s.Data, []byte("<")), len(s.Data)/32))
	seen := make(map[xml.Name]struct{})

	var (
		stack       []int
		siblings    xmlSiblings
		diagnostics []diagnostic.Finding
		root        string
	)

	for {
		s.token.Start = int(decoder.InputOffset())
		token, err := decoder.Token()
		s.token.End = int(decoder.InputOffset())

		if errors.Is(err, io.EOF) {
			break
		}

		if err != nil {
			return diagnostics, err
		}

		switch element := token.(type) {
		case xml.StartElement:
			before := len(diagnostics)
			name := element.Name.Local

			var fields *Shape

			parentIndex, ordinal := -1, 0

			if len(stack) > 0 {
				parentIndex = stack[len(stack)-1]
			}

			if len(stack) == 0 {
				if root != "" {
					return diagnostics, model.ErrXMLMultipleRootElements
				}

				root = name

				fields = shape
			} else if parent := s.nodes[parentIndex].model; parent != nil {
				var known bool

				fields, known = parent.children[name]
				if known {
					numeric, single := parent.single[name]
					if !single || s.strictXML {
						ordinal = siblings.take(len(stack), parentIndex, name)
					}

					if s.strictXML {
						if single && ordinal > 0 {
							diagnostics = append(
								diagnostics,
								diagnostic.New(diagnostic.ValidateDuplicateXMLElement, path,
									fmt.Sprintf("repeated element <%s> for a single field", name),
								),
							)
						}

						if numeric {
							fields = xmlEmptyNumber
						} else if fields == nil {
							fields = xmlScalar
						}
					}
				} else if expected := xmlCaseMismatch(parent.children, name); expected != "" {
					diagnostics = append(diagnostics, diagnostic.New(
						diagnostic.ValidateXMLNameCase, path,
						fmt.Sprintf("element <%s> is ignored, use <%s>", name, expected),
					))
				} else if s.strictXML {
					diagnostics = append(
						diagnostics,
						diagnostic.New(
							diagnostic.ValidateUnknownXMLElement, path,
							fmt.Sprintf("unknown element <%s>", name),
						),
					)
				}
			}

			ref := Element{source: s, index: len(s.nodes)}
			s.nodes = append(s.nodes, node{
				model:   fields,
				open:    s.token,
				parent:  parentIndex,
				ordinal: ordinal,
			})

			if len(diagnostics) > before {
				s.locate(diagnostics[before:], ref.name())
			}

			// Unknown subtrees still need XML syntax checks, but no CE field checks.
			stack = append(stack, ref.index)

			if len(element.Attr) > 1 {
				clear(seen)

				for i, attr := range element.Attr {
					if _, exists := seen[attr.Name]; exists {
						s.token = ref.attributeAt(i).name

						return diagnostics, fmt.Errorf(
							"<%s> has duplicate attribute @%s",
							name, attr.Name.Local,
						)
					}

					seen[attr.Name] = struct{}{}
				}
			}

			if fields != nil {
				attributes := fields.checkAttributes(path, element, ref)

				diagnostics = append(diagnostics, attributes...)
			}

		case xml.EndElement:
			ref := Element{source: s, index: stack[len(stack)-1]}
			node := ref.node()

			switch node.model {
			case xmlEmptyNumber:
				diagnostics = append(diagnostics, diagnostic.New(
					diagnostic.ValidateEmptyXMLNumber, path,
					fmt.Sprintf("empty numeric element <%s>", ref.local(ref.name())),
				))
				s.locate(diagnostics[len(diagnostics)-1:], node.open)

				node.model = nil

			case xmlScalar:
				node.model = nil
			}

			node.next = len(s.nodes)
			node.End = s.token.End
			stack = stack[:len(stack)-1]

		case xml.Comment, xml.ProcInst, xml.Directive:
			if s.keepMarkup {
				s.markup = append(s.markup, s.token)
			}

		case xml.CharData:
			if s.keepMarkup && bytes.HasPrefix(
				s.Data[s.token.Start:s.token.End],
				[]byte("<![CDATA["),
			) {
				s.markup = append(s.markup, s.token)
			}

			// A leading UTF-8 BOM belongs to the file, not to the root element.
			if s.token.Start == 0 && bytes.HasPrefix(s.Data, []byte("\uFEFF")) {
				element = bytes.TrimPrefix(element, []byte("\uFEFF"))
			}

			if s.strictXML {
				// Nonempty whitespace already produces a typed conversion error.
				if len(stack) != 0 && len(element) != 0 {
					if n := &s.nodes[stack[len(stack)-1]]; n.model == xmlEmptyNumber {
						n.model = xmlScalar
					}
				}

				element = bytes.Trim(element, " \t\r\n")
			} else {
				element = bytes.TrimSpace(element)
			}

			if len(element) == 0 {
				continue
			}

			if len(stack) == 0 {
				return diagnostics, model.ErrXMLTextOutsideRoot
			}

			ref := Element{source: s, index: stack[len(stack)-1]}

			node := ref.node()
			if s.strictXML && node.model != nil && node.model != xmlScalar {
				span := s.xmlTextSpan(s.token)
				raw := s.Data[span.Start:span.End]
				trimmed := bytes.Trim(raw, " \t\r\n")
				span.Start += bytes.Index(raw, trimmed)
				span.End = span.Start + len(trimmed)

				diagnostics = append(diagnostics, diagnostic.New(
					diagnostic.ValidateUnexpectedXMLText, path,
					fmt.Sprintf("unexpected text in <%s>", ref.local(ref.name())),
				))
				s.locate(diagnostics[len(diagnostics)-1:], span)
			}

			if node.text.End == 0 {
				node.text = s.token
			} else {
				node.text.End = -1
			}
		}
	}

	if root == "" {
		return diagnostics, model.ErrXMLRootCount
	}

	if shape == nil {
		diagnostics = append(diagnostics, diagnostic.New(
			diagnostic.ParseUnknownRoot, path,
			fmt.Sprintf("unsupported XML root <%s>", root),
		))
		s.locate(diagnostics[len(diagnostics)-1:], s.Root().node().open)
	}

	return diagnostics, nil
}

// describeXML follows the direct element and attribute tags used by CE models.
func describeXML(t reflect.Type, known map[reflect.Type]*Shape) *Shape {
	for t.Kind() == reflect.Pointer || t.Kind() == reflect.Slice {
		t = t.Elem()
	}

	if t.Kind() != reflect.Struct {
		return nil
	}

	if fields := known[t]; fields != nil {
		return fields
	}

	fields := &Shape{
		typ:        t,
		children:   make(map[string]*Shape),
		attributes: make(map[string]bool),
		single:     make(map[string]bool),
		properties: make(map[string]property),
		tokens:     make(map[string]string),
		required:   requiredXMLAttributes(t),
	}
	// Spawnable items can recursively contain cargo and attachments.
	known[t] = fields

	for field := range t.Fields() {
		name, options, _ := strings.Cut(field.Tag.Get("xml"), ",")
		if name == "" || name == "-" || field.Name == "XMLName" {
			continue
		}

		attr := strings.HasPrefix(options, "attr")

		if key, _, _ := strings.Cut(field.Tag.Get("json"), ","); key != "" && key != "-" {
			// Encode once so pointer resolution can compare tokens without unescaping.
			native := name
			if attr {
				native = "@" + name
			}

			fields.tokens[native] = source.PointerToken(key)
			fields.properties[source.PointerToken(key)] = property{
				name: name,
				attr: attr,
				typ:  field.Type,
			}
		}

		typ := field.Type
		if typ.Kind() == reflect.Pointer {
			typ = typ.Elem()
		}

		numeric := typ.Kind() >= reflect.Int && typ.Kind() <= reflect.Float64
		if attr {
			fields.attributes[name] = numeric
		} else {
			if typ.Kind() != reflect.Slice {
				fields.single[name] = numeric
			}

			fields.children[name] = describeXML(field.Type, known)
		}
	}

	return fields
}

// requiredXMLAttributes selects identifiers by model, since elements such as
// group, child and file have different contracts depending on their parent.
func requiredXMLAttributes(t reflect.Type) []string {
	switch t {
	case reflect.TypeFor[model.TypeDef](),
		reflect.TypeFor[model.SpawnableTypeDef](),
		reflect.TypeFor[model.SpawnableItem](),
		reflect.TypeFor[model.RandomPreset](),
		reflect.TypeFor[model.EventDef](),
		reflect.TypeFor[model.EventSpawnEntry](),
		reflect.TypeFor[model.EventGroup](),
		reflect.TypeFor[model.PlayerSpawnGroup](),
		reflect.TypeFor[model.EconomyCoreRootClass](),
		reflect.TypeFor[model.NamedRef](),
		reflect.TypeFor[model.LimitsUserBinding]():
		return []string{"name"}

	case reflect.TypeFor[model.EventChild](),
		reflect.TypeFor[model.EventGroupChild]():
		return []string{"type"}

	case reflect.TypeFor[model.MapGroupInclude]():
		return []string{"file"}

	case reflect.TypeFor[model.GlobalVar]():
		return []string{"name", "type", "value"}

	case reflect.TypeFor[model.EconomyCoreDefault]():
		return []string{"name", "value"}

	case reflect.TypeFor[model.EconomyCoreCEFile]():
		return []string{"name", "type"}

	default:
		return nil
	}
}

// xmlCaseMismatch suggests the expected spelling for an unmatched name.
func xmlCaseMismatch[V any](names map[string]V, name string) string {
	for expected := range names {
		if strings.EqualFold(name, expected) {
			return expected
		}
	}

	return ""
}

// checkAttributes matches local names exactly as encoding/xml does for unqualified tags.
func (fields *Shape) checkAttributes(
	path string,
	element xml.StartElement,
	ref Element,
) []diagnostic.Finding {
	var diagnostics []diagnostic.Finding

	for i, attr := range element.Attr {
		if attr.Name.Space == "xmlns" || attr.Name.Space == "" && attr.Name.Local == "xmlns" {
			continue
		}

		if numeric, known := fields.attributes[attr.Name.Local]; known {
			if ref.source.strictXML && numeric && attr.Value == "" &&
				!slices.Contains(fields.required, attr.Name.Local) {
				diagnostics = append(diagnostics, diagnostic.New(
					diagnostic.ValidateEmptyXMLNumber, path,
					fmt.Sprintf(
						"<%s> has empty numeric attribute @%s",
						element.Name.Local, attr.Name.Local,
					),
				))
				ref.source.locate(diagnostics[len(diagnostics)-1:], ref.attributeAt(i).name)
			}

			continue
		}

		expected := xmlCaseMismatch(fields.attributes, attr.Name.Local)
		if expected == "" {
			if ref.source.strictXML {
				diagnostics = append(diagnostics, diagnostic.New(
					diagnostic.ValidateUnknownXMLAttribute, path,
					fmt.Sprintf(
						"<%s> ignores unknown attribute @%s",
						element.Name.Local, attr.Name.Local,
					),
				))
				ref.source.locate(diagnostics[len(diagnostics)-1:], ref.attributeAt(i).name)
			}

			continue
		}

		// A missing required attribute already has its own diagnostic.
		if slices.Contains(fields.required, expected) {
			if _, found := xmlAttribute(element.Attr, expected); !found {
				continue
			}
		}

		diagnostics = append(diagnostics, diagnostic.New(
			diagnostic.ValidateXMLNameCase, path,
			fmt.Sprintf(
				"<%s> ignores @%s, use @%s",
				element.Name.Local, attr.Name.Local, expected,
			),
		))
		ref.source.locate(diagnostics[len(diagnostics)-1:], ref.attributeAt(i).name)
	}

	for _, required := range fields.required {
		value, found := xmlAttribute(element.Attr, required)
		if !found {
			diagnostics = append(diagnostics, ref.Diagnostic(
				"@"+required,
				diagnostic.ValidateMissingRequiredAttr, path,
				fmt.Sprintf(
					"<%s> is missing required attribute @%s",
					element.Name.Local, required,
				),
			))
		} else if strings.TrimSpace(value) == "" {
			diagnostics = append(diagnostics, ref.Diagnostic(
				"@"+required,
				diagnostic.ValidateEmptyRequiredAttr, path,
				fmt.Sprintf(
					"<%s> has empty required attribute @%s",
					element.Name.Local, required,
				),
			))
		}
	}

	return diagnostics
}

// xmlAttribute returns the last matching local name, excluding namespace declarations.
func xmlAttribute(attrs []xml.Attr, name string) (string, bool) {
	for _, attr := range slices.Backward(attrs) {
		if attr.Name.Local == name && attr.Name.Space != "xmlns" {
			return attr.Value, true
		}
	}

	return "", false
}

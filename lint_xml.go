// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"reflect"
	"slices"
	"strings"
	"sync"

	"github.com/woozymasta/lintkit/lint"
)

// xmlRoots caches immutable field trees by the registered root model type.
var xmlRoots sync.Map

// xmlScalar marks a known text field during strict scanning.
// Unlike an unknown subtree, it still needs checks for attributes and nested tags.
var xmlScalar = &xmlElement{}

// xmlEmptyNumber marks a numeric element until the decoder sees character data.
var xmlEmptyNumber = &xmlElement{}

// xmlModel supplies the element tree for a registered XML codec.
type xmlModel interface {
	xmlRoot() *xmlElement
}

// xmlElement describes the local names decoded at one level of a CE document.
type xmlElement struct {
	typ        reflect.Type           // typ identifies the model for typed attribute conversion.
	children   map[string]*xmlElement // children maps element names to their nested fields.
	attributes map[string]bool        // attributes maps attribute names to whether they are numeric.
	single     map[string]bool        // single maps non-list child names to whether they are numeric.
	properties map[string]xmlProperty // properties maps JSON Pointer tokens to XML fields.
	required   []string               // required lists the attributes checked by existing CE rules.
}

// xmlSiblings reuses a name index at each depth.
// Parent indices distinguish neighboring records without a new allocation for each one.
type xmlSiblings []map[string]int

// repeated records a singular field and reports whether its parent already supplied it.
func (seen *xmlSiblings) repeated(depth, parent int, name string) bool {
	for len(*seen) <= depth {
		*seen = append(*seen, nil)
	}

	if (*seen)[depth] == nil {
		(*seen)[depth] = make(map[string]int)
	}

	names := (*seen)[depth]
	last, exists := names[name]
	names[name] = parent

	return exists && last == parent
}

// checkXMLDocument checks the entire token stream, including content after the root.
func (s *validationSource) checkXMLDocument(path string, model xmlModel) ([]lint.Diagnostic, error) {
	decoder := xml.NewDecoder(bytes.NewReader(s.data))
	s.nodes = make([]xmlNode, 0, min(bytes.Count(s.data, []byte("<")), len(s.data)/32))
	seen := make(map[xml.Name]struct{})

	var (
		stack       []int
		siblings    xmlSiblings
		diagnostics []lint.Diagnostic
		root        string
	)

	for {
		s.token.start = int(decoder.InputOffset())
		token, err := decoder.Token()
		s.token.end = int(decoder.InputOffset())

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

			var fields *xmlElement

			if len(stack) == 0 {
				if root != "" {
					return diagnostics, ErrXMLMultipleRootElements
				}

				root = name

				if model != nil {
					fields = model.xmlRoot()
				}
			} else if parent := s.nodes[stack[len(stack)-1]].model; parent != nil {
				var known bool

				fields, known = parent.children[name]
				if known {
					if s.strictXML {
						numeric, single := parent.single[name]
						if single && siblings.repeated(len(stack), stack[len(stack)-1], name) {
							diagnostics = append(diagnostics, newDiagnostic(
								CodeValidateDuplicateXMLElement, path,
								fmt.Sprintf("repeated element <%s> for a single field", name),
							))
						}

						if numeric {
							fields = xmlEmptyNumber
						} else if fields == nil {
							fields = xmlScalar
						}
					}
				} else if expected := xmlCaseMismatch(parent.children, name); expected != "" {
					diagnostics = append(diagnostics, newDiagnostic(
						CodeValidateXMLNameCase, path,
						fmt.Sprintf("element <%s> is ignored, use <%s>", name, expected),
					))
				} else if s.strictXML {
					diagnostics = append(diagnostics, newDiagnostic(
						CodeValidateUnknownXMLElement, path, fmt.Sprintf("unknown element <%s>", name),
					))
				}
			}

			ref := xmlRef{source: s, index: len(s.nodes)}
			s.nodes = append(s.nodes, xmlNode{model: fields, open: s.token})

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

						return diagnostics, fmt.Errorf("<%s> has duplicate attribute @%s", name, attr.Name.Local)
					}

					seen[attr.Name] = struct{}{}
				}
			}

			if fields != nil {
				attributes := fields.checkAttributes(path, element, ref)

				diagnostics = append(diagnostics, attributes...)
			}

		case xml.EndElement:
			ref := xmlRef{source: s, index: stack[len(stack)-1]}
			node := ref.node()

			switch node.model {
			case xmlEmptyNumber:
				diagnostics = append(diagnostics, newDiagnostic(
					CodeValidateEmptyXMLNumber, path,
					fmt.Sprintf("empty numeric element <%s>", ref.local(ref.name())),
				))
				s.locate(diagnostics[len(diagnostics)-1:], node.open)

				node.model = nil

			case xmlScalar:
				node.model = nil
			}

			node.next = len(s.nodes)
			node.end = s.token.end
			stack = stack[:len(stack)-1]

		case xml.CharData:
			// A leading UTF-8 BOM belongs to the file, not to the root element.
			if s.token.start == 0 && bytes.HasPrefix(s.data, []byte("\uFEFF")) {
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
				return diagnostics, ErrXMLTextOutsideRoot
			}

			ref := xmlRef{source: s, index: stack[len(stack)-1]}

			node := ref.node()
			if s.strictXML && node.model != nil && node.model != xmlScalar {
				span := s.xmlTextSpan(s.token)
				raw := s.data[span.start:span.end]
				trimmed := bytes.Trim(raw, " \t\r\n")
				span.start += bytes.Index(raw, trimmed)
				span.end = span.start + len(trimmed)

				diagnostics = append(diagnostics, newDiagnostic(
					CodeValidateUnexpectedXMLText, path,
					fmt.Sprintf("unexpected text in <%s>", ref.local(ref.name())),
				))
				s.locate(diagnostics[len(diagnostics)-1:], span)
			}

			if node.text.end == 0 {
				node.text = s.token
			} else {
				node.text.end = -1
			}
		}
	}

	if root == "" {
		return diagnostics, ErrXMLRootCount
	}

	if model == nil {
		diagnostics = append(diagnostics, newDiagnostic(
			CodeParseUnknownRoot, path, fmt.Sprintf("unsupported XML root <%s>", root),
		))
		s.locate(diagnostics[len(diagnostics)-1:], s.xmlRoot().node().open)
	}

	return diagnostics, nil
}

// xmlRoot derives names from the same model the codec decodes.
func (xmlFormat[T]) xmlRoot() *xmlElement {
	t := reflect.TypeFor[T]()
	if cached, ok := xmlRoots.Load(t); ok {
		return cached.(*xmlElement)
	}

	root := describeXML(t, make(map[reflect.Type]*xmlElement))
	xmlRoots.Store(t, root)

	return root
}

// describeXML follows the direct element and attribute tags used by CE models.
func describeXML(t reflect.Type, known map[reflect.Type]*xmlElement) *xmlElement {
	for t.Kind() == reflect.Pointer || t.Kind() == reflect.Slice {
		t = t.Elem()
	}

	if t.Kind() != reflect.Struct {
		return nil
	}

	if fields := known[t]; fields != nil {
		return fields
	}

	fields := &xmlElement{
		typ:        t,
		children:   make(map[string]*xmlElement),
		attributes: make(map[string]bool),
		single:     make(map[string]bool),
		properties: make(map[string]xmlProperty),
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
			fields.properties[xmlPointerToken(key)] = xmlProperty{name: name, attr: attr, typ: field.Type}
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
	case reflect.TypeFor[TypeDef](), reflect.TypeFor[SpawnableTypeDef](),
		reflect.TypeFor[SpawnableItem](), reflect.TypeFor[RandomPreset](),
		reflect.TypeFor[EventDef](), reflect.TypeFor[EventSpawnEntry](), reflect.TypeFor[EventGroup](),
		reflect.TypeFor[PlayerSpawnGroup](), reflect.TypeFor[EconomyCoreRootClass](),
		reflect.TypeFor[NamedRef](), reflect.TypeFor[LimitsUserBinding]():
		return []string{"name"}

	case reflect.TypeFor[EventChild](), reflect.TypeFor[EventGroupChild]():
		return []string{"type"}

	case reflect.TypeFor[MapGroupInclude]():
		return []string{"file"}

	case reflect.TypeFor[GlobalVar]():
		return []string{"name", "type", "value"}

	case reflect.TypeFor[EconomyCoreDefault]():
		return []string{"name", "value"}

	case reflect.TypeFor[EconomyCoreCEFile]():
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
func (fields *xmlElement) checkAttributes(path string, element xml.StartElement, ref xmlRef) []lint.Diagnostic {
	var diagnostics []lint.Diagnostic

	for i, attr := range element.Attr {
		if attr.Name.Space == "xmlns" || attr.Name.Space == "" && attr.Name.Local == "xmlns" {
			continue
		}

		if numeric, known := fields.attributes[attr.Name.Local]; known {
			if ref.source.strictXML && numeric && attr.Value == "" &&
				!slices.Contains(fields.required, attr.Name.Local) {
				diagnostics = append(diagnostics, newDiagnostic(
					CodeValidateEmptyXMLNumber, path,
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
				diagnostics = append(diagnostics, newDiagnostic(
					CodeValidateUnknownXMLAttribute, path,
					fmt.Sprintf("<%s> ignores unknown attribute @%s", element.Name.Local, attr.Name.Local),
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

		diagnostics = append(diagnostics, newDiagnostic(
			CodeValidateXMLNameCase, path,
			fmt.Sprintf("<%s> ignores @%s, use @%s", element.Name.Local, attr.Name.Local, expected),
		))
		ref.source.locate(diagnostics[len(diagnostics)-1:], ref.attributeAt(i).name)
	}

	for _, required := range fields.required {
		value, found := xmlAttribute(element.Attr, required)
		if !found {
			diagnostics = append(diagnostics, ref.diagnostic("",
				CodeValidateMissingRequiredAttr, path,
				fmt.Sprintf("<%s> is missing required attribute @%s", element.Name.Local, required),
			))
		} else if strings.TrimSpace(value) == "" {
			diagnostics = append(diagnostics, ref.diagnostic("@"+required,
				CodeValidateEmptyRequiredAttr, path,
				fmt.Sprintf("<%s> has empty required attribute @%s", element.Name.Local, required),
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

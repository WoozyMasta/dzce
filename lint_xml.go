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

// xmlModel supplies the element tree for a registered XML codec.
type xmlModel interface {
	xmlRoot() *xmlElement
}

// xmlElement describes the local names decoded at one level of a CE document.
type xmlElement struct {
	children   map[string]*xmlElement // children maps element names to their nested fields.
	attributes map[string]struct{}    // attributes contains exact XML attribute names.
	required   []string               // required lists the attributes checked by existing CE rules.
}

// checkXMLDocument checks the entire token stream, including content after the root.
func (s *validationSource) checkXMLDocument(path string, model xmlModel) ([]lint.Diagnostic, error) {
	decoder := xml.NewDecoder(bytes.NewReader(s.data))
	s.rows = make(map[string][]sourceSpan)
	seen := make(map[xml.Name]struct{})

	var (
		stack       []*xmlElement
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
				s.root = s.token

				if model != nil {
					fields = model.xmlRoot()
				}
			} else if parent := stack[len(stack)-1]; parent != nil {
				fields = parent.children[name]
				if fields != nil && (len(stack) == 1 ||
					len(stack) == 2 && root == "economycore" && (name == "rootclass" || name == "default")) {
					s.rows[name] = append(s.rows[name], s.token)
				}

				if expected := xmlCaseMismatch(parent.children, name); expected != "" {
					diagnostics = append(diagnostics, newDiagnostic(
						CodeValidateXMLNameCase, path,
						fmt.Sprintf("element <%s> is ignored, use <%s>", name, expected),
					))
				}
			}

			s.locate(diagnostics[before:], s.token)

			// Unknown subtrees still need XML syntax checks, but no CE field checks.
			stack = append(stack, fields)

			clear(seen)

			for _, attr := range element.Attr {
				if _, exists := seen[attr.Name]; exists {
					return diagnostics, fmt.Errorf("<%s> has duplicate attribute @%s", name, attr.Name.Local)
				}

				seen[attr.Name] = struct{}{}
			}

			if fields != nil {
				attributes := fields.checkAttributes(path, element)
				s.locate(attributes, s.token)

				diagnostics = append(diagnostics, attributes...)
			}

		case xml.EndElement:
			stack = stack[:len(stack)-1]

		case xml.CharData:
			if len(stack) == 0 && len(bytes.TrimSpace(element)) != 0 {
				return diagnostics, ErrXMLTextOutsideRoot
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
		s.locate(diagnostics[len(diagnostics)-1:], s.root)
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
		children:   make(map[string]*xmlElement),
		attributes: make(map[string]struct{}),
		required:   requiredXMLAttributes(t),
	}
	// Spawnable items can recursively contain cargo and attachments.
	known[t] = fields

	for i := range t.NumField() {
		field := t.Field(i)

		name, options, _ := strings.Cut(field.Tag.Get("xml"), ",")
		if name == "" || name == "-" || field.Name == "XMLName" {
			continue
		}

		if strings.HasPrefix(options, "attr") {
			fields.attributes[name] = struct{}{}
		} else {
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

// xmlCaseMismatch suggests a known spelling only when the exact name is absent.
func xmlCaseMismatch[V any](names map[string]V, name string) string {
	if _, ok := names[name]; ok {
		return ""
	}

	for expected := range names {
		if strings.EqualFold(name, expected) {
			return expected
		}
	}

	return ""
}

// checkAttributes matches local names exactly as encoding/xml does for unqualified tags.
func (fields *xmlElement) checkAttributes(path string, element xml.StartElement) []lint.Diagnostic {
	var diagnostics []lint.Diagnostic

	for _, attr := range element.Attr {
		if attr.Name.Space == "xmlns" {
			continue
		}

		expected := xmlCaseMismatch(fields.attributes, attr.Name.Local)
		if expected == "" {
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
	}

	for _, required := range fields.required {
		value, found := xmlAttribute(element.Attr, required)
		if !found {
			diagnostics = append(diagnostics, newDiagnostic(
				CodeValidateMissingRequiredAttr, path,
				fmt.Sprintf("<%s> is missing required attribute @%s", element.Name.Local, required),
			))
		} else if strings.TrimSpace(value) == "" {
			diagnostics = append(diagnostics, newDiagnostic(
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

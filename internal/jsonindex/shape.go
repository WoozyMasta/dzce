// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package jsonindex

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"sync"
)

// shapes caches complete native models independently of constraint validation.
var shapes sync.Map

// Shape stores the model branches selected by a schema index.
type Shape struct {
	item   *Shape     // item describes a slice element, including nested coordinate rows.
	fields []property // fields bind JSON names to direct Go struct fields.
}

// property caches tag and field selection for every occurrence of a model.
type property struct {
	child *Shape // child describes the property's value.
	name  string // name is the canonical JSON property name.
	index int    // index is the field position on the containing struct.
}

// Describe returns the immutable shape shared by editing and strict validation.
func Describe(t reflect.Type) *Shape {
	if seen, ok := shapes.Load(t); ok {
		return seen.(*Shape)
	}

	actual, _ := shapes.LoadOrStore(t, Bind(t, "$", nil))

	return actual.(*Shape)
}

// Bind resolves the concrete CE model once per embedded schema.
// The field index bounds traversal even if the Go model contains recursive types.
func Bind(t reflect.Type, pattern string, accept func(string) bool) *Shape {
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}

	// Raw payloads such as CustomSpawn accept any JSON, including null.
	if t == reflect.TypeFor[json.RawMessage]() {
		return nil
	}

	p := &Shape{}

	switch t.Kind() {
	case reflect.Struct:
		for i := range t.NumField() {
			field := t.Field(i)
			name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
			child := pattern + "." + name

			if !field.IsExported() || name == "" || name == "-" || (accept != nil && !accept(child)) {
				continue
			}

			p.fields = append(p.fields, property{
				name:  name,
				index: i,
				child: Bind(field.Type, child, accept),
			})
		}

	case reflect.Slice:
		p.item = Bind(t.Elem(), pattern+"[]", accept)
	}

	return p
}

// Project uses typed decoder semantics for duplicate keys and case folding.
//
// Null coordinate rows become empty vectors.
// Absent optional properties are skipped,
// while explicitly empty time strings still participate in checks.
func (p *Shape) Project(v reflect.Value, path string, empty map[string]bool) any {
	v = reflect.Indirect(v)
	switch v.Kind() {
	case reflect.Struct:
		obj := make(map[string]any, len(p.fields))
		for _, prop := range p.fields {
			field := v.Field(prop.index)
			childPath := ""

			if empty != nil {
				childPath = path + "." + prop.name
			}

			if field.IsZero() &&
				(field.Kind() != reflect.String || empty == nil || !empty[strings.ToLower(childPath)]) {
				continue
			}

			obj[prop.name] = prop.child.Project(field, childPath, empty)
		}

		return obj

	case reflect.Slice:
		items := make([]any, v.Len())
		for i := range items {
			childPath := ""
			if empty != nil {
				childPath = fmt.Sprintf("%s[%d]", path, i)
			}

			items[i] = p.item.Project(v.Index(i), childPath, empty)
		}

		return items

	default:
		return v.Interface()
	}
}

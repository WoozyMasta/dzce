// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	"github.com/woozymasta/schemadoc/constraints"
)

// jsonProjection stores the model branches selected by a schema index.
type jsonProjection struct {
	item   *jsonProjection // item describes a slice element, including nested coordinate rows.
	fields []jsonProperty  // fields bind JSON names to direct Go struct fields.
}

// jsonProperty caches tag and field selection for every occurrence of a model.
type jsonProperty struct {
	child *jsonProjection // child describes the property's value.
	name  string          // name is the canonical JSON property name.
	index int             // index is the field position on the containing struct.
}

// bindJSON resolves the concrete CE model once per embedded schema.
// The field index bounds traversal even if the Go model contains recursive types.
func bindJSON(t reflect.Type, pattern string, fields map[string]constraints.Field) *jsonProjection {
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}

	// Raw payloads such as CustomSpawn accept any JSON, including null.
	if t == reflect.TypeFor[json.RawMessage]() {
		return nil
	}

	p := &jsonProjection{}

	switch t.Kind() {
	case reflect.Struct:
		for i := range t.NumField() {
			field := t.Field(i)
			name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
			child := pattern + "." + name

			if _, ok := fields[child]; !ok || !field.IsExported() {
				continue
			}

			p.fields = append(p.fields, jsonProperty{
				name:  name,
				index: i,
				child: bindJSON(field.Type, child, fields),
			})
		}

	case reflect.Slice:
		p.item = bindJSON(t.Elem(), pattern+"[]", fields)
	}

	return p
}

// project uses typed decoder semantics for duplicate keys and case folding.
//
// Null coordinate rows become empty vectors.
// Absent optional properties are skipped,
// while explicitly empty time strings still participate in checks.
func (p *jsonProjection) project(v reflect.Value, path string, empty map[string]bool) any {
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

			obj[prop.name] = prop.child.project(field, childPath, empty)
		}

		return obj

	case reflect.Slice:
		items := make([]any, v.Len())
		for i := range items {
			childPath := ""
			if empty != nil {
				childPath = fmt.Sprintf("%s[%d]", path, i)
			}

			items[i] = p.item.project(v.Index(i), childPath, empty)
		}

		return items

	default:
		return v.Interface()
	}
}

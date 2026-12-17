// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package xmlindex

import (
	"reflect"
	"strings"
	"sync"
)

// shapes shares immutable XML metadata by root type.
var shapes sync.Map

// Describe derives the property tree for a registered XML model.
func Describe(t reflect.Type) *Shape {
	if seen, ok := shapes.Load(t); ok {
		return seen.(*Shape)
	}

	shape := describeXML(t, make(map[reflect.Type]*Shape))
	if field, ok := t.FieldByName("XMLName"); ok {
		shape.root = field.Tag.Get("xml")
	}

	actual, _ := shapes.LoadOrStore(t, shape)

	return actual.(*Shape)
}

// Field resolves native spelling for a model pointer, including omitted fields.
func (shape *Shape) Field(pointer string) (name string, attr, ok bool) {
	if !strings.HasPrefix(pointer, "/") {
		return "", false, false
	}

	skip := false
	for token := range strings.SplitSeq(pointer[1:], "/") {
		if skip {
			skip = false

			continue
		}

		if shape == nil {
			return "", false, false
		}

		prop, ok := shape.properties[token]
		if !ok {
			return "", false, false
		}

		name, attr = prop.name, prop.attr
		skip = prop.typ.Kind() == reflect.Slice
		shape = shape.children[prop.name]
	}

	return name, attr, true
}

// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package editor

import (
	"strings"

	"github.com/woozymasta/dzce"
	"github.com/woozymasta/dzce/internal/xmlindex"
	"github.com/woozymasta/dzce/schemas"
)

// bindings maps schema paths to declarations and references in each file.
// Identical NamedRef fields can have different meanings in different parents.
var bindings = map[dzce.Kind]map[string]Binding{
	dzce.KindTypes: {
		"$.type[].name":            {Domain: "type", Definition: true},
		"$.type[].usage[].name":    {Domain: "usage"},
		"$.type[].value[].name":    {Domain: "value"},
		"$.type[].category[].name": {Domain: "category"},
		"$.type[].tag[].name":      {Domain: "tag"},
	},
	dzce.KindLimitsDefinition: {
		"$.usageflags.usage[].name":    {Domain: "usage", Definition: true},
		"$.valueflags.value[].name":    {Domain: "value", Definition: true},
		"$.categories.category[].name": {Domain: "category", Definition: true},
		"$.tags.tag[].name":            {Domain: "tag", Definition: true},
	},
	dzce.KindLimitsDefinitionUser: {
		"$.usageflags.user[].name":         {Domain: "usage", Definition: true},
		"$.valueflags.user[].name":         {Domain: "value", Definition: true},
		"$.usageflags.user[].usage[].name": {Domain: "usage"},
		"$.valueflags.user[].value[].name": {Domain: "value"},
	},
	dzce.KindEvents: {
		"$.event[].name":                  {Domain: "event", Definition: true},
		"$.event[].secondary":             {Domain: "event"},
		"$.event[].children.child[].type": {Domain: "type"},
	},
	dzce.KindEventSpawns: {
		"$.event[].name": {Domain: "event"},
	},
	dzce.KindGlobals: {
		"$.var[].name": {Domain: "global", Definition: true},
	},
	dzce.KindEconomyCore: {
		"$.ce[].file[].name": {Domain: "file"},
	},
	dzce.KindEnvironment: {
		"$.territories.file[].path":               {Domain: "file"},
		"$.territories.territory[].file[].path":   {Domain: "file"},
		"$.territories.territory[].file[].usable": {Domain: "territory"},
	},
	dzce.KindGameplay: {
		"$.WorldsData.objectSpawnersArr[]":         {Domain: "file"},
		"$.WorldsData.playerRestrictedAreaFiles[]": {Domain: "file"},
		"$.PlayerData.spawnGearPresetFiles[]":      {Domain: "file"},
	},
	dzce.KindRandomPresets: {
		"$.cargo[].name":       {Domain: "cargo", Definition: true},
		"$.attachments[].name": {Domain: "attachments", Definition: true},
	},
	dzce.KindSpawnableTypes: {
		"$.type[].name":       {Domain: "type"},
		"$.type[].tag[].name": {Domain: "tag"},
	},
}

// Field combines a schema property with its native spelling and CE meaning.
type Field struct {
	// XMLName is the local element or attribute name. Empty for native JSON.
	XMLName string `json:"xmlName,omitempty"`

	// Binding identifies named declarations and references when applicable.
	Binding Binding `json:"binding,omitzero"`

	schemas.Field // Field contains documentation, examples and exact constraints.

	// Attribute distinguishes XML attributes from child elements.
	Attribute bool `json:"attribute,omitempty"`
}

// Binding describes how a value participates in a CE namespace.
// A zero binding denotes an ordinary value.
type Binding struct {
	// Domain separates names such as types, events and usage flags.
	Domain string `json:"domain"`

	// Definition is true at a declaration and false at a reference.
	Definition bool `json:"definition"`
}

// LookupField describes a model field by JSON Pointer, even when omitted in a file.
func LookupField(k dzce.Kind, pointer string) (Field, bool) {
	c, ok := k.Format()
	if !ok || c.Schema == "" {
		return Field{}, false
	}

	row, err := schemas.Resolve(c.Schema, pointer)
	if err != nil {
		return Field{}, false
	}

	f := Field{Field: row, Binding: bindingFor(k, row.Path)}

	if c.Encoding == "xml" {
		var ok bool

		f.XMLName, f.Attribute, ok = xmlindex.Describe(c.Model).Field(pointer)

		if !ok {
			return Field{}, false
		}
	}

	return f, true
}

// bindingFor recognizes recursive item and preset references at any nesting depth.
func bindingFor(k dzce.Kind, path string) Binding {
	if k == dzce.KindRandomPresets || k == dzce.KindSpawnableTypes {
		switch {
		case strings.HasSuffix(path, ".item[].name"):
			return Binding{Domain: "type"}

		case strings.HasSuffix(path, ".cargo[].preset"):
			return Binding{Domain: "cargo"}

		case strings.HasSuffix(path, ".attachments[].preset"):
			return Binding{Domain: "attachments"}
		}
	}

	return bindings[k][path]
}

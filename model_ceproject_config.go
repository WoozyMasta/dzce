// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import "encoding/xml"

// CEProjectConfigFile is a CEProject workspace file (`mapname.xml`).
// It stores editor settings, area-flag layer metadata, and territory data.
type CEProjectConfigFile struct {
	// Selected identifies the active layer. CE Editor omits this element when no layer is selected.
	Selected *CEProjectSelected `json:"selected,omitempty" xml:"selected,omitempty"`

	// Global defines the map preview and the raster and world dimensions used by the project.
	Global *CEProjectGlobal `json:"global,omitempty" xml:"global,omitempty"`

	// Areas declares the usage and value labels available in the editor.
	// Each list determines its section width by rounding its length up to a power of two.
	// An empty list produces a zero-width section.
	Areas *CEProjectAreas `json:"areas,omitempty" xml:"areas,omitempty"`

	// Brush stores the editor's painting settings.
	Brush *CEProjectBrush `json:"brush,omitempty" xml:"brush,omitempty"`

	// Layers maps named source masks to usage/value masks and editor display properties.
	Layers *CEProjectLayers `json:"layers,omitempty" xml:"layers,omitempty"`

	// TerritoryTypeList groups the project's territories by export file.
	// Keep the project when exporting because territory XML omits editor metadata.
	TerritoryTypeList *CEProjectTerritoryTypeList `json:"territory-type-list,omitempty" xml:"territory-type-list,omitempty"`

	// XMLName identifies the CEProject document root.
	XMLName xml.Name `json:"-" xml:"zg-config"`
}

// CEProjectSelected stores the editor's current row selection.
type CEProjectSelected struct {
	// Row is the zero-based index of the selected layer in the editor's layer list.
	Row string `json:"row,omitempty" xml:"row,attr,omitempty"`
}

// CEProjectGlobal stores map preview metadata and project dimensions.
type CEProjectGlobal struct {
	// Background selects and tints the map image shown in the editor.
	Background *CEProjectBackground `json:"background,omitempty" xml:"background,omitempty"`

	// Layer gives the square raster's side in pixels. An empty size attribute selects 2048 pixels.
	Layer *CEProjectDimension `json:"layer,omitempty" xml:"layer,omitempty"`

	// World gives the terrain side in meters. An empty size attribute selects 15360 meters.
	World *CEProjectDimension `json:"world,omitempty" xml:"world,omitempty"`
}

// CEProjectBackground stores the editor map preview image and its tint.
type CEProjectBackground struct {
	// File is the map image path opened for the editor preview.
	File string `json:"file,omitempty" xml:"file,attr,omitempty"`

	// RGBA is the decimal ARGB overlay color. Alpha controls its opacity over the map image.
	RGBA string `json:"rgba,omitempty" xml:"rgba,attr,omitempty" jsonschema:"default=2"`
}

// CEProjectDimension stores a dimension value from a CEProject `size` attribute.
// The XML format represents it as text.
type CEProjectDimension struct {
	// Size is the side length in pixels for layer or meters for world.
	Size string `json:"size,omitempty" xml:"size,attr,omitempty"`
}

// CEProjectAreas stores the ordered flag labels displayed in the editor.
type CEProjectAreas struct {
	// Usages define labels for area usage bits.
	// The list order corresponds to bit positions in `layers/layer@usage_flags`.
	Usages *CEProjectAreaUsageList `json:"usages,omitempty" xml:"usages,omitempty"`

	// Values define labels for area value bits, commonly used for loot tiers.
	// The list order corresponds to bit positions in `layers/layer@value_flags`.
	Values *CEProjectAreaValueList `json:"values,omitempty" xml:"values,omitempty"`
}

// CEProjectAreaUsageList stores usage flag labels in bit-position order.
type CEProjectAreaUsageList struct {
	// Items are the names shown by CEProject for usage flags.
	Items []NamedRef `json:"usage,omitempty" xml:"usage,omitempty"`
}

// CEProjectAreaValueList stores value flag labels in bit-position order.
type CEProjectAreaValueList struct {
	// Items are the names shown by CEProject for value flags.
	Items []NamedRef `json:"value,omitempty" xml:"value,omitempty"`
}

// CEProjectBrush stores the editor's current painting tool settings.
type CEProjectBrush struct {
	// Color is the packed fill color used to preview the brush.
	Color string `json:"color,omitempty" xml:"color,attr,omitempty" jsonschema:"default=3"`

	// Outline controls whether the brush preview draws an outline.
	Outline string `json:"outline,omitempty" xml:"outline,attr,omitempty" jsonschema:"default=0"`

	// OutlineColor is the packed color used for the brush preview outline.
	OutlineColor string `json:"outline_color,omitempty" xml:"outline_color,attr,omitempty" jsonschema:"default=2"`

	// OutlineWidth is the brush preview outline width.
	OutlineWidth string `json:"outline_width,omitempty" xml:"outline_width,attr,omitempty" jsonschema:"default=1"`

	// Size is the brush diameter in raster pixels. The editor rounds half the diameter down for the radius.
	Size string `json:"size,omitempty" xml:"size,attr,omitempty" jsonschema:"default=32"`
}

// CEProjectLayers stores named source-mask layers used to paint area flags.
type CEProjectLayers struct {
	// Layers associate source mask files with area-flag bitmasks.
	Layers []CEProjectLayer `json:"layer,omitempty" xml:"layer,omitempty"`
}

// CEProjectLayer describes one source mask and how its painted cells contribute to the compiled area-flags map.
type CEProjectLayer struct {
	// UsageFlags is the signed 32-bit decimal bitmask of usage flags written by this layer.
	UsageFlags string `json:"usage_flags,omitempty" xml:"usage_flags,attr,omitempty"`

	// ValueFlags is the signed 32-bit decimal bitmask of value flags written by this layer.
	ValueFlags string `json:"value_flags,omitempty" xml:"value_flags,attr,omitempty"`

	// Color is the packed color used to display this layer in the editor.
	Color string `json:"color,omitempty" xml:"color,attr,omitempty" jsonschema:"default=4294967295"`

	// Visible shows the layer when positive. Hidden layers still contribute to the compiled map.
	Visible string `json:"visible,omitempty" xml:"visible,attr,omitempty" jsonschema:"default=0"`

	// Name identifies the layer and its TGA file in the project's layers directory.
	Name string `json:"name,omitempty" xml:"name,attr,omitempty"`
}

// CEProjectTerritoryTypeList stores territory definitions embedded in the editor project.
// These definitions are separate from the area-flags raster.
type CEProjectTerritoryTypeList struct {
	// Types group territories by the name of their territory XML file.
	Types []CEProjectTerritoryType `json:"territory-type,omitempty" xml:"territory-type,omitempty"`
}

// CEProjectTerritoryType groups territories under the type name
// used for a separate territory definition file.
type CEProjectTerritoryType struct {
	// Name is the territory type identifier and commonly matches the output file name, such as
	// `sheep_goat_territories`.
	Name string `json:"name,omitempty" xml:"name,attr,omitempty"`

	// Territories are the named regions and their spawn zones for this type.
	Territories []CEProjectTerritory `json:"territory,omitempty" xml:"territory,omitempty"`
}

// CEProjectTerritory stores one named territory and its editor display state.
type CEProjectTerritory struct {
	// Name labels the territory in the editor. The exported territory XML omits this label.
	Name string `json:"name,omitempty" xml:"name,attr,omitempty"`

	// Visible controls whether the editor displays this territory.
	Visible string `json:"visible,omitempty" xml:"visible,attr,omitempty"`

	// Color is the packed display color used for the territory.
	Color string `json:"color,omitempty" xml:"color,attr,omitempty"`

	// Zones define the named spawn areas and their static/dynamic population limits.
	Zones []CEProjectTerritoryZone `json:"zone,omitempty" xml:"zone,omitempty"`
}

// CEProjectTerritoryZone stores one circular spawn area in a territory.
type CEProjectTerritoryZone struct {
	// Name identifies the zone's role within the territory. Several zones can share a role.
	Name string `json:"name,omitempty" xml:"name,attr,omitempty"`

	// SMin is the minimum number of static members maintained in this zone.
	SMin string `json:"smin,omitempty" xml:"smin,attr,omitempty"`

	// SMax is the maximum number of static members allowed in this zone.
	SMax string `json:"smax,omitempty" xml:"smax,attr,omitempty"`

	// DMin is the minimum number of dynamic members maintained in this zone.
	DMin string `json:"dmin,omitempty" xml:"dmin,attr,omitempty"`

	// DMax is the maximum number of dynamic members allowed in this zone.
	DMax string `json:"dmax,omitempty" xml:"dmax,attr,omitempty"`

	// X is the zone center's world X coordinate in meters.
	X string `json:"x,omitempty" xml:"x,attr,omitempty"`

	// Z is the zone center's world Z coordinate in meters, increasing toward the top of the raster.
	Z string `json:"z,omitempty" xml:"z,attr,omitempty"`

	// R is the zone radius in meters.
	R string `json:"r,omitempty" xml:"r,attr,omitempty"`

	// D sets the zone's stacking order in CE Editor.
	// Higher values bring the zone forward and brighten its outline.
	// The editor clamps the value to 2–255 on load and omits it from exported territory XML.
	D string `json:"d,omitempty" xml:"d,attr,omitempty"`
}

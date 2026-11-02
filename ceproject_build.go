// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"bytes"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// BuildCEProjectConfigFromAreaFlags builds a project without reading or writing files.
// With limits, it retains both ordered dictionaries and creates one layer per active bit.
// With nil limits, it generates a name and a layer for every bit plane, including empty ones.
func BuildCEProjectConfigFromAreaFlags(
	file *AreaFlagsMapFile,
	limits *LimitsDefinitionFile,
) (*CEProjectConfigFile, error) {
	if err := file.Validate(); err != nil {
		return nil, err
	}

	valueBits, err := file.ValueBits()
	if err != nil {
		return nil, err
	}

	header := file.Header
	if header.UsageBits > 32 || valueBits > 32 {
		return nil, fmt.Errorf("unsupported area flag depths %d/%d", header.UsageBits, valueBits)
	}

	areas := &CEProjectAreas{
		Usages: &CEProjectAreaUsageList{},
		Values: &CEProjectAreaValueList{},
	}

	if limits == nil {
		areas.Usages.Items = syntheticFlagNames("usage", header.UsageBits)
		areas.Values.Items = syntheticFlagNames("value", valueBits)
	} else {
		if limits.UsageFlags != nil {
			areas.Usages.Items = slices.Clone(limits.UsageFlags.Usages)
		}

		if limits.ValueFlags != nil {
			areas.Values.Items = slices.Clone(limits.ValueFlags.Values)
		}
	}

	config := &CEProjectConfigFile{
		Global: &CEProjectGlobal{
			Background: &CEProjectBackground{
				File: "map.png",
				RGBA: "16777215",
			},
			Layer: &CEProjectDimension{Size: strconv.FormatUint(uint64(header.LayerWidth), 10)},
			World: &CEProjectDimension{Size: strconv.FormatUint(uint64(header.WorldWidth), 10)},
		},
		Areas: areas,
		Layers: &CEProjectLayers{
			Layers: make([]CEProjectLayer, 0, len(file.Layers)),
		},
		TerritoryTypeList: &CEProjectTerritoryTypeList{},
	}

	if err := validateProjectTemplate(config, header, valueBits); err != nil {
		return nil, err
	}

	includeEmpty := limits == nil
	layers := config.Layers
	usages := file.Layers[:header.UsageBits]
	values := file.Layers[header.UsageBits:]

	if err := layers.addFlagPlanes(
		usages, areas.Usages.Items, "usage", includeEmpty,
	); err != nil {
		return nil, err
	}

	if err := layers.addFlagPlanes(
		values, areas.Values.Items, "value", includeEmpty,
	); err != nil {
		return nil, err
	}

	if len(config.Layers.Layers) != 0 {
		config.Selected = &CEProjectSelected{Row: "0"}
	}

	return config, nil
}

// addFlagPlanes uses the index within the section even when earlier planes are empty.
func (layers *CEProjectLayers) addFlagPlanes(
	planes []AreaFlagsLayer,
	names []NamedRef,
	section string,
	includeEmpty bool,
) error {
	for bit, plane := range planes {
		if bit < len(names) && !validProjectLayerName(names[bit].Name) {
			return fmt.Errorf("invalid %s name %q at bit %d", section, names[bit].Name, bit)
		}

		if !includeEmpty && bytes.Count(plane.Bits, []byte{0}) == len(plane.Bits) {
			continue
		}

		// A rounded section can contain more bit planes than dictionary entries.
		if bit >= len(names) {
			return fmt.Errorf("active %s bit %d has no definition", section, bit)
		}

		name := names[bit].Name
		for _, layer := range layers.Layers {
			if strings.EqualFold(name, layer.Name) {
				return fmt.Errorf("duplicate layer name %q", name)
			}
		}

		var usage, value uint32

		if section == "usage" {
			usage = 1 << bit
		} else {
			value = 1 << bit
		}

		layers.Layers = append(layers.Layers, CEProjectLayer{
			Name:       name,
			UsageFlags: formatProjectMask(usage),
			ValueFlags: formatProjectMask(value),
			Color:      syntheticLayerColor(name, usage, value),
			Visible:    "1",
		})
	}

	return nil
}

// syntheticFlagNames keeps the original map-only naming convention.
func syntheticFlagNames(section string, depth uint32) []NamedRef {
	names := make([]NamedRef, depth)
	for bit := range names {
		names[bit].Name = fmt.Sprintf("%s_bit_%02d", section, bit)
	}

	return names
}

// validProjectLayerName requires a single portable filename stem, including on Windows.
func validProjectLayerName(name string) bool {
	if name == "" || strings.TrimSpace(name) != name || strings.HasSuffix(name, ".") ||
		strings.ContainsAny(name, `<>:"/\|?*`) {
		return false
	}

	for _, r := range name {
		if r < 32 {
			return false
		}
	}

	base, _, _ := strings.Cut(name, ".")
	base = strings.ToUpper(strings.TrimRight(base, " "))

	switch base {
	case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$":
		return false
	}

	if strings.HasPrefix(base, "COM") || strings.HasPrefix(base, "LPT") {
		switch base[3:] {
		case "1", "2", "3", "4", "5", "6", "7", "8", "9", "¹", "²", "³":
			return false
		}
	}

	return true
}

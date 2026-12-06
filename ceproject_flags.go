// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"encoding/xml"
	"errors"
	"fmt"
	"math"
	"math/bits"
	"slices"
	"strconv"
	"strings"
)

// projectNames tracks portable file stems within one output directory.
type projectNames map[string]string

// MarshalXML emits editor-compatible signed masks without changing the source project.
func (layer CEProjectLayer) MarshalXML(enc *xml.Encoder, start xml.StartElement) error {
	type wireLayer CEProjectLayer

	usage, value, err := projectLayerFlags(layer, 32, 32)
	if err != nil {
		return err
	}

	if layer.UsageFlags != "" {
		layer.UsageFlags = formatProjectMask(usage)
	}

	if layer.ValueFlags != "" {
		layer.ValueFlags = formatProjectMask(value)
	}

	return enc.EncodeElement(wireLayer(layer), start)
}

// add rejects names that would replace another output on a case-insensitive filesystem.
func (names projectNames) add(name string) error {
	if !validProjectLayerName(name) {
		return fmt.Errorf("invalid project file name %q", name)
	}

	key := strings.ToLower(name)
	if previous, ok := names[key]; ok {
		return fmt.Errorf("conflicting project file names %q and %q", previous, name)
	}

	names[key] = name

	return nil
}

// validateLayerNames runs before indexing masks by name, which would collapse duplicates.
func validateLayerNames(layers []CEProjectLayer) error {
	names := make(projectNames, len(layers))
	for _, layer := range layers {
		name := strings.TrimSpace(layer.Name)
		if name == "" {
			return ErrEmptyLayerName
		}

		if err := names.add(name); err != nil {
			return err
		}
	}

	return nil
}

// reserveBlank allocates one shared file name per distinct raster size.
func (names projectNames) reserveBlank(base string) string {
	name := base
	for suffix := 1; ; suffix++ {
		key := strings.ToLower(name)
		if _, exists := names[key]; !exists {
			names[key] = name

			return name
		}

		name = fmt.Sprintf("%s_%d", base, suffix)
	}
}

// projectDimensions applies the editor's size fallbacks only to present elements.
func projectDimensions(config *CEProjectConfigFile) (uint32, uint32, error) {
	if config.Global == nil || config.Global.Layer == nil || config.Global.World == nil {
		return 0, 0, errors.New("missing CEProject global settings")
	}

	layer, err := projectSize(config.Global.Layer.Size, 2048)
	if err != nil {
		return 0, 0, fmt.Errorf("global layer size: %w", err)
	}

	world, err := projectSize(config.Global.World.Size, 15360)
	if err != nil {
		return 0, 0, fmt.Errorf("global world size: %w", err)
	}

	return layer, world, nil
}

// projectSize reads a positive decimal dimension.
func projectSize(text string, fallback uint32) (uint32, error) {
	if text == "" {
		return fallback, nil
	}

	size, err := strconv.ParseUint(strings.TrimSpace(text), 10, 31)
	if err != nil {
		return 0, err
	}

	if size == 0 {
		return 0, errors.New("size must be positive")
	}

	return uint32(size), nil
}

// projectDepths rounds each dictionary length independently, including empty sections.
func projectDepths(areas *CEProjectAreas) (uint32, uint32, error) {
	var usages, values int

	if areas != nil && areas.Usages != nil {
		usages = len(areas.Usages.Items)
	}

	if areas != nil && areas.Values != nil {
		values = len(areas.Values.Items)
	}

	if usages > 32 || values > 32 {
		return 0, 0, fmt.Errorf(
			"CEProject exceeds 32 flags per section: usages=%d values=%d",
			usages, values,
		)
	}

	return projectBitDepth(usages), projectBitDepth(values), nil
}

// projectBitDepth returns the smallest supported slot width for a validated count.
func projectBitDepth(count int) uint32 {
	if count == 0 {
		return 0
	}

	return 1 << bits.Len(uint(count-1))
}

// validateProjectTemplate checks dimensions and dictionary depths before projecting layers.
func validateProjectTemplate(config *CEProjectConfigFile, header AreaFlagsHeader, valueBits uint32) error {
	layer, world, err := projectDimensions(config)
	if err != nil {
		return err
	}

	if layer != header.LayerWidth || layer != header.LayerHeight ||
		world != header.WorldWidth || world != header.WorldHeight {
		return fmt.Errorf(
			"CEProject dimensions layer=%d world=%d do not match map layer=%dx%d world=%dx%d",
			layer, world, header.LayerWidth, header.LayerHeight, header.WorldWidth, header.WorldHeight,
		)
	}

	usage, value, err := projectDepths(config.Areas)
	if err != nil {
		return err
	}

	if usage != header.UsageBits || value != valueBits {
		return fmt.Errorf(
			"CEProject bit depths %d/%d do not match map %d/%d",
			usage, value, header.UsageBits, valueBits,
		)
	}

	return nil
}

// validatePlaneCoverage checks that projecting the template
// and combining its masks can reproduce every active pixel.
// Usage and value planes share one raster,
// so each group fits in a single 64-bit set of plane indices.
func validatePlaneCoverage(file *AreaFlagsMapFile, groups []uint64) error {
	width := uint64(file.Header.LayerWidth)
	pixels := width * uint64(file.Header.LayerHeight)

	for i, plane := range file.Layers {
		bit := uint64(1) << i
		// An independent layer can reproduce this entire plane directly.
		if slices.Contains(groups, bit) {
			continue
		}

		var combinations []uint64

		for _, group := range groups {
			if group&bit != 0 {
				combinations = append(combinations, group)
			}
		}

		for offset, missing := range plane.Bits {
			if missing == 0 {
				continue
			}

			// A composite layer is on only where all its flags are set.
			// Work on eight pixels at once without allocating another map.
			for _, group := range combinations {
				covered := missing
				for rest := group &^ bit; rest != 0; rest &= rest - 1 {
					covered &= file.Layers[bits.TrailingZeros64(rest)].Bits[offset]
				}

				missing &^= covered
				if missing == 0 {
					break
				}
			}

			if missing != 0 {
				pixel := uint64(offset)*8 + uint64(bits.TrailingZeros8(missing)&7)
				if pixel >= pixels {
					break // Unused bits in the last byte are padding.
				}

				return fmt.Errorf(
					"template cannot reproduce plane %d at map pixel (%d, %d)",
					i,
					pixel%width,
					pixel/width,
				)
			}
		}
	}

	return nil
}

// projectLayerFlags checks both masks before reading or writing any layer pixels.
func projectLayerFlags(layer CEProjectLayer, usageBits, valueBits uint32) (uint32, uint32, error) {
	usage, err := parseProjectMask(layer.UsageFlags)
	if err != nil {
		return 0, 0, fmt.Errorf("parse usage_flags for layer %q: %w", layer.Name, err)
	}

	value, err := parseProjectMask(layer.ValueFlags)
	if err != nil {
		return 0, 0, fmt.Errorf("parse value_flags for layer %q: %w", layer.Name, err)
	}

	if usage>>usageBits != 0 || value>>valueBits != 0 {
		return 0, 0, fmt.Errorf(
			"layer %q masks usage_flags=%d value_flags=%d exceed bit depths %d/%d",
			layer.Name, usage, value, usageBits, valueBits,
		)
	}

	return usage, value, nil
}

// parseProjectMask accepts signed editor masks and legacy unsigned dzce output.
func parseProjectMask(text string) (uint32, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return 0, nil
	}

	n, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		return 0, err
	}

	if n < math.MinInt32 || n > math.MaxUint32 {
		return 0, fmt.Errorf("mask %q exceeds 32 bits", text)
	}

	return uint32(n & math.MaxUint32), nil
}

// formatProjectMask writes the signed decimal representation expected by CE Editor.
func formatProjectMask(mask uint32) string {
	n := int64(mask)
	if n > math.MaxInt32 {
		n -= 1 << 32
	}

	return strconv.FormatInt(n, 10)
}

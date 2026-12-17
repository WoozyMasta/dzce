// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package model

import (
	"encoding/xml"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// MarshalXML emits editor-compatible signed masks without changing the source project.
func (layer CEProjectLayer) MarshalXML(enc *xml.Encoder, start xml.StartElement) error {
	type wireLayer CEProjectLayer

	usage, value, err := layer.Flags(32, 32)
	if err != nil {
		return err
	}

	if layer.UsageFlags != "" {
		layer.UsageFlags = FormatLayerMask(usage)
	}

	if layer.ValueFlags != "" {
		layer.ValueFlags = FormatLayerMask(value)
	}

	return enc.EncodeElement(wireLayer(layer), start)
}

// Flags checks both masks before reading or writing any layer pixels.
func (layer CEProjectLayer) Flags(usageBits, valueBits uint32) (uint32, uint32, error) {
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

// FormatLayerMask writes the signed decimal representation expected by CE Editor.
func FormatLayerMask(mask uint32) string {
	n := int64(mask)
	if n > math.MaxInt32 {
		n -= 1 << 32
	}

	return strconv.FormatInt(n, 10)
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

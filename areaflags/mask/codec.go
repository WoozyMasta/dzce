// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package mask

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/woozymasta/dzce/areaflags"
	"github.com/woozymasta/dzce/internal/fileio"
)

// Register registers custom image codec for arbitrary format.
func Register(
	format string,
	codec Codec,
) error {
	name := NormalizeFormat(format)
	if name == "" {
		return errors.New("empty mask image codec format")
	}

	if name == TGA {
		return errors.New("cannot override built-in tga codec")
	}

	if codec.Decode == nil && codec.Encode == nil {
		return errors.New("mask image codec has no decode and encode callbacks")
	}

	maskImageCodecsMu.Lock()
	defer maskImageCodecsMu.Unlock()

	if _, exists := maskImageCodecs[name]; !exists {
		maskImageCodecOrder = append(maskImageCodecOrder, name)
	}

	maskImageCodecs[name] = codec

	return nil
}

// Unregister removes custom image codec by format.
func Unregister(format string) {
	name := NormalizeFormat(format)
	if name == "" || name == TGA {
		return
	}

	maskImageCodecsMu.Lock()
	defer maskImageCodecsMu.Unlock()

	delete(maskImageCodecs, name)

	for index := range maskImageCodecOrder {
		if maskImageCodecOrder[index] != name {
			continue
		}

		maskImageCodecOrder = append(
			maskImageCodecOrder[:index],
			maskImageCodecOrder[index+1:]...,
		)

		break
	}
}

// Decode decodes image bytes using TGA and registered custom decoders.
func Decode(data []byte) (*areaflags.Mask, string, error) {
	mask, err := DecodeTGA(data)
	if err == nil {
		return mask, TGA, nil
	}

	maskImageCodecsMu.RLock()

	codecNames := append([]string(nil), maskImageCodecOrder...)

	maskImageCodecsMu.RUnlock()

	for _, name := range codecNames {
		codec, ok := lookupMaskImageCodec(name)
		if !ok || codec.Decode == nil {
			continue
		}

		decoded, decodeErr := codec.Decode(data)
		if decodeErr == nil {
			return decoded, name, nil
		}
	}

	return nil, "", fmt.Errorf("decode mask image: %w", ErrUnsupportedImageFormat)
}

// DecodeAs decodes image bytes as explicitly selected format.
func DecodeAs(data []byte, format string) (*areaflags.Mask, error) {
	name := NormalizeFormat(format)
	if name == "" {
		name = TGA
	}

	if name == TGA {
		return DecodeTGA(data)
	}

	codec, ok := lookupMaskImageCodec(name)
	if !ok || codec.Decode == nil {
		return nil, fmt.Errorf("%w: %q", ErrUnsupportedImageFormat, name)
	}

	mask, err := codec.Decode(data)
	if err != nil {
		return nil, fmt.Errorf("decode %q image: %w", name, err)
	}

	return mask, nil
}

// Encode encodes mask to requested image format.
// Empty format defaults to TGA.
func Encode(mask *areaflags.Mask, format string) ([]byte, error) {
	return EncodeWithOptions(mask, EncodeOptions{
		Format: format,
	})
}

// EncodeWithOptions encodes mask using selected built-in or registered custom codec.
func EncodeWithOptions(
	mask *areaflags.Mask,
	options EncodeOptions,
) ([]byte, error) {
	if mask == nil {
		return nil, areaflags.ErrNilMask
	}

	format := NormalizeFormat(options.Format)
	if format == "" {
		format = TGA
	}

	if format == TGA {
		return encodeTGAMaskWithOptions(mask, options)
	}

	codec, ok := lookupMaskImageCodec(format)
	if !ok || codec.Encode == nil {
		return nil, fmt.Errorf("%w: %q", ErrUnsupportedImageFormat, format)
	}

	data, err := codec.Encode(mask, options)
	if err != nil {
		return nil, fmt.Errorf("encode %q image: %w", format, err)
	}

	return data, nil
}

// Load loads one image mask file from any supported format.
func Load(path string) (*areaflags.Mask, string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, "", fmt.Errorf("read image %q: %w", path, err)
	}

	formatHint := maskImageFormatFromPath(path)
	if formatHint != "" {
		mask, decodeErr := DecodeAs(data, formatHint)
		if decodeErr == nil {
			return mask, formatHint, nil
		}
	}

	mask, format, err := Decode(data)
	if err != nil {
		return nil, "", fmt.Errorf("decode image %q: %w", path, err)
	}

	return mask, format, nil
}

// Save stores one image mask file in format inferred from path extension.
// Empty extension defaults to TGA.
func Save(path string, mask *areaflags.Mask) error {
	return SaveWithOptions(path, mask, EncodeOptions{})
}

// SaveWithOptions stores one image mask file
// with explicit encoding options.
func SaveWithOptions(
	path string,
	mask *areaflags.Mask,
	options EncodeOptions,
) error {
	format := NormalizeFormat(options.Format)
	if format == "" {
		format = maskImageFormatFromPath(path)
	}

	options.Format = format

	data, err := EncodeWithOptions(mask, options)
	if err != nil {
		return fmt.Errorf("encode image %q: %w", path, err)
	}

	// A previously blank layer may still share its file with other masks.
	if err = fileio.WriteAtomic(path, data); err != nil {
		return fmt.Errorf("write image %q: %w", path, err)
	}

	return nil
}

// LoadTGA loads one `.tga` mask file.
func LoadTGA(path string) (*areaflags.Mask, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read tga %q: %w", path, err)
	}

	mask, err := DecodeTGA(data)
	if err != nil {
		return nil, fmt.Errorf("decode tga %q: %w", path, err)
	}

	return mask, nil
}

// SaveTGA stores one `.tga` mask file.
func SaveTGA(path string, mask *areaflags.Mask) error {
	data, err := EncodeTGA(mask)
	if err != nil {
		return fmt.Errorf("encode tga %q: %w", path, err)
	}

	if err = fileio.WriteAtomic(path, data); err != nil {
		return fmt.Errorf("write tga %q: %w", path, err)
	}

	return nil
}

// NormalizeFormat canonicalizes image format names.
func NormalizeFormat(format string) string {
	name := strings.TrimSpace(strings.ToLower(format))
	switch name {
	case "":
		return ""

	case "jpg":
		return "jpeg"

	case "tif":
		return "tiff"

	default:
		return name
	}
}

// maskImageFormatFromPath infers image format from output extension.
func maskImageFormatFromPath(path string) string {
	extension := strings.TrimPrefix(strings.ToLower(filepath.Ext(path)), ".")

	return NormalizeFormat(extension)
}

// lookupMaskImageCodec returns registered custom codec by format name.
func lookupMaskImageCodec(format string) (Codec, bool) {
	maskImageCodecsMu.RLock()
	defer maskImageCodecsMu.RUnlock()

	codec, ok := maskImageCodecs[format]

	return codec, ok
}

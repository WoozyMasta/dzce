// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package areaflags

import (
	"errors"
	"fmt"
	"image"
	"math"
)

const (
	// areaFlagsFixedHeaderSize is the byte count of the four raster and world dimensions.
	areaFlagsFixedHeaderSize = 16

	// areaFlagsSectionBitsSize is the byte width of each section's bit depth marker.
	areaFlagsSectionBitsSize = 4

	// areaFlagsUsageBitsOffset locates the usage depth marker immediately after the dimensions.
	areaFlagsUsageBitsOffset = areaFlagsFixedHeaderSize
)

// Header stores fixed `areaflags.map` header values.
type Header struct {
	// LayerWidth is raster layer width in pixels.
	LayerWidth uint32

	// LayerHeight is raster layer height in pixels.
	LayerHeight uint32

	// WorldWidth is map world width.
	WorldWidth uint32

	// WorldHeight is map world height.
	WorldHeight uint32

	// UsageBits is the number of usage bits per pixel, zero for an empty usage section.
	UsageBits uint32

	// Reserved stores value section bit depth marker for compatibility.
	// On disk this marker is written between usage and value sections.
	Reserved uint32
}

// Layer stores one packed bit-plane.
type Layer struct {
	// Bits is packed row-major bitmap payload.
	Bits []byte
}

// Map stores decoded `areaflags.map` data.
type Map struct {
	// Layers stores packed bit-planes in logical usage/value bit order.
	// Binary codec expands/collapses native per-pixel packed payload.
	Layers []Layer

	// Header stores file header values.
	Header Header
}

// Mask stores one 8-bit top-left grayscale mask.
type Mask struct {
	// Pixels is row-major grayscale payload.
	Pixels []byte

	// Width is image width in pixels.
	Width uint32

	// Height is image height in pixels.
	Height uint32
}

// LayerByteSize returns payload byte size of one packed bit-plane.
func (header Header) LayerByteSize() (int, error) {
	if header.LayerWidth == 0 || header.LayerHeight == 0 {
		return 0, fmt.Errorf(
			"invalid layer dimensions %dx%d",
			header.LayerWidth, header.LayerHeight,
		)
	}

	totalPixels := uint64(header.LayerWidth) * uint64(header.LayerHeight)
	totalBytes := (totalPixels + 7) / 8

	if totalBytes > uint64(^uint(0)>>1) {
		return 0, errors.New("layer byte size overflow")
	}

	return int(totalBytes), nil
}

// LayerCount returns number of packed layers.
func (file *Map) LayerCount() int {
	if file == nil {
		return 0
	}

	return len(file.Layers)
}

// ValueBits returns number of value bit-planes inferred from payload.
func (file *Map) ValueBits() (uint32, error) {
	if file == nil {
		return 0, ErrNilMap
	}

	layerCount := uint64(len(file.Layers))
	if layerCount < uint64(file.Header.UsageBits) {
		return 0, fmt.Errorf(
			"layer count %d is lower than usage bits %d",
			len(file.Layers), file.Header.UsageBits,
		)
	}

	valueBits := layerCount - uint64(file.Header.UsageBits)
	if valueBits > uint64(^uint32(0)) {
		return 0, fmt.Errorf("value bit count overflow: %d", valueBits)
	}

	return uint32(valueBits), nil
}

// Validate performs basic internal consistency checks.
func (file *Map) Validate() error {
	if file == nil {
		return ErrNilMap
	}

	layerByteSize, err := file.Header.LayerByteSize()
	if err != nil {
		return err
	}

	for index := range file.Layers {
		if len(file.Layers[index].Bits) != layerByteSize {
			return fmt.Errorf(
				"layer %d byte size %d mismatch, want %d",
				index, len(file.Layers[index].Bits), layerByteSize,
			)
		}
	}

	return nil
}

// NewMask allocates a new grayscale mask.
func NewMask(width uint32, height uint32) (*Mask, error) {
	if width == 0 || height == 0 {
		return nil, fmt.Errorf("invalid mask size %dx%d", width, height)
	}

	size := uint64(width) * uint64(height)
	if size > uint64(^uint(0)>>1) {
		return nil, errors.New("mask size overflow")
	}

	return &Mask{
		Width:  width,
		Height: height,
		Pixels: make([]byte, int(size)),
	}, nil
}

// PixelIndex returns flat pixel index for coordinates.
func (img *Mask) PixelIndex(x uint32, y uint32) (int, error) {
	if img == nil {
		return 0, ErrNilMask
	}

	if x >= img.Width || y >= img.Height {
		return 0, fmt.Errorf(
			"pixel coordinates out of bounds (%d,%d) in %dx%d",
			x, y, img.Width, img.Height,
		)
	}

	index := uint64(y)*uint64(img.Width) + uint64(x)
	if index > uint64(^uint(0)>>1) {
		return 0, errors.New("pixel index overflow")
	}

	return int(index), nil
}

// At returns pixel value at coordinates.
func (img *Mask) At(x uint32, y uint32) (byte, error) {
	index, err := img.PixelIndex(x, y)
	if err != nil {
		return 0, err
	}

	if index >= len(img.Pixels) {
		return 0, fmt.Errorf("pixel index %d out of range", index)
	}

	return img.Pixels[index], nil
}

// Set sets pixel value at coordinates.
func (img *Mask) Set(x uint32, y uint32, value byte) error {
	index, err := img.PixelIndex(x, y)
	if err != nil {
		return err
	}

	if index >= len(img.Pixels) {
		return fmt.Errorf("pixel index %d out of range", index)
	}

	img.Pixels[index] = value

	return nil
}

// ToGrayImage converts mask payload to `*image.Gray`.
func (img *Mask) ToGrayImage() (*image.Gray, error) {
	if err := img.Validate(); err != nil {
		return nil, err
	}

	gray := image.NewGray(image.Rect(0, 0, int(img.Width), int(img.Height)))
	copy(gray.Pix, img.Pixels)

	return gray, nil
}

// MaskFromImage converts any decoded image into an 8-bit grayscale CE mask.
func MaskFromImage(source image.Image) (*Mask, error) {
	if source == nil {
		return nil, errors.New("nil source image")
	}

	bounds := source.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	if width <= 0 || height <= 0 {
		return nil, fmt.Errorf("invalid decoded image size %dx%d", width, height)
	}

	if uint64(width) > math.MaxUint32 || uint64(height) > math.MaxUint32 {
		return nil, fmt.Errorf("decoded image size overflow %dx%d", width, height)
	}

	mask, err := NewMask(uint32(width), uint32(height))
	if err != nil {
		return nil, err
	}

	index := 0

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, _ := source.At(x, y).RGBA()
			mask.Pixels[index] = maskValueFromRGBA(r, g, b)
			index++
		}
	}

	return mask, nil
}

// Validate checks pixel payload size against mask dimensions.
func (img *Mask) Validate() error {
	if img == nil {
		return ErrNilMask
	}

	expectedSize := uint64(img.Width) * uint64(img.Height)
	if uint64(len(img.Pixels)) != expectedSize {
		return fmt.Errorf(
			"mask pixel size %d mismatch, want %d",
			len(img.Pixels),
			expectedSize,
		)
	}

	return nil
}

// maskValueFromRGBA converts decoded color channels to CE mask intensity.
func maskValueFromRGBA(r16 uint32, g16 uint32, b16 uint32) byte {
	r := (r16 >> 8) & 0xFF
	g := (g16 >> 8) & 0xFF
	b := (b16 >> 8) & 0xFF
	maxChannel := min(max(max(r, g), b), uint32(0xFF))

	return byte(maxChannel)
}

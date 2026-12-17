// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

// Package bitplane addresses packed bits in area flag planes and masks.
package bitplane

import (
	"io"
)

// Get reads one LSB-packed row-major bit.
func Get(bits []byte, width, x, y uint32) (bool, error) {
	index := uint64(y)*uint64(width) + uint64(x)
	if index > uint64(^uint(0)>>1) {
		return false, io.ErrUnexpectedEOF
	}

	return getPackedBitByIndex(bits, int(index))
}

// Set writes one LSB-packed row-major bit.
func Set(bits []byte, width, x, y uint32) error {
	index := uint64(y)*uint64(width) + uint64(x)
	if index > uint64(^uint(0)>>1) {
		return io.ErrUnexpectedEOF
	}

	return setPackedBitByIndex(bits, int(index))
}

// getPackedBitByIndex reads one LSB-packed bit by flat pixel index.
func getPackedBitByIndex(bits []byte, index int) (bool, error) {
	if index < 0 {
		return false, io.ErrUnexpectedEOF
	}

	byteIndex := index / 8
	if byteIndex >= len(bits) {
		return false, io.ErrUnexpectedEOF
	}

	mask := byte(1 << (index % 8))

	return bits[byteIndex]&mask != 0, nil
}

// setPackedBitByIndex writes one LSB-packed bit by flat pixel index.
func setPackedBitByIndex(bits []byte, index int) error {
	if index < 0 {
		return io.ErrUnexpectedEOF
	}

	byteIndex := index / 8
	if byteIndex >= len(bits) {
		return io.ErrUnexpectedEOF
	}

	mask := byte(1 << (index % 8))
	bits[byteIndex] |= mask

	return nil
}

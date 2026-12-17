// License: GPLv3 Copyright: 2026, Kovid Goyal, <kovid at kovidgoyal.net>

// Package safeconv has integer conversions with well defined behavior when the
// value does not fit in the destination type. It must not import any other
// kitty package so that it can be used from anywhere.
package safeconv

import "math"

type Signed interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64
}

type Unsigned interface {
	~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
}

type Integer interface {
	Signed | Unsigned
}

// Low8 returns the low 8 bits of v, i.e. the same value as a plain
// conversion to uint8, which silently drops the higher bits.
func Low8[T Integer](v T) uint8 { return uint8(uint64(v) & 0xFF) }

// Low16 returns the low 16 bits of v.
func Low16[T Integer](v T) uint16 { return uint16(uint64(v) & 0xFFFF) }

// Low32 returns the low 32 bits of v.
func Low32[T Integer](v T) uint32 { return uint32(uint64(v) & 0xFFFFFFFF) }

// ToU64 converts v to uint64, negative values become zero.
func ToU64[T Integer](v T) uint64 {
	if v < 0 {
		return 0
	}
	return uint64(v)
}

// ToI64 converts v to int64, values above the maximum are clamped.
func ToI64[T Integer](v T) int64 {
	if v < 0 {
		return int64(v)
	}
	if uint64(v) > math.MaxInt64 {
		return math.MaxInt64
	}
	return int64(v)
}

// ToInt converts v to int, values outside the range of int are clamped.
func ToInt[T Integer](v T) int {
	if v < 0 {
		if int64(v) < math.MinInt {
			return math.MinInt
		}
		return int(v)
	}
	if uint64(v) > math.MaxInt {
		return math.MaxInt
	}
	return int(v)
}

// ToI32 converts v to int32, values outside the range of int32 are clamped.
func ToI32[T Integer](v T) int32 {
	if v < 0 {
		if int64(v) < math.MinInt32 {
			return math.MinInt32
		}
		return int32(v)
	}
	if uint64(v) > math.MaxInt32 {
		return math.MaxInt32
	}
	return int32(v)
}

// Wrap32 truncates v to 32 bits and interprets the result as a signed two's
// complement number, the same value that a C cast to a 32 bit int produces.
func Wrap32[T Integer](v T) int32 {
	u := uint64(v) & 0xFFFFFFFF
	if u < 1<<31 {
		return int32(u & 0x7FFFFFFF)
	}
	r := u - 1<<31
	if r <= math.MaxInt32 {
		return int32(r&0x7FFFFFFF) + math.MinInt32
	}
	return 0
}

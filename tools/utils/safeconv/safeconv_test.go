// License: GPLv3 Copyright: 2026, Kovid Goyal, <kovid at kovidgoyal.net>

package safeconv

import (
	"math"
	"testing"
)

func TestSafeConv(t *testing.T) {
	check := func(name string, got, expected any) {
		t.Helper()
		if got != expected {
			t.Fatalf("%s: got %v expected %v", name, got, expected)
		}
	}
	check("Low8 wraps like a plain conversion", Low8(0x1234), uint8(0x34))
	check("Low8 negative", Low8(-1), uint8(0xFF))
	check("Low16", Low16(0x12345), uint16(0x2345))
	check("Low32", Low32(int64(0x123456789)), uint32(0x23456789))
	check("Low32 negative", Low32(-1), uint32(math.MaxUint32))
	check("ToU64 negative", ToU64(-5), uint64(0))
	check("ToU64", ToU64(int32(7)), uint64(7))
	check("ToU64 unsigned", ToU64(uint64(math.MaxUint64)), uint64(math.MaxUint64))
	check("ToI64 clamp", ToI64(uint64(math.MaxUint64)), int64(math.MaxInt64))
	check("ToI64", ToI64(-3), int64(-3))
	check("ToInt clamp", ToInt(uint64(math.MaxUint64)), math.MaxInt)
	check("ToInt", ToInt(uint32(9)), 9)
	check("ToI32 high", ToI32(int64(math.MaxInt32)+1), int32(math.MaxInt32))
	check("ToI32 low", ToI32(int64(math.MinInt32)-1), int32(math.MinInt32))
	check("ToI32", ToI32(uint32(42)), int32(42))
	check("ToI32 rune", ToI32('x'), int32('x'))
	check("Wrap32 positive", Wrap32(int64(5)), int32(5))
	check("Wrap32 wraps", Wrap32(int64(1)<<32+3), int32(3))
	check("Wrap32 negative", Wrap32(-7), int32(-7))
	check("Wrap32 min", Wrap32(int64(math.MinInt32)), int32(math.MinInt32))
	check("Wrap32 high bit", Wrap32(uint32(0x80000000)), int32(math.MinInt32))
	check("Wrap32 max", Wrap32(uint32(0x7FFFFFFF)), int32(math.MaxInt32))
}

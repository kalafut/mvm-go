package mwm

import (
	"math"
	"math/big"
	"math/bits"
)

// Weight is a signed 128-bit integer, equal to Hi*2^64 + Lo. The zero value
// is 0, and weights can be compared with ==. Arithmetic wraps on overflow;
// edge weights should stay within about 2^123 in magnitude so that the
// matcher's internal arithmetic doesn't.
type Weight struct {
	Hi int64
	Lo uint64
}

var maxValue = Weight{Hi: math.MaxInt64, Lo: math.MaxUint64}

// NewWeight returns x as a Weight.
func NewWeight(x int64) Weight { return Weight{Hi: x >> 63, Lo: uint64(x)} }

// Add returns a + b.
func (a Weight) Add(b Weight) Weight {
	lo, carry := bits.Add64(a.Lo, b.Lo, 0)
	return Weight{Hi: a.Hi + b.Hi + int64(carry), Lo: lo}
}

// Sub returns a - b.
func (a Weight) Sub(b Weight) Weight {
	lo, borrow := bits.Sub64(a.Lo, b.Lo, 0)
	return Weight{Hi: a.Hi - b.Hi - int64(borrow), Lo: lo}
}

// Less reports whether a < b.
func (a Weight) Less(b Weight) bool {
	return a.Hi < b.Hi || a.Hi == b.Hi && a.Lo < b.Lo
}

// half returns a/2 for even a.
func (a Weight) half() Weight {
	return Weight{Hi: a.Hi >> 1, Lo: a.Lo>>1 | uint64(a.Hi)<<63}
}

func (a Weight) big() *big.Int {
	x := new(big.Int).Lsh(big.NewInt(a.Hi), 64)
	return x.Add(x, new(big.Int).SetUint64(a.Lo))
}

// String returns a in decimal.
func (a Weight) String() string { return a.big().String() }

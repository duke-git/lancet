package mathutil

import (
	"math"
	"math/bits"
	"testing"

	"github.com/duke-git/lancet/v2/internal"
)

func TestExponent(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestExponent")

	assert.Equal(int64(1), Exponent(10, 0))
	assert.Equal(int64(10), Exponent(10, 1))
	assert.Equal(int64(100), Exponent(10, 2))
}

func TestTruncRoundInteger(t *testing.T) {
	assert := internal.NewAssert(t, "TestTruncRoundInteger")
	assert.Equal(42, TruncRound(42, 0))
	assert.Equal(int8(-42), TruncRound(int8(-42), 2))
	assert.Equal(int64(1<<53+1), TruncRound(int64(1<<53+1), 2))
	assert.Equal(int64(math.MaxInt64), TruncRound(int64(math.MaxInt64), 0))
	assert.Equal(int64(math.MinInt64+1), TruncRound(int64(math.MinInt64+1), -1))

	type namedUint64 uint64
	assert.Equal(namedUint64(math.MaxUint64), TruncRound(namedUint64(math.MaxUint64), 1))
}

func TestLCMIntermediateOverflow(t *testing.T) {
	assert := internal.NewAssert(t, "TestLCMIntermediateOverflow")
	assert.Equal(uint8(32), LCM(uint8(32)))
	assert.Equal(uint8(192), LCM(uint8(64), uint8(96)))
	assert.Equal(uint64(1<<40), LCM(uint64(1<<40), uint64(1<<39)))
}

func TestFibonacci(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestFibonacci")

	assert.Equal(0, Fibonacci(1, 1, 0))
	assert.Equal(1, Fibonacci(1, 1, 1))
	assert.Equal(1, Fibonacci(1, 1, 2))
	assert.Equal(5, Fibonacci(1, 1, 5))
	assert.Equal(2, Fibonacci(2, 3, 1))
	assert.Equal(3, Fibonacci(2, 3, 2))
	assert.Equal(5, Fibonacci(2, 3, 3))
	assert.Equal(13, Fibonacci(2, 3, 5))
}

func TestFactorial(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestFactorial")

	assert.Equal(uint(1), Factorial(0))
	assert.Equal(uint(1), Factorial(1))
	assert.Equal(uint(2), Factorial(2))
	assert.Equal(uint(6), Factorial(3))
}

func TestPercent(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestPercent")

	assert.EqualValues(50, Percent(1, 2, 2))
	assert.EqualValues(33.33, Percent(0.1, 0.3, 2))
	assert.EqualValues(-7.42, Percent(-30305, 408420, 2))
	assert.EqualValues(1.01, Percent(1.005, 100, 2))

	// val / total * 100 in floats lands just below the half
	assert.EqualValues(0.5, Percent(9, 2000, 1))
	assert.EqualValues(1.9, Percent(37, 2000, 1))
	assert.EqualValues(58, Percent(23, 40, 0))
	assert.EqualValues(-0.5, Percent(-9, 2000, 1))
	assert.EqualValues(0, Percent(1, 0, 2))
}

func TestIntegerRoundingScale(t *testing.T) {
	assert := internal.NewAssert(t, "TestIntegerRoundingScale")
	assert.Equal(float64(42), RoundToFloat(int8(42), 2))
	assert.Equal("42.00", RoundToString(int8(42), 2))
	assert.Equal(float64(42), FloorToFloat(uint8(42), 2))
	assert.Equal("42.00", FloorToString(uint8(42), 2))
	assert.Equal(float64(42), CeilToFloat(int8(42), 2))
	assert.Equal("42.00", CeilToString(int8(42), 2))
	assert.Equal(float64(150), RoundToFloat(149, -1))
	assert.Equal(float64(140), FloorToFloat(149, -1))
	assert.Equal(float64(150), CeilToFloat(149, -1))
}

func TestRoundToFloat(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestRoundToFloat")

	assert.Equal(float64(0), RoundToFloat(0, 0))
	assert.Equal(float64(0), RoundToFloat(0, 1))
	assert.Equal(0.12, RoundToFloat(0.124, 2))
	assert.Equal(0.13, RoundToFloat(0.125, 2))
	assert.Equal(0.125, RoundToFloat(0.125, 3))
	assert.Equal(33.33, RoundToFloat(33.33333, 2))

	// values whose binary form is just below the halfway point
	assert.Equal(1.01, RoundToFloat(1.005, 2))
	assert.Equal(0.29, RoundToFloat(0.285, 2))
	assert.Equal(4.4, RoundToFloat(4.35, 1))
	assert.Equal(-1.01, RoundToFloat(-1.005, 2))
	assert.Equal(0.29, RoundToFloat(float32(0.285), 2))

	// halves round away from zero
	assert.Equal(float64(3), RoundToFloat(2.5, 0))
	assert.Equal(float64(-3), RoundToFloat(-2.5, 0))
	assert.Equal(float64(-150), RoundToFloat(-149, -1))

	// a large n keeps the value instead of overflowing to NaN
	assert.Equal(1.23, RoundToFloat(1.23, 400))
	assert.Equal(true, math.IsNaN(RoundToFloat(math.NaN(), 2)))
	assert.Equal(math.Inf(-1), RoundToFloat(math.Inf(-1), 2))
}

func TestRoundToString(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestRoundToString")

	assert.Equal("0", RoundToString(0, 0))
	assert.Equal("0.0", RoundToString(0, 1))
	assert.Equal("0.12", RoundToString(0.124, 2))
	assert.Equal("0.13", RoundToString(0.125, 2))
	assert.Equal("0.125", RoundToString(0.125, 3))
	assert.Equal("54.321", RoundToString(54.321, 3))
	assert.Equal("17.000", RoundToString(17, 3))
	assert.Equal("1.01", RoundToString(1.005, 2))
	assert.Equal("0.29", RoundToString(0.285, 2))
	assert.Equal("-1.01", RoundToString(-1.005, 2))
	assert.Equal("2.68", RoundToString(2.675, 2))
}

func TestTruncRound(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestTruncRound")

	assert.Equal(float64(0), TruncRound(float64(0), 0))
	assert.Equal(float64(0), TruncRound(float64(0), 1))
	assert.Equal(float32(0), TruncRound(float32(0), 0))
	assert.Equal(float32(0), TruncRound(float32(0), 1))
	assert.Equal(0, TruncRound(0, 0))
	assert.Equal(uint64(0), TruncRound(uint64(0), 1))
	assert.Equal(0.12, TruncRound(0.124, 2))
	assert.Equal(0.12, TruncRound(0.125, 2))
	assert.Equal(0.125, TruncRound(0.125, 3))
	assert.Equal(33.33, TruncRound(33.33333, 2))

	// the digit after the cut must not round up into the kept digits
	assert.Equal(0.12, TruncRound(0.129999, 2))
	assert.Equal(1.99, TruncRound(1.9999, 2))
	assert.Equal(-1.99, TruncRound(-1.9999, 2))
	assert.Equal(99.9, TruncRound(99.99, 1))
	assert.Equal(float64(0), TruncRound(0.96, 0))
	assert.Equal(float32(1.99), TruncRound(float32(1.9999), 2))
	assert.Equal(float32(0.7), TruncRound(float32(0.7), 1))
	assert.Equal(float64(1), TruncRound(1.6, -1))
}

func TestFloorToFloat(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestFloorToFloat")

	assert.Equal(3.14, FloorToFloat(3.14159, 2))
	assert.Equal(3.141, FloorToFloat(3.14159, 3))
	assert.Equal(5.0, FloorToFloat(5, 4))
	assert.Equal(2.0, FloorToFloat(9/4, 2))

	// values whose binary form is just below the decimal
	assert.Equal(4.35, FloorToFloat(4.35, 2))
	assert.Equal(1.1, FloorToFloat(1.1, 1))
	assert.Equal(-0.07, FloorToFloat(-0.07, 2))
	assert.Equal(-3.15, FloorToFloat(-3.14159, 2))
	assert.Equal(float64(140), FloorToFloat(149, -1))
	assert.Equal(float64(-150), FloorToFloat(-149, -1))
	assert.Equal(0.29, FloorToFloat(float32(0.29), 2))
}

func TestFloorToString(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestFloorToString")

	assert.Equal("3.14", FloorToString(3.14159, 2))
	assert.Equal("3.141", FloorToString(3.14159, 3))
	assert.Equal("5.0000", FloorToString(5, 4))
	assert.Equal("4.35", FloorToString(4.35, 2))
	assert.Equal("8.20", FloorToString(8.2, 2))
}

func TestCeilToFloat(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestCeilToFloat")

	assert.Equal(3.15, CeilToFloat(3.14159, 2))
	assert.Equal(3.142, CeilToFloat(3.14159, 3))
	assert.Equal(5.0, CeilToFloat(5, 4))
	assert.Equal(2.25, CeilToFloat(float32(9)/float32(4), 2))
	assert.Equal(0.15, CeilToFloat(float64(1)/float64(7), 2))

	// values whose binary form is just above the decimal
	assert.Equal(0.07, CeilToFloat(0.07, 2))
	assert.Equal(1.15, CeilToFloat(1.15, 2))
	assert.Equal(-4.35, CeilToFloat(-4.35, 2))
	assert.Equal(-3.14, CeilToFloat(-3.14159, 2))
	assert.Equal(float64(150), CeilToFloat(149, -1))
	assert.Equal(float64(-140), CeilToFloat(-149, -1))
	assert.Equal(0.57, CeilToFloat(float32(0.57), 2))
}

func TestCeilToString(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestCeilToFloat")

	assert.Equal("3.15", CeilToString(3.14159, 2))
	assert.Equal("3.142", CeilToString(3.14159, 3))
	assert.Equal("5.0000", CeilToString(5, 4))
	assert.Equal("2.25", CeilToString(float32(9)/float32(4), 2))
	assert.Equal("0.15", CeilToString(float64(1)/float64(7), 2))
	assert.Equal("0.07", CeilToString(0.07, 2))
	assert.Equal("1.10", CeilToString(1.1, 2))
}

func TestAverage(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestAverage")

	tests := []struct {
		numbers  []int
		expected float64
	}{
		{[]int{0}, 0},
		{[]int{1, 1, 1}, 1},
		{[]int{1, 2, 3, 4}, 2.5},
		{[]int{1, 2, 3, 4, 5}, 3},
	}

	for _, tt := range tests {
		assert.Equal(tt.expected, Average(tt.numbers...))
	}

	avg := Average(1.1, 1.2, 1.3, 1.4)
	assert.Equal(1.25, avg)
}

func TestSum(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestSum")

	assert.Equal(1, Sum(0, 1))
	assert.Equal(1.1, Sum(0.1, float64(1)))
}

func TestMax(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestMax")

	assert.Equal(0, Max(0, 0))
	assert.Equal(3, Max(1, 2, 3))
	assert.Equal(1.4, Max(1.2, 1.4, 1.1, 1.4))
	assert.Equal("abc", Max("a", "ab", "abc"))

	type Integer int
	assert.Equal(Integer(1), Max(Integer(1), Integer(0)))
}

func TestMaxBy(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "MaxBy")

	res1 := MaxBy([]string{"a", "ab", "abc"}, func(v1, v2 string) bool {
		return len(v1) > len(v2)
	})
	assert.Equal("abc", res1)

	res2 := MaxBy([]string{"abd", "abc", "ab"}, func(v1, v2 string) bool {
		return len(v1) > len(v2)
	})
	assert.Equal("abd", res2)

	res3 := MaxBy([]string{}, func(v1, v2 string) bool {
		return len(v1) > len(v2)
	})
	assert.Equal("", res3)
}

func TestMin(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestMin")

	assert.Equal(0, Min(0, 0))
	assert.Equal(1, Min(1, 2, 3))
	assert.Equal(1.1, Min(1.2, 1.4, 1.1, 1.4))

	assert.Equal("a", Min("a", "ab", "abc"))
}

func TestMinBy(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestMinBy")

	res1 := MinBy([]string{"a", "ab", "abc"}, func(v1, v2 string) bool {
		return len(v1) < len(v2)
	})
	assert.Equal("a", res1)

	res2 := MinBy([]string{"ab", "ac", "abc"}, func(v1, v2 string) bool {
		return len(v1) < len(v2)
	})
	assert.Equal("ab", res2)

	res3 := MinBy([]string{}, func(v1, v2 string) bool {
		return len(v1) < len(v2)
	})
	assert.Equal("", res3)
}

func TestRange(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestRange")

	result1 := Range(1, 4)
	result2 := Range(1, -4)
	result3 := Range(-4, 4)
	result4 := Range(1.0, 4)
	result5 := Range(1, 0)

	assert.Equal([]int{1, 2, 3, 4}, result1)
	assert.Equal([]int{1, 2, 3, 4}, result2)
	assert.Equal([]int{-4, -3, -2, -1}, result3)
	assert.Equal([]float64{1.0, 2.0, 3.0, 4.0}, result4)
	assert.Equal([]int{}, result5)
}

func TestRangeWithStep(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestRangeWithStep")
	assert.Equal([]int8{120}, RangeWithStep[int8](120, 125, 10))
	assert.Equal([]uint8{250}, RangeWithStep[uint8](250, 253, 10))
	assert.Equal([]int{}, RangeWithStep(1, 4, -1))
	assert.Equal([]float64{1e20}, RangeWithStep(1e20, 1e21, 1.0))

	result1 := RangeWithStep(1, 4, 1)
	result2 := RangeWithStep(1, -1, 0)
	result3 := RangeWithStep(-4, 1, 2)
	result4 := RangeWithStep(1.0, 4.0, 1.1)

	assert.Equal([]int{1, 2, 3}, result1)
	assert.Equal([]int{}, result2)
	assert.Equal([]int{-4, -2, 0}, result3)
	assert.Equal([]float64{1.0, 2.1, 3.2}, result4)
}

func TestAngleToRadian(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestAngleToRadian")

	result1 := AngleToRadian(45)
	result2 := AngleToRadian(90)
	result3 := AngleToRadian(180)

	assert.Equal(0.7853981633974483, result1)
	assert.Equal(1.5707963267948966, result2)
	assert.Equal(3.141592653589793, result3)
}

func TestRadianToAngle(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestAngleToRadian")

	result1 := RadianToAngle(math.Pi)
	result2 := RadianToAngle(math.Pi / 2)
	result3 := RadianToAngle(math.Pi / 4)

	assert.Equal(float64(180), result1)
	assert.Equal(float64(90), result2)
	assert.Equal(float64(45), result3)
}

func TestPointDistanceExtremeScales(t *testing.T) {
	for _, scale := range []float64{1e200, 1e-200} {
		got := PointDistance(0, 0, 3*scale, 4*scale)
		if math.Abs(got/(5*scale)-1) > 1e-15 {
			t.Errorf("scale %g: got %g, want %g", scale, got, 5*scale)
		}
	}
}

func TestPointDistance(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestPointDistance")

	result1 := PointDistance(1, 1, 4, 5)

	assert.Equal(float64(5), result1)
}

func TestIsPrime(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestIsPrime")

	assert.Equal(false, IsPrime(-1))
	assert.Equal(false, IsPrime(0))
	assert.Equal(false, IsPrime(1))
	assert.Equal(true, IsPrime(2))
	assert.Equal(true, IsPrime(3))
	assert.Equal(false, IsPrime(4))
}

func TestGCD(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestGCD")

	assert.Equal(1, GCD(1, 1))
	assert.Equal(1, GCD(1, -1))
	assert.Equal(-1, GCD(-1, 1))
	assert.Equal(-1, GCD(-1, -1))

	assert.Equal(1, GCD(1, 0))
	assert.Equal(1, GCD(0, 1))
	assert.Equal(-1, GCD(-1, 0))
	assert.Equal(-1, GCD(0, -1))

	assert.Equal(1, GCD(1, -2))
	assert.Equal(1, GCD(-2, 1))
	assert.Equal(-1, GCD(-1, 2))
	assert.Equal(-1, GCD(2, -1))

	assert.Equal(-1, GCD(-1, -2))
	assert.Equal(-1, GCD(-2, -1))

	assert.Equal(-9, GCD(-27, -36))
	assert.Equal(3, GCD(3, 6, 9))

	assert.Equal(0, GCD[int]())
	assert.Equal(uint8(0), GCD[uint8]())
}

func TestLCM(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestLCM")

	assert.Equal(1, LCM(1))
	assert.Equal(-1, LCM(-1))
	assert.Equal(-1, LCM(1, -1))
	assert.Equal(1, LCM(-1, 1))
	assert.Equal(1, LCM(1, 1))
	assert.Equal(-1, LCM(-1, -1))
	assert.Equal(2, LCM(1, 2))
	assert.Equal(18, LCM(3, 6, 9))

	assert.Equal(1, LCM[int]())
	assert.Equal(uint8(1), LCM[uint8]())
}

func TestCos(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestCos")

	assert.EqualValues(1, Cos(0))
	assert.EqualValues(-0.448, Cos(90))
	assert.EqualValues(-0.598, Cos(180))
	assert.EqualValues(-1, Cos(math.Pi))
	assert.EqualValues(0, Cos(math.Pi/2))
	assert.EqualValues(0.540302, Cos(1, 6))
	assert.EqualValues(-0.5, Cos(2*math.Pi/3, 6))

	// EqualValues does not see the sign of a zero
	assert.Equal(false, math.Signbit(Cos(3*math.Pi/2)))
}

func TestSin(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestSin")

	assert.EqualValues(0, Sin(0))
	assert.EqualValues(0.894, Sin(90))
	assert.EqualValues(-0.801, Sin(180))
	assert.EqualValues(0, Sin(math.Pi))
	assert.EqualValues(1, Sin(math.Pi/2))
	assert.EqualValues(0.841471, Sin(1, 6))
	assert.EqualValues(0.779688, Sin(1e16, 6))
	assert.EqualValues(0.270025987383, Sin(-93.97435958634914, 12))

	// EqualValues does not see the sign of a zero
	assert.Equal(false, math.Signbit(Sin(2*math.Pi)))
	assert.Equal(false, math.Signbit(Sin(-math.Pi)))
}

func TestLog(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestLog")

	assert.EqualValues(3, Log(8, 2))
	assert.EqualValues(3, TruncRound(Log(27, 3), 0))
	assert.EqualValues(2.32, TruncRound(Log(5, 2), 2))
}

func TestAbs(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestAbs")

	assert.Equal(0, Abs(0))
	assert.Equal(1, Abs(-1))

	assert.Equal(0.1, Abs(-0.1))

	assert.Equal(int64(1), Abs(int64(-1)))
	assert.Equal(float32(1), Abs(float32(-1)))
	assert.Equal(math.Inf(1), Abs(math.Inf(-1)))
}

func TestDiv(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestDiv")

	assert.Equal(float64(2), Div(4, 2))
	assert.Equal(2.5, Div(5, 2))
	assert.Equal(0.5, Div(1, 2))
	assert.Equal(0.5, Div(1, 2))
	assert.Equal(math.Inf(1), Div(8, 0))
	assert.Equal(math.Inf(-1), Div(-8, 0))
	assert.Equal(true, math.IsNaN(Div(0, 0)))
}

func TestVariance(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestVariance")

	testIntNumbers := []struct {
		numbers  []int
		expected float64
	}{
		{[]int{0}, 0},
		{[]int{1, 1, 1}, 0},
		{[]int{1, 2, 3, 4}, 1.25},
		{[]int{1, 2, 3, 4, 5}, 2.0},
	}

	for _, tt := range testIntNumbers {
		assert.Equal(tt.expected, TruncRound(Variance(tt.numbers), 2))
	}

	testFloatNumbers := []struct {
		numbers  []float64
		expected float64
	}{
		{[]float64{0}, 0},
		{[]float64{1, 1, 1}, 0},
		{[]float64{1.1, 2.2, 3.3, 4.4}, 1.51},
	}

	for _, tt := range testFloatNumbers {
		assert.Equal(tt.expected, TruncRound(Variance(tt.numbers), 2))
	}
}

func TestStdDev(t *testing.T) {

	t.Parallel()

	assert := internal.NewAssert(t, "TestStdDev")

	testIntNumbers := []struct {
		numbers  []int
		expected float64
	}{
		{[]int{0}, 0},
		{[]int{1, 1, 1}, 0},
		{[]int{1, 2, 3, 4}, 1.118},
		{[]int{1, 2, 3, 4, 5}, 1.414},
	}

	for _, tt := range testIntNumbers {
		assert.Equal(tt.expected, TruncRound(StdDev(tt.numbers), 3))
	}

	testFloatNumbers := []struct {
		numbers  []float64
		expected float64
	}{
		{[]float64{0}, 0},
		{[]float64{1, 1, 1}, 0},
		{[]float64{1.1, 2.2, 3.3, 4.4}, 1.229},
	}

	for _, tt := range testFloatNumbers {
		assert.Equal(tt.expected, TruncRound(StdDev(tt.numbers), 3))
	}
}

func TestPermutation(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestPermutation")

	tests := []struct {
		n        uint
		k        uint
		expected uint
	}{
		{1, 1, 1},
		{1, 0, 1},
		{0, 1, 0},
		{0, 0, 1},
		{3, 2, 6},
		{4, 2, 12},
	}

	for _, tt := range tests {
		assert.Equal(tt.expected, Permutation(tt.n, tt.k))
	}
}

func TestCombination(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestCombination")

	tests := []struct {
		n        uint
		k        uint
		expected uint
	}{
		{1, 1, 1},
		{1, 0, 1},
		{0, 1, 0},
		{0, 0, 1},
		{3, 2, 3},
		{4, 2, 6},
		{5, 6, 0},
		{5, 5, 1},
		{5, 0, 1},
		{21, 10, 352716},
		{34, 17, 2333606220},
	}

	for _, tt := range tests {
		assert.Equal(tt.expected, Combination(tt.n, tt.k))
	}
}

func TestCombinationLarge(t *testing.T) {
	t.Parallel()

	if bits.UintSize < 64 {
		t.Skip("the expected values do not fit in a 32-bit uint")
	}

	assert := internal.NewAssert(t, "TestCombinationLarge")

	tests := []struct {
		n        uint
		k        uint
		expected uint64
	}{
		{40, 20, 137846528820},
		{60, 30, 118264581564861424},
		{62, 31, 465428353255261088},
		{64, 32, 1832624140942590534},
	}

	for _, tt := range tests {
		assert.Equal(tt.expected, uint64(Combination(tt.n, tt.k)))
	}
}

package mathutil

import (
	"math"
	"strconv"
	"strings"
	"testing"
)

// go test -fuzz=Fuzz -fuzztime=10s ./mathutil

// fuzzPrecision maps an arbitrary fuzz input to a decimal precision in [-6, 12].
func fuzzPrecision(n int) int {
	return int(uint(n)%19) - 6
}

// fuzzTolerance returns a small margin for comparing float64 results of
// magnitude around x against a step of 10^-n.
func fuzzTolerance(x float64, n int) float64 {
	return 4*math.Abs(x)*1e-15 + math.Pow(10, -float64(n))*1e-9
}

func checkFloorCeil(t *testing.T, x float64, n int, floor, ceil float64) {
	t.Helper()

	if math.IsNaN(x) {
		if !math.IsNaN(floor) || !math.IsNaN(ceil) {
			t.Fatalf("FloorToFloat/CeilToFloat(NaN, %d) = %v/%v, want NaN", n, floor, ceil)
		}
		return
	}
	if math.IsInf(x, 0) {
		if floor != x || ceil != x {
			t.Fatalf("FloorToFloat/CeilToFloat(%v, %d) = %v/%v, want %v", x, n, floor, ceil, x)
		}
		return
	}

	// floor <= x <= ceil
	if floor > x {
		t.Fatalf("FloorToFloat(%v, %d) = %v, greater than input", x, n, floor)
	}
	if ceil < x {
		t.Fatalf("CeilToFloat(%v, %d) = %v, less than input", x, n, ceil)
	}

	// both results are within one unit of the n-th decimal place of x
	unit := math.Pow(10, -float64(n))
	tol := fuzzTolerance(x, n)
	if x-floor > unit+tol {
		t.Fatalf("FloorToFloat(%v, %d) = %v, more than %v below input", x, n, floor, unit)
	}
	if ceil-x > unit+tol {
		t.Fatalf("CeilToFloat(%v, %d) = %v, more than %v above input", x, n, ceil, unit)
	}
	if ceil-floor > unit+tol {
		t.Fatalf("CeilToFloat(%v, %d) - FloorToFloat(%v, %d) = %v, more than %v", x, n, x, n, ceil-floor, unit)
	}

	// a value that already has at most n decimal places is left unchanged
	if floor == x && ceil != x {
		t.Fatalf("FloorToFloat(%v, %d) = input but CeilToFloat = %v", x, n, ceil)
	}
	if ceil == x && floor != x {
		t.Fatalf("CeilToFloat(%v, %d) = input but FloorToFloat = %v", x, n, floor)
	}

	// rounding again to the same precision is a no-op
	if got := FloorToFloat(floor, n); got != floor {
		t.Fatalf("FloorToFloat(FloorToFloat(%v, %d), %d) = %v, want %v", x, n, n, got, floor)
	}
	if got := CeilToFloat(ceil, n); got != ceil {
		t.Fatalf("CeilToFloat(CeilToFloat(%v, %d), %d) = %v, want %v", x, n, n, got, ceil)
	}

	// floor(-x) == -ceil(x)
	if got := FloorToFloat(-x, n); got != -ceil {
		t.Fatalf("FloorToFloat(%v, %d) = %v, want %v", -x, n, got, -ceil)
	}
}

func FuzzFloorCeilToFloat(f *testing.F) {
	f.Add(4.35, 2)
	f.Add(-0.07, 2)
	f.Add(3.14159, 3)
	f.Add(1.1, 1)
	f.Add(149.0, -1)
	f.Add(0.0, 0)
	f.Add(1e300, 2)
	f.Add(5e-324, 8)
	f.Add(math.Inf(1), 2)
	f.Add(math.NaN(), 2)

	f.Fuzz(func(t *testing.T, x float64, n int) {
		n = fuzzPrecision(n)
		checkFloorCeil(t, x, n, FloorToFloat(x, n), CeilToFloat(x, n))
	})
}

func FuzzRoundToFloat(f *testing.F) {
	f.Add(1.005, 2)
	f.Add(0.285, 2)
	f.Add(-2.5, 0)
	f.Add(149.0, -1)
	f.Add(1.23, 12)
	f.Add(1e300, 2)
	f.Add(5e-324, 8)
	f.Add(math.Inf(1), 2)
	f.Add(math.NaN(), 2)

	f.Fuzz(func(t *testing.T, x float64, n int) {
		n = fuzzPrecision(n)
		got := RoundToFloat(x, n)

		if math.IsNaN(x) || math.IsInf(x, 0) {
			if !(math.IsNaN(x) && math.IsNaN(got)) && got != x {
				t.Fatalf("RoundToFloat(%v, %d) = %v, want %v", x, n, got, x)
			}
			return
		}

		// the result is the floor or the ceil at the same precision
		if floor, ceil := FloorToFloat(x, n), CeilToFloat(x, n); got != floor && got != ceil {
			t.Fatalf("RoundToFloat(%v, %d) = %v, want %v or %v", x, n, got, floor, ceil)
		}

		// rounding again to the same precision is a no-op
		if again := RoundToFloat(got, n); again != got {
			t.Fatalf("RoundToFloat(RoundToFloat(%v, %d), %d) = %v, want %v", x, n, n, again, got)
		}

		// halves round away from zero, so the result is symmetric
		if neg := RoundToFloat(-x, n); neg != -got {
			t.Fatalf("RoundToFloat(%v, %d) = %v, want %v", -x, n, neg, -got)
		}
	})
}

func FuzzFloorCeilToFloat32(f *testing.F) {
	f.Add(float32(0.29), 2)
	f.Add(float32(4.35), 2)
	f.Add(float32(-1.005), 2)
	f.Add(float32(1e30), 3)

	f.Fuzz(func(t *testing.T, x float32, n int) {
		n = fuzzPrecision(n)
		floor := FloorToFloat(x, n)
		ceil := CeilToFloat(x, n)

		// float32 inputs are rounded using their shortest float32 decimal form
		v, err := strconv.ParseFloat(strconv.FormatFloat(float64(x), 'f', -1, 32), 64)
		if err != nil {
			t.Fatalf("parse float32 %v: %v", x, err)
		}
		if math.IsInf(float64(x), 0) || math.IsNaN(float64(x)) {
			v = float64(x)
		}
		checkFloorCeil(t, v, n, floor, ceil)
	})
}

func FuzzFloorCeilToFloatInt(f *testing.F) {
	f.Add(int64(149), -1)
	f.Add(int64(-149), -1)
	f.Add(int64(42), 2)
	f.Add(int64(math.MaxInt64), -3)
	f.Add(int64(math.MinInt64), 0)

	f.Fuzz(func(t *testing.T, x int64, n int) {
		n = fuzzPrecision(n)
		floor := FloorToFloat(x, n)
		ceil := CeilToFloat(x, n)

		if n >= 0 {
			// integers have no fractional part to remove
			if floor != float64(x) || ceil != float64(x) {
				t.Fatalf("FloorToFloat/CeilToFloat(%d, %d) = %v/%v, want %v", x, n, floor, ceil, float64(x))
			}
			return
		}

		// with a negative precision the results are the multiples of 10^-n around x
		if math.Abs(float64(x)) >= 1<<53 {
			if floor > float64(x) || ceil < float64(x) {
				t.Fatalf("FloorToFloat/CeilToFloat(%d, %d) = %v/%v, not around %d", x, n, floor, ceil, x)
			}
			return
		}
		unit := int64(math.Pow(10, float64(-n)))
		fl, cl := x/unit, x/unit
		if x%unit != 0 {
			if x < 0 {
				fl--
			} else {
				cl++
			}
		}
		if floor != float64(fl*unit) || ceil != float64(cl*unit) {
			t.Fatalf("FloorToFloat/CeilToFloat(%d, %d) = %v/%v, want %d/%d", x, n, floor, ceil, fl*unit, cl*unit)
		}
	})
}

func FuzzFloorCeilToString(f *testing.F) {
	f.Add(4.35, 2)
	f.Add(-0.07, 2)
	f.Add(3.14159, 3)
	f.Add(0.0, 0)
	f.Add(1e-9, 5)

	f.Fuzz(func(t *testing.T, x float64, n int) {
		n = int(uint(n) % 13)

		floorStr := FloorToString(x, n)
		ceilStr := CeilToString(x, n)

		// the string forms match the float forms formatted with n decimals
		if want := strconv.FormatFloat(FloorToFloat(x, n), 'f', n, 64); floorStr != want {
			t.Fatalf("FloorToString(%v, %d) = %q, want %q", x, n, floorStr, want)
		}
		if want := strconv.FormatFloat(CeilToFloat(x, n), 'f', n, 64); ceilStr != want {
			t.Fatalf("CeilToString(%v, %d) = %q, want %q", x, n, ceilStr, want)
		}
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return
		}

		// exactly n digits after the decimal point
		for _, s := range []string{floorStr, ceilStr} {
			dot := strings.IndexByte(s, '.')
			if n == 0 && dot != -1 || n > 0 && len(s)-dot-1 != n {
				t.Fatalf("FloorToString/CeilToString(%v, %d) = %q, want %d decimal places", x, n, s, n)
			}
		}
	})
}

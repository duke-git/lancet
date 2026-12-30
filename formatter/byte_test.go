package formatter

import (
	"math"
	"testing"

	"github.com/duke-git/lancet/v2/internal"
)

func TestDecimalBytes(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestDecimalBytes")

	assert.Equal("1KB", DecimalBytes(1000))
	assert.Equal("1.024KB", DecimalBytes(1024))
	assert.Equal("1.2346MB", DecimalBytes(1234567))
	assert.Equal("1.235MB", DecimalBytes(1234567, 3))
	assert.Equal("1.123GB", DecimalBytes(float64(1.123*unitGB)))
	assert.Equal("2.123TB", DecimalBytes(float64(2.123*unitTB)))
	assert.Equal("3.123PB", DecimalBytes(float64(3.123*unitPB)))
	assert.Equal("4.123EB", DecimalBytes(float64(4.123*unitEB)))
	assert.Equal("1EB", DecimalBytes(float64(1000*unitPB)))
	assert.Equal("62MB", DecimalBytes(61812496, 0))
	assert.Equal("61.8MB", DecimalBytes(61812496, 1))
	assert.Equal("401MB", DecimalBytes(401000000))
	assert.Equal("401MB", DecimalBytes(401000000, 0))
	assert.Equal("4MB", DecimalBytes(4010000, 0))

	assert.Equal("4MB", DecimalBytes(4000000, 0))
	assert.Equal("4MB", DecimalBytes(4000000, 1))

	assert.Equal("1MB", DecimalBytes(999999, 2))
	assert.Equal("1GB", DecimalBytes(999999999, 2))
	assert.Equal("999.99KB", DecimalBytes(999990, 2))
}

func TestBinaryBytes(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestBinaryBytes")

	assert.Equal("1KiB", BinaryBytes(1024))
	assert.Equal("1MiB", BinaryBytes(1024*1024))
	assert.Equal("1.1774MiB", BinaryBytes(1234567))
	assert.Equal("1.18MiB", BinaryBytes(1234567, 2))

	assert.Equal("10KiB", BinaryBytes(10240, 0))
	assert.Equal("10KiB", BinaryBytes(10240, 1))
	assert.Equal("10KiB", BinaryBytes(10240, 2))

	assert.Equal("1MiB", BinaryBytes(1048575, 2))
	assert.Equal("1023.99KiB", BinaryBytes(1048566, 2))
}

func TestParseDecimalBytes(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestParseDecimalBytes")

	cases := map[string]uint64{
		"12":      uint64(12),
		"12 k":    uint64(12000),
		"12 kb":   uint64(12000),
		"12kb":    uint64(12000),
		"12k":     uint64(12000),
		"12K":     uint64(12000),
		"12KB":    uint64(12000),
		"12 K":    uint64(12000),
		"12 KB":   uint64(12000),
		"12 Kb":   uint64(12000),
		"12 kB":   uint64(12000),
		"12.2 KB": uint64(12200),
	}

	for k, v := range cases {
		result, err := ParseDecimalBytes(k)
		assert.Equal(v, result)
		assert.IsNil(err)
	}

	_, err := ParseDecimalBytes("12 AB")
	assert.IsNotNil(err)
}

func TestParseBinaryBytes(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestParseBinaryBytes")

	cases := map[string]uint64{
		"12":       uint64(12),
		"12b":      uint64(12),
		"12B":      uint64(12),
		"12 B":     uint64(12),
		"12 ki":    uint64(12288),
		"12 kib":   uint64(12288),
		"12kib":    uint64(12288),
		"12ki":     uint64(12288),
		"12KI":     uint64(12288),
		"12KIB":    uint64(12288),
		"12KiB":    uint64(12288),
		"12 Ki":    uint64(12288),
		"12 KiB":   uint64(12288),
		"12 Kib":   uint64(12288),
		"12 kiB":   uint64(12288),
		"12.2 KiB": uint64(12492),
	}

	for k, v := range cases {
		result, err := ParseBinaryBytes(k)
		assert.Equal(v, result)
		assert.IsNil(err)
	}

	_, err := ParseDecimalBytes("12 AB")
	assert.IsNotNil(err)

	// BinaryBytes writes sizes below 1KiB with the "B" unit
	for _, size := range []uint64{0, 1, 512, 1023} {
		result, err := ParseBinaryBytes(BinaryBytes(float64(size)))
		assert.Equal(size, result)
		assert.IsNil(err)
	}
}

func TestParseBytesPrecision(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		parse   func(string) (uint64, error)
		input   string
		want    uint64
		wantErr bool
	}{
		{ParseDecimalBytes, "1.001 KB", 1001, false},
		{ParseBinaryBytes, ".5 KiB", 512, false},
		{ParseDecimalBytes, "1.2.3 KB", 0, true},
		{ParseDecimalBytes, "9,007,199,254,740,993 B", 9007199254740993, false},
		{ParseBinaryBytes, "0.1 EiB", 115292150460684697, false},
		{ParseBinaryBytes, "0.9999999999999999999 KiB", 1023, false},
		{ParseBinaryBytes, "18446744073709551614 B", math.MaxUint64 - 1, false},
		{ParseDecimalBytes, "18446744073709551615", math.MaxUint64, false},
		{ParseDecimalBytes, "18.4467440737095516159 EB", math.MaxUint64, false},
		{ParseDecimalBytes, "18446744073709551616", 0, true},
		{ParseDecimalBytes, "18.446744073709551616 EB", 0, true},
		{ParseBinaryBytes, "16 EiB", 0, true},
	} {
		got, err := tc.parse(tc.input)
		if got != tc.want || (err != nil) != tc.wantErr {
			t.Errorf("%q: got %d, %v; want %d, error %v", tc.input, got, err, tc.want, tc.wantErr)
		}
	}
}

func TestDecimalAndBinaryBytesNegative(t *testing.T) {
	t.Parallel()
	assert := internal.NewAssert(t, "TestDecimalAndBinaryBytesNegative")
	assert.Equal("-1.5KB", DecimalBytes(-1500))
	assert.Equal("-1MB", DecimalBytes(-999999, 2))
	assert.Equal("-999.99KB", DecimalBytes(-999990, 2))
	assert.Equal("-2KiB", BinaryBytes(-2048))
	assert.Equal("-1MiB", BinaryBytes(-1048575, 2))
	assert.Equal("-0.5B", DecimalBytes(-0.5))
}

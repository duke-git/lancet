package slice

import (
	"fmt"
	"reflect"
	"testing"
	"time"
)

func TestConcurrentThreadLimits(t *testing.T) {
	values := []int{4, 1, 6, 2, 4}
	for _, workers := range []int{0, -1, 1, 2, 10} {
		t.Run(fmt.Sprint(workers), func(t *testing.T) {
			mapped := MapConcurrent(values, func(i, v int) int { return i + v }, workers)
			if !reflect.DeepEqual(mapped, []int{4, 2, 8, 5, 8}) {
				t.Errorf("MapConcurrent returned %v", mapped)
			}
			filtered := FilterConcurrent(values, func(i, v int) bool { return i%2 == 0 && v > 3 }, workers)
			if !reflect.DeepEqual(filtered, []int{4, 6, 4}) {
				t.Errorf("FilterConcurrent returned %v", filtered)
			}
		})
	}
}

func TestFilterConcurrentKeepsInputOrder(t *testing.T) {
	release := make(chan struct{})
	got := FilterConcurrent([]int{7, 5, 3}, func(i, v int) bool {
		switch i {
		case 0:
			// Hold the first worker until the second has finished index 1.
			select {
			case <-release:
			case <-time.After(5 * time.Second):
				t.Error("second worker did not reach index 2")
			}
		case 2:
			close(release)
		}
		return v > 3
	}, 2)
	if !reflect.DeepEqual(got, []int{7, 5}) {
		t.Fatalf("FilterConcurrent returned %v, want [7 5]", got)
	}
}

func TestFilterConcurrentKeepsEvaluatedValues(t *testing.T) {
	values := []int{4, 3, 1, 8}
	got := FilterConcurrent(values, func(i, v int) bool {
		values[i] = 0
		return v%2 == 0
	}, 2)
	if !reflect.DeepEqual(got, []int{4, 8}) {
		t.Fatalf("FilterConcurrent returned %v, want [4 8]", got)
	}
}

func BenchmarkConcurrentSlice(b *testing.B) {
	for _, n := range []int{16, 4096} {
		values := make([]int, n)
		b.Run(fmt.Sprintf("Map/%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				MapConcurrent(values, func(i, v int) int { return i + v }, 4)
			}
		})
		b.Run(fmt.Sprintf("Filter/%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				FilterConcurrent(values, func(i, v int) bool { return (i+v)%2 == 0 }, 4)
			}
		})
	}
}

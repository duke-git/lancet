package function

import (
	"strings"
	"sync"
	"testing"
	"time"
)

// go test -fuzz=Fuzz -fuzztime=10s .

// ---------- function.go ----------

func FuzzAfter(f *testing.F) {
	f.Add(0, "a")
	f.Add(1, "b")
	f.Add(2, "c")
	f.Add(-1, "d")

	fn := func(s string) string { return s + "!" }

	f.Fuzz(func(t *testing.T, n int, s string) {
		got := After(n, fn)(s)
		if n <= 1 {
			// should invoke fn on the first call
			if got == nil {
				t.Fatalf("After(%d, fn) returned nil, want fn result", n)
			}
			if v := got[0].String(); v != s+"!" {
				t.Fatalf("After(%d, fn)(%q) = %q, want %q", n, s, v, s+"!")
			}
		} else {
			// should not invoke fn until called n times
			if got != nil {
				t.Fatalf("After(%d, fn) returned %v, want nil", n, got)
			}
		}
	})
}

func FuzzBefore(f *testing.F) {
	f.Add(0, "a")
	f.Add(1, "b")
	f.Add(3, "c")
	f.Add(-2, "d")

	fn := func(s string) string { return s + "!" }

	f.Fuzz(func(t *testing.T, n int, s string) {
		got := Before(n, fn)(s)
		if n > 0 {
			if got == nil {
				t.Fatalf("Before(%d, fn) returned nil, want fn result", n)
			}
			if v := got[0].String(); v != s+"!" {
				t.Fatalf("Before(%d, fn)(%q) = %q, want %q", n, s, v, s+"!")
			}
		} else {
			if got != nil {
				t.Fatalf("Before(%d, fn) returned %v, want nil", n, got)
			}
		}
	})
}

func FuzzCurryFnNew(f *testing.F) {
	f.Add(int64(1), int64(2))
	f.Add(int64(0), int64(0))
	f.Add(int64(-5), int64(7))

	var add CurryFn[int64] = func(values ...int64) int64 {
		return values[0] + values[1]
	}

	f.Fuzz(func(t *testing.T, a, b int64) {
		if got := add.New(a)(b); got != a+b {
			t.Fatalf("add.New(%d)(%d) = %d, want %d", a, b, got, a+b)
		}
	})
}

func FuzzCompose(f *testing.F) {
	f.Add("aBc")
	f.Add("")
	f.Add("XYZ")

	toUpper := func(strs ...string) string { return strings.ToUpper(strs[0]) }
	toLower := func(strs ...string) string { return strings.ToLower(strs[0]) }

	f.Fuzz(func(t *testing.T, s string) {
		// single function compose
		if got := Compose(toUpper)(s); got != strings.ToUpper(s) {
			t.Fatalf("Compose(toUpper)(%q) = %q, want %q", s, got, strings.ToUpper(s))
		}
		// compose from right to left: toUpper(toLower(s))
		if got := Compose(toUpper, toLower)(s); got != strings.ToUpper(strings.ToLower(s)) {
			t.Fatalf("Compose(toUpper, toLower)(%q) = %q, want %q", s, got, strings.ToUpper(strings.ToLower(s)))
		}
	})
}

func FuzzDelay(f *testing.F) {
	f.Add("hello")
	f.Add("")

	f.Fuzz(func(t *testing.T, s string) {
		var (
			mu    sync.Mutex
			got   string
			calls int
		)
		fn := func(v string) {
			mu.Lock()
			defer mu.Unlock()
			got = v
			calls++
		}
		Delay(0, fn, s)
		mu.Lock()
		defer mu.Unlock()
		if calls != 1 || got != s {
			t.Fatalf("Delay invoked fn %d times with %q, want 1 time with %q", calls, got, s)
		}
	})
}

func FuzzDebounced(f *testing.F) {
	f.Add(1)
	f.Add(5)

	f.Fuzz(func(t *testing.T, calls int) {
		var (
			mu    sync.Mutex
			count int
		)
		debounced := Debounced(func() {
			mu.Lock()
			defer mu.Unlock()
			count++
		}, 10*time.Millisecond)

		for i := 0; i < calls; i++ {
			debounced()
		}
		time.Sleep(50 * time.Millisecond)

		mu.Lock()
		defer mu.Unlock()
		want := 0
		if calls > 0 {
			want = 1
		}
		if count != want {
			t.Fatalf("Debounced invoked fn %d times after %d calls, want %d", count, calls, want)
		}
	})
}

func FuzzDebounce(f *testing.F) {
	f.Add(1)
	f.Add(5)

	f.Fuzz(func(t *testing.T, calls int) {
		var (
			mu    sync.Mutex
			count int
		)
		debouncedFn, cancelFn := Debounce(func() {
			mu.Lock()
			defer mu.Unlock()
			count++
		}, 10*time.Millisecond)

		for i := 0; i < calls; i++ {
			debouncedFn()
		}
		cancelFn()
		time.Sleep(50 * time.Millisecond)

		mu.Lock()
		defer mu.Unlock()
		if count != 0 {
			t.Fatalf("Debounce invoked fn %d times after cancel, want 0", count)
		}
	})
}

func FuzzThrottle(f *testing.F) {
	f.Add(1)
	f.Add(5)

	f.Fuzz(func(t *testing.T, calls int) {
		var (
			mu    sync.Mutex
			count int
		)
		throttled := Throttle(func() {
			mu.Lock()
			defer mu.Unlock()
			count++
		}, 10*time.Millisecond)

		for i := 0; i < calls; i++ {
			throttled()
		}
		time.Sleep(50 * time.Millisecond)

		mu.Lock()
		defer mu.Unlock()
		if calls <= 0 {
			if count != 0 {
				t.Fatalf("Throttle invoked fn %d times after %d calls, want 0", count, calls)
			}
		} else if count == 0 || count > 2 {
			t.Fatalf("Throttle invoked fn %d times, want at most 2 (once per interval)", count)
		}
	})
}

func FuzzSchedule(f *testing.F) {
	f.Add("*")
	f.Add("")

	f.Fuzz(func(t *testing.T, s string) {
		var (
			mu  sync.Mutex
			got []string
		)
		stop := Schedule(10*time.Millisecond, func(v string) {
			mu.Lock()
			defer mu.Unlock()
			got = append(got, v)
		}, s)
		close(stop)
		time.Sleep(50 * time.Millisecond)

		mu.Lock()
		defer mu.Unlock()
		if len(got) < 1 {
			t.Fatal("Schedule never invoked fn")
		}
		for _, v := range got {
			if v != s {
				t.Fatalf("Schedule invoked fn with %q, want %q", v, s)
			}
		}
	})
}

func FuzzPipeline(f *testing.F) {
	f.Add(int64(2))
	f.Add(int64(0))
	f.Add(int64(-3))

	addOne := func(x int64) int64 { return x + 1 }
	double := func(x int64) int64 { return 2 * x }

	f.Fuzz(func(t *testing.T, x int64) {
		got := Pipeline(addOne, double)(x)
		if want := 2 * (x + 1); got != want {
			t.Fatalf("Pipeline(addOne, double)(%d) = %d, want %d", x, got, want)
		}
	})
}

func FuzzAcceptIf(f *testing.F) {
	f.Add(int64(20))
	f.Add(int64(21))
	f.Add(int64(0))
	f.Add(int64(-1))

	adder := AcceptIf(
		func(x int64) bool { return x > 10 },
		func(x int64) int64 { return x + 1 },
	)

	f.Fuzz(func(t *testing.T, x int64) {
		result, ok := adder(x)
		if x > 10 {
			if !ok || result != x+1 {
				t.Fatalf("AcceptIf(%d) = (%d, %v), want (%d, true)", x, result, ok, x+1)
			}
		} else {
			if ok || result != 0 {
				t.Fatalf("AcceptIf(%d) = (%d, %v), want (0, false)", x, result, ok)
			}
		}
	})
}

// ---------- predicate.go ----------

func FuzzAnd(f *testing.F) {
	f.Add(true, true)
	f.Add(true, false)
	f.Add(false, true)
	f.Add(false, false)

	f.Fuzz(func(t *testing.T, p1, p2 bool) {
		and := And(func(bool) bool { return p1 }, func(bool) bool { return p2 })
		for _, v := range []bool{true, false} {
			if got := and(v); got != (p1 && p2) {
				t.Fatalf("And(p1=%v, p2=%v)(%v) = %v, want %v", p1, p2, v, got, p1 && p2)
			}
		}
	})
}

func FuzzNand(f *testing.F) {
	f.Add(true, true)
	f.Add(true, false)
	f.Add(false, true)
	f.Add(false, false)

	f.Fuzz(func(t *testing.T, p1, p2 bool) {
		nand := Nand(func(bool) bool { return p1 }, func(bool) bool { return p2 })
		for _, v := range []bool{true, false} {
			if got := nand(v); got != !(p1 && p2) {
				t.Fatalf("Nand(p1=%v, p2=%v)(%v) = %v, want %v", p1, p2, v, got, !(p1 && p2))
			}
		}
	})
}

func FuzzNegate(f *testing.F) {
	f.Add(true)
	f.Add(false)

	f.Fuzz(func(t *testing.T, p bool) {
		negate := Negate(func(bool) bool { return p })
		for _, v := range []bool{true, false} {
			if got := negate(v); got != !p {
				t.Fatalf("Negate(p=%v)(%v) = %v, want %v", p, v, got, !p)
			}
		}
	})
}

func FuzzOr(f *testing.F) {
	f.Add(true, true)
	f.Add(true, false)
	f.Add(false, true)
	f.Add(false, false)

	f.Fuzz(func(t *testing.T, p1, p2 bool) {
		or := Or(func(bool) bool { return p1 }, func(bool) bool { return p2 })
		for _, v := range []bool{true, false} {
			if got := or(v); got != (p1 || p2) {
				t.Fatalf("Or(p1=%v, p2=%v)(%v) = %v, want %v", p1, p2, v, got, p1 || p2)
			}
		}
	})
}

func FuzzNor(f *testing.F) {
	f.Add(true, true)
	f.Add(true, false)
	f.Add(false, true)
	f.Add(false, false)

	f.Fuzz(func(t *testing.T, p1, p2 bool) {
		nor := Nor(func(bool) bool { return p1 }, func(bool) bool { return p2 })
		for _, v := range []bool{true, false} {
			if got := nor(v); got != !(p1 || p2) {
				t.Fatalf("Nor(p1=%v, p2=%v)(%v) = %v, want %v", p1, p2, v, got, !(p1 || p2))
			}
		}
	})
}

func FuzzXnor(f *testing.F) {
	f.Add(true, true)
	f.Add(true, false)
	f.Add(false, true)
	f.Add(false, false)

	f.Fuzz(func(t *testing.T, p1, p2 bool) {
		xnor := Xnor(func(bool) bool { return p1 }, func(bool) bool { return p2 })
		for _, v := range []bool{true, false} {
			want := p1 == p2
			if got := xnor(v); got != want {
				t.Fatalf("Xnor(p1=%v, p2=%v)(%v) = %v, want %v", p1, p2, v, got, want)
			}
		}
	})
}

// ---------- watcher.go ----------

func FuzzWatcher(f *testing.F) {
	f.Add("start")
	f.Add("")

	f.Fuzz(func(t *testing.T, _ string) {
		w := NewWatcher()

		// before start/stop, elapsed time is zero
		if got := w.GetElapsedTime(); got != 0 {
			t.Fatalf("GetElapsedTime on new watcher = %v, want 0", got)
		}

		w.Start()
		time.Sleep(time.Millisecond)
		w.Stop()

		if got := w.GetElapsedTime(); got < 0 {
			t.Fatalf("GetElapsedTime after Stop = %v, want >= 0", got)
		}

		w.Reset()
		if got := w.GetElapsedTime(); got != 0 {
			t.Fatalf("GetElapsedTime after Reset = %v, want 0", got)
		}
	})
}

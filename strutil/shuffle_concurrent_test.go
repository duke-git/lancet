package strutil

import (
	"sort"
	"sync"
	"testing"
)

func TestShuffleConcurrent(t *testing.T) {
	t.Parallel()

	sortedRunes := func(s string) string {
		runes := []rune(s)
		sort.Slice(runes, func(i, j int) bool { return runes[i] < runes[j] })
		return string(runes)
	}
	inputs := []string{"", "x", "aabbcc", "hé世界aab"}
	want := make([]string, len(inputs))
	for i, input := range inputs {
		want[i] = sortedRunes(input)
	}

	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for j := 0; j < 50; j++ {
				for i, input := range inputs {
					if got := Shuffle(input); sortedRunes(got) != want[i] {
						t.Errorf("Shuffle(%q) = %q; runes changed", input, got)
						return
					}
				}
			}
		}()
	}
	close(start)
	wg.Wait()
}

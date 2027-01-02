// Copyright 2024 dudaodong@gmail.com. All rights resulterved.
// Use of this source code is governed by MIT license

package slice

import (
	"runtime"
	"sync"
	"sync/atomic"
)

// ForEachConcurrent applies the iteratee function to each item in the slice concurrently.
// Play: https://go.dev/play/p/kT4XW7DKVoV
func ForEachConcurrent[T any](slice []T, iteratee func(index int, item T), numThreads int) {
	sliceLen := len(slice)
	if sliceLen == 0 {
		return
	}

	if numThreads <= 0 {
		numThreads = 1
	}

	var wg sync.WaitGroup

	chunkSize := (sliceLen + numThreads - 1) / numThreads

	for i := 0; i < numThreads; i++ {
		start := i * chunkSize
		end := start + chunkSize

		if start >= sliceLen {
			break
		}

		if end > sliceLen {
			end = sliceLen
		}

		wg.Add(1)
		go func(start, end int) {
			defer wg.Done()

			for j := start; j < end; j++ {
				iteratee(j, slice[j])
			}
		}(start, end)
	}

	wg.Wait()
}

// MapConcurrent applies the iteratee concurrently and returns results in input order.
// Non-positive numThreads values use one worker.
// Play: https://go.dev/play/p/H1ehfPkPen0
func MapConcurrent[T any, U any](slice []T, iteratee func(index int, item T) U, numThreads int) []U {
	result := make([]U, len(slice))
	if len(slice) == 0 {
		return result
	}
	if numThreads <= 0 {
		numThreads = 1
	} else if numThreads > len(slice) {
		numThreads = len(slice)
	}

	// Let an idle worker take the next index even if an earlier item is slow.
	var next uint64
	var wg sync.WaitGroup
	wg.Add(numThreads)
	for worker := 0; worker < numThreads; worker++ {
		go func() {
			defer wg.Done()
			for {
				i := atomic.AddUint64(&next, 1) - 1
				if i >= uint64(len(slice)) {
					return
				}
				result[i] = iteratee(int(i), slice[i])
			}
		}()
	}
	wg.Wait()
	return result
}

// ReduceConcurrent reduces the slice to a single value by applying the reducer function to each item in the slice concurrently.
// The slice is reduced in chunks that are then combined in order, so the reducer should be associative.
// Play: https://go.dev/play/p/Tjwe6OtaG07
func ReduceConcurrent[T any](slice []T, initial T, reducer func(index int, item T, agg T) T, numThreads int) T {
	if numThreads <= 0 {
		numThreads = 1
	}

	var wg sync.WaitGroup
	var mu sync.Mutex

	sliceLen := len(slice)
	chunkSize := (sliceLen + numThreads - 1) / numThreads
	results := make([]T, numThreads)
	chunks := 0

	for i := 0; i < numThreads; i++ {
		start := i * chunkSize
		end := start + chunkSize
		if end > sliceLen {
			end = sliceLen
		}
		if start >= end {
			break
		}
		chunks++

		wg.Add(1)
		go func(i, start, end int) {
			defer wg.Done()
			// Reduce the chunk on its own; initial is applied once below.
			tempResult := slice[start]
			for j := start + 1; j < end; j++ {
				tempResult = reducer(j, slice[j], tempResult)
			}
			mu.Lock()
			results[i] = tempResult
			mu.Unlock()
		}(i, start, end)
	}

	wg.Wait()

	result := initial
	for i, r := range results[:chunks] {
		result = reducer(i, r, result)
	}

	return result
}

// FilterConcurrent evaluates predicate concurrently and returns matches in input order.
// Non-positive numThreads values use one worker.
// Play: https://go.dev/play/p/t_pkwerIRVx
func FilterConcurrent[T any](slice []T, predicate func(index int, item T) bool, numThreads int) []T {
	// Keep the value the predicate saw, even if it changed slice[i].
	matches := MapConcurrent(slice, func(i int, item T) *T {
		if !predicate(i, item) {
			return nil
		}
		match := item
		return &match
	}, numThreads)
	result := make([]T, 0, len(matches)-Count(matches, nil))
	for _, match := range matches {
		if match != nil {
			result = append(result, *match)
		}
	}
	return result
}

// UniqueByConcurrent removes duplicate elements from the slice by parallel
// The comparator function is used to compare the elements
// The numThreads parameter specifies the number of threads to use
// If numThreads is less than or equal to 0, it will be set to 1
// The comparator function should return true if the two elements are equal
// Play: https://go.dev/play/p/wXZ7LcYRMGL
func UniqueByConcurrent[T comparable](slice []T, comparator func(item T, other T) bool, numThreads int) []T {
	if len(slice) == 0 {
		return []T{}
	}

	if numThreads <= 0 {
		numThreads = 1
	} else if numThreads > len(slice) {
		numThreads = len(slice)
	}

	maxThreads := runtime.NumCPU()
	if numThreads > maxThreads {
		numThreads = maxThreads
	}

	removeDuplicate := func(items []T, comparator func(item T, other T) bool) []T {
		var result []T
		for _, item := range items {
			seen := false
			for _, r := range result {
				if comparator(item, r) {
					seen = true
					break
				}
			}
			if !seen {
				result = append(result, item)
			}
		}
		return result
	}

	chunkSize := (len(slice) + numThreads - 1) / numThreads

	chunks := make([][]T, 0, numThreads)
	for i := 0; i < len(slice); i += chunkSize {
		end := i + chunkSize
		if end > len(slice) {
			end = len(slice)
		}
		chunks = append(chunks, slice[i:end])
	}

	resultCh := make(chan resultChunk[T], numThreads)
	var wg sync.WaitGroup

	for i, chunk := range chunks {
		wg.Add(1)
		go func(index int, chunk []T) {
			defer wg.Done()
			resultCh <- resultChunk[T]{index, removeDuplicate(chunk, comparator)}
		}(i, chunk)
	}

	go func() {
		wg.Wait()
		close(resultCh)
	}()

	results := make([][]T, len(chunks))
	for r := range resultCh {
		results[r.index] = r.data
	}

	result := []T{}

	for _, chunk := range results {
		// Items of one chunk are already unique, compare them with the previous chunks only.
		duplicated := make([]bool, len(chunk))
		for i := range chunks {
			wg.Add(1)
			go func(start int, chunk, previous []T) {
				defer wg.Done()
				for j := start; j < len(chunk); j += len(chunks) {
					for _, r := range previous {
						if comparator(chunk[j], r) {
							duplicated[j] = true
							break
						}
					}
				}
			}(i, chunk, result)
		}
		wg.Wait()

		for i, item := range chunk {
			if !duplicated[i] {
				result = append(result, item)
			}
		}
	}

	return result
}

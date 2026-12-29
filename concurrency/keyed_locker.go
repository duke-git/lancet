// Copyright 2025 dudaodong@gmail.com. All rights reserved.
// Use of this source code is governed by MIT license

// Package concurrency contain some functions to support concurrent programming. eg, goroutine, channel, locker.
package concurrency

import (
	"context"
	"sync"
	"sync/atomic"
	"time"
)

// KeyedLocker is a simple implementation of a keyed locker that allows for non-blocking lock acquisition.
type KeyedLocker[K comparable] struct {
	mu    sync.Mutex
	locks map[K]*lockEntry
	ttl   time.Duration
}

type lockEntry struct {
	mu  sync.Mutex
	ref int // guarded by KeyedLocker.mu
}

// NewKeyedLocker creates a new KeyedLocker with the specified TTL for lock expiration.
// The TTL is used to automatically release locks that are no longer held.
// Play: https://go.dev/play/p/GzeyC33T5rw
func NewKeyedLocker[K comparable](ttl time.Duration) *KeyedLocker[K] {
	return &KeyedLocker[K]{locks: make(map[K]*lockEntry), ttl: ttl}
}

// Do acquires a lock for the specified key and executes the provided function.
// It returns an error if the context is canceled before the function completes.
// Play: https://go.dev/play/p/GzeyC33T5rw
func (l *KeyedLocker[K]) Do(ctx context.Context, key K, fn func()) error {
	entry := l.acquire(key)

	done := make(chan struct{})

	go func() {
		// The entry must stay in use until fn returns, even if the context is done earlier.
		defer l.release(entry, key)

		entry.mu.Lock()
		defer entry.mu.Unlock()

		select {
		case <-ctx.Done():
			// done stays open: fn did not run, so the caller must get ctx.Err().
			return
		default:
			fn()
		}
		close(done)
	}()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-done:
		return nil
	}
}

// acquire tries to acquire a lock for the specified key.
func (l *KeyedLocker[K]) acquire(key K) *lockEntry {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.locks == nil {
		l.locks = make(map[K]*lockEntry)
	}

	entry, ok := l.locks[key]
	if !ok {
		entry = &lockEntry{}
		l.locks[key] = entry
	}
	entry.ref++

	return entry
}

func (l *KeyedLocker[K]) release(entry *lockEntry, key K) {
	l.mu.Lock()
	defer l.mu.Unlock()

	entry.ref--
	if entry.ref == 0 {
		delete(l.locks, key)
	}
}

// RWKeyedLocker is a read-write version of KeyedLocker.
type RWKeyedLocker[K comparable] struct {
	mu    sync.Mutex
	locks map[K]*rwLockEntry
	ttl   time.Duration
}

type rwLockEntry struct {
	mu    sync.RWMutex
	ref   int         // guarded by RWKeyedLocker.mu
	timer *time.Timer // guarded by RWKeyedLocker.mu
}

// NewRWKeyedLocker creates a new RWKeyedLocker with the specified TTL for lock expiration.
// The TTL is used to automatically release locks that are no longer held.
// Play: https://go.dev/play/p/CkaJWWwZm9
func NewRWKeyedLocker[K comparable](ttl time.Duration) *RWKeyedLocker[K] {
	return &RWKeyedLocker[K]{locks: make(map[K]*rwLockEntry), ttl: ttl}
}

// RLock acquires a read lock for the specified key and executes the provided function.
// It returns an error if the context is canceled before the function completes.
// Play: https://go.dev/play/p/ZrCr8sMo77T
func (l *RWKeyedLocker[K]) RLock(ctx context.Context, key K, fn func()) error {
	entry := l.acquire(key)

	done := make(chan struct{})

	go func() {
		// The entry must stay in use until fn returns, even if the context is done earlier.
		defer l.release(entry, key)

		entry.mu.RLock()
		defer entry.mu.RUnlock()

		select {
		case <-ctx.Done():
			// done stays open: fn did not run, so the caller must get ctx.Err().
			return
		default:
			fn()
		}
		close(done)
	}()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-done:
		return nil
	}
}

// Lock acquires a write lock for the specified key and executes the provided function.
// It returns an error if the context is canceled before the function completes.
// Play: https://go.dev/play/p/WgAcXbOPKGk
func (l *RWKeyedLocker[K]) Lock(ctx context.Context, key K, fn func()) error {
	entry := l.acquire(key)

	done := make(chan struct{})

	go func() {
		// The entry must stay in use until fn returns, even if the context is done earlier.
		defer l.release(entry, key)

		entry.mu.Lock()
		defer entry.mu.Unlock()

		select {
		case <-ctx.Done():
			// done stays open: fn did not run, so the caller must get ctx.Err().
			return
		default:
			fn()
		}
		close(done)
	}()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-done:
		return nil
	}
}

// acquire tries to acquire a read lock for the specified key.
func (l *RWKeyedLocker[K]) acquire(key K) *rwLockEntry {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.locks == nil {
		l.locks = make(map[K]*rwLockEntry)
	}

	entry, ok := l.locks[key]
	if !ok {
		entry = &rwLockEntry{}
		l.locks[key] = entry
	}
	entry.ref++

	if entry.timer != nil {
		entry.timer.Stop()
		entry.timer = nil
	}

	return entry
}

func (l *RWKeyedLocker[K]) release(entry *rwLockEntry, key K) {
	l.mu.Lock()
	defer l.mu.Unlock()

	entry.ref--
	if entry.ref > 0 {
		return
	}

	entry.timer = time.AfterFunc(l.ttl, func() {
		l.mu.Lock()
		defer l.mu.Unlock()

		// A timer that fires while the entry is acquired again can't be stopped anymore.
		if entry.ref == 0 && l.locks[key] == entry {
			delete(l.locks, key)
		}
	})
}

// TryKeyedLocker is a non-blocking version of KeyedLocker.
// It allows for trying to acquire a lock without blocking if the lock is already held.
type TryKeyedLocker[K comparable] struct {
	mu    sync.Mutex
	locks map[K]*casMutex
}

// NewTryKeyedLocker creates a new TryKeyedLocker.
// Play: https://go.dev/play/p/VG9qLvyetE2
func NewTryKeyedLocker[K comparable]() *TryKeyedLocker[K] {
	return &TryKeyedLocker[K]{locks: make(map[K]*casMutex)}
}

// TryLock tries to acquire a lock for the specified key.
// It returns true if the lock was acquired, false otherwise.
// Play: https://go.dev/play/p/VG9qLvyetE2
func (l *TryKeyedLocker[K]) TryLock(key K) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	lock, ok := l.locks[key]
	if !ok {
		lock = &casMutex{}
		l.locks[key] = lock
	}

	// TryLock must run while l.mu is held. Otherwise Unlock can delete this entry
	// from the map before the lock is taken, and a later TryLock for the same key
	// would create a second entry and succeed while this one is still held.
	return lock.TryLock()
}

// Unlock releases the lock for the specified key.
// Play: https://go.dev/play/p/VG9qLvyetE2
func (l *TryKeyedLocker[K]) Unlock(key K) {
	l.mu.Lock()
	defer l.mu.Unlock()

	lock, ok := l.locks[key]
	if ok {
		lock.Unlock()
		if lock.lock == 0 {
			delete(l.locks, key)
		}
	}
}

// casMutex is a simple mutex that uses atomic operations to provide a non-blocking lock.
type casMutex struct {
	lock int32
}

// TryLock tries to acquire the lock without blocking.
// It returns true if the lock was acquired, false otherwise.
func (m *casMutex) TryLock() bool {
	return atomic.CompareAndSwapInt32(&m.lock, 0, 1)
}

// Unlock releases the lock.
func (m *casMutex) Unlock() {
	atomic.StoreInt32(&m.lock, 0)
}

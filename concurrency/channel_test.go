package concurrency

import (
	"context"
	"testing"
	"time"

	"github.com/duke-git/lancet/v2/internal"
)

func TestGenerate(t *testing.T) {
	t.Parallel()
	assert := internal.NewAssert(t, "TestGenerate")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	c := NewChannel[int]()
	intStream := c.Generate(ctx, 1, 2, 3)

	assert.Equal(1, <-intStream)
	assert.Equal(2, <-intStream)
	assert.Equal(3, <-intStream)
}

func TestRepeat(t *testing.T) {
	t.Parallel()
	assert := internal.NewAssert(t, "TestRepeat")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	c := NewChannel[int]()
	intStream := c.Take(ctx, c.Repeat(ctx, 1, 2), 5)

	assert.Equal(1, <-intStream)
	assert.Equal(2, <-intStream)
	assert.Equal(1, <-intStream)
	assert.Equal(2, <-intStream)
	assert.Equal(1, <-intStream)
}

func TestRepeat_emptyValues(t *testing.T) {
	t.Parallel()

	stream := NewChannel[int]().Repeat(context.Background())
	select {
	case _, ok := <-stream:
		if ok {
			t.Fatal("Repeat produced a value for empty input")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Repeat did not close the stream for empty input")
	}
}

func TestRepeatFn(t *testing.T) {
	t.Parallel()
	assert := internal.NewAssert(t, "TestRepeatFn")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	fn := func() string {
		s := "a"
		return s
	}
	c := NewChannel[string]()
	dataStream := c.Take(ctx, c.RepeatFn(ctx, fn), 3)

	assert.Equal("a", <-dataStream)
	assert.Equal("a", <-dataStream)
	assert.Equal("a", <-dataStream)
}

func TestTake(t *testing.T) {
	t.Parallel()
	assert := internal.NewAssert(t, "TestTake")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	numbers := make(chan int, 5)
	numbers <- 1
	numbers <- 2
	numbers <- 3
	numbers <- 4
	numbers <- 5
	defer close(numbers)

	c := NewChannel[int]()
	intStream := c.Take(ctx, numbers, 3)

	assert.Equal(1, <-intStream)
	assert.Equal(2, <-intStream)
	assert.Equal(3, <-intStream)
}

func TestTake_sourceClosedOrCanceled(t *testing.T) {
	t.Parallel()
	assert := internal.NewAssert(t, "TestTake_sourceClosedOrCanceled")

	c := NewChannel[int]()

	// the source ends before number values: no zero values are produced
	ctx := context.Background()
	var got []int
	for v := range c.Take(ctx, c.Generate(ctx, 1, 2), 5) {
		got = append(got, v)
	}
	assert.Equal([]int{1, 2}, got)

	// the source is idle: canceling ctx closes the stream
	ctx2, cancel := context.WithCancel(context.Background())
	idle := make(chan int)
	stream := c.Take(ctx2, idle, 3)
	cancel()

	select {
	case _, ok := <-stream:
		assert.Equal(false, ok)
	case <-time.After(2 * time.Second):
		t.Fatal("Take did not stop after the context was canceled")
	}
}

func TestFanIn(t *testing.T) {
	t.Parallel()
	assert := internal.NewAssert(t, "TestFanIn")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	c := NewChannel[int]()
	channels := make([]<-chan int, 3)

	for i := 0; i < 3; i++ {
		channels[i] = c.Take(ctx, c.Repeat(ctx, i), 3)
	}

	mergedChannel := c.FanIn(ctx, channels...)

	for val := range mergedChannel {
		t.Logf("\t%d\n", val)
	}

	assert.Equal(1, 1)
}

func TestFanIn_cancelWithIdleSource(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	c := NewChannel[int]()
	idle := make(chan int)
	defer close(idle)
	out := c.FanIn(ctx, c.Generate(ctx, 42), idle)

	select {
	case v, ok := <-out:
		if !ok || v != 42 {
			t.Fatalf("expected 42, got %d (ok=%v)", v, ok)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for the active source")
	}

	cancel()
	select {
	case _, ok := <-out:
		if ok {
			t.Fatal("expected FanIn output to be closed")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("FanIn output stayed open after cancellation")
	}
}

func TestOr(t *testing.T) {
	t.Parallel()
	assert := internal.NewAssert(t, "TestOr")

	sig := func(after time.Duration) <-chan any {
		c := make(chan interface{})
		go func() {
			defer close(c)
			time.Sleep(after)
		}()
		return c
	}

	start := time.Now()

	c := NewChannel[any]()
	<-c.Or(
		sig(1*time.Second),
		sig(2*time.Second),
		sig(3*time.Second),
		sig(4*time.Second),
		sig(5*time.Second),
	)

	assert.Equal(true, time.Since(start).Seconds() < 2)
}

func TestOrDone(t *testing.T) {
	t.Parallel()
	assert := internal.NewAssert(t, "TestOrDone")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	c := NewChannel[int]()
	intStream := c.Take(ctx, c.Repeat(ctx, 1), 3)

	for val := range c.OrDone(ctx, intStream) {
		assert.Equal(1, val)
	}
}

func TestTee(t *testing.T) {
	t.Parallel()
	assert := internal.NewAssert(t, "TestTee")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	c := NewChannel[int]()
	inStream := c.Take(ctx, c.Repeat(ctx, 1), 4)

	out1, out2 := c.Tee(ctx, inStream)
	for val := range out1 {
		val1 := val
		val2 := <-out2
		assert.Equal(1, val1)
		assert.Equal(1, val2)
	}
}

func TestBridge(t *testing.T) {
	t.Parallel()
	assert := internal.NewAssert(t, "TestBridge")
	m1 := make(map[int]int)
	m2 := make(map[int]int)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	c := NewChannel[int]()
	genVals := func() <-chan <-chan int {
		chanStream := make(chan (<-chan int))
		go func() {
			defer close(chanStream)
			for i := 0; i < 10; i++ {
				stream := make(chan int, 1)
				stream <- i
				m1[i]++
				close(stream)
				chanStream <- stream
			}
		}()
		return chanStream
	}

	for val := range c.Bridge(ctx, genVals()) {
		m2[val]++
	}

	for k, v := range m1 {
		assert.Equal(m2[k], v)
	}
}

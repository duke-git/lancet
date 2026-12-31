package datastructure

import (
	"testing"

	"github.com/duke-git/lancet/v2/internal"
)

func TestArrayQueue_Enqueue(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestArrayQueue_Enqueue")

	queue := NewArrayQueue[int](2)
	queue.Enqueue(1)
	queue.Enqueue(2)
	queue.Enqueue(3)

	data := queue.Data()
	size := queue.Size()

	assert.Equal([]int{1, 2, 3}, data)
	assert.Equal(3, size)
}

func TestArrayQueue_Dequeue(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestArrayQueue_Dequeue")

	queue := NewArrayQueue[int](4)
	queue.Enqueue(1)
	queue.Enqueue(2)
	queue.Enqueue(3)

	val, ok := queue.Dequeue()
	assert.Equal(true, ok)

	assert.Equal(1, val)
	assert.Equal([]int{2, 3}, queue.Data())
}

func TestArrayQueue_Front(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestArrayQueue_Front")

	queue := NewArrayQueue[int](4)
	queue.Enqueue(1)
	queue.Enqueue(2)
	queue.Enqueue(3)

	val := queue.Front()

	assert.Equal(1, val)
	assert.Equal([]int{1, 2, 3}, queue.Data())
}

func TestArrayQueue_Back(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestArrayQueue_Back")

	queue := NewArrayQueue[int](4)
	queue.Enqueue(1)
	queue.Enqueue(2)
	queue.Enqueue(3)

	val := queue.Back()

	assert.Equal(3, val)
	assert.Equal([]int{1, 2, 3}, queue.Data())
}

func TestArrayQueue_Contain(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestArrayQueue_Contain")

	queue := NewArrayQueue[int](4)
	queue.Enqueue(1)
	queue.Enqueue(2)
	queue.Enqueue(3)

	assert.Equal(true, queue.Contain(1))
	assert.Equal(false, queue.Contain(4))
}

func TestArrayQueue_Clear(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestArrayQueue_Clear")

	queue := NewArrayQueue[int](4)

	assert.Equal(true, queue.IsEmpty())
	assert.Equal(0, queue.Size())

	queue.Enqueue(1)
	assert.Equal(false, queue.IsEmpty())
	assert.Equal(1, queue.Size())

	queue.Clear()
	assert.Equal(true, queue.IsEmpty())
	assert.Equal(0, queue.Size())
}

func TestArrayQueue_IsFull(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestArrayQueue_IsFull")

	queue := NewArrayQueue[int](3)
	queue.Enqueue(1)
	queue.Enqueue(2)
	queue.Enqueue(3)

	assert.Equal(true, queue.IsFull())
}

func TestArrayQueue_EnqueueLarge(t *testing.T) {
	t.Parallel()

	const capacity = 1 << 16
	queue := NewArrayQueue[int](capacity)
	for i := 0; i < capacity; i++ {
		queue.Enqueue(i)
	}
	if !queue.IsFull() {
		t.Fatal("queue should be full before growing")
	}

	for i := capacity; i < 2*capacity; i++ {
		queue.Enqueue(i)
		if queue.IsFull() && i+1 < 2*capacity {
			t.Fatalf("queue filled again after only %d more items", i+1-capacity)
		}
	}
	if !queue.IsFull() || queue.Front() != 0 || queue.Back() != 2*capacity-1 {
		t.Fatal("unexpected queue contents after growing")
	}
}

func TestArrayQueueReuseAfterCompaction(t *testing.T) {
	t.Parallel()

	const capacity = 4
	queue := NewArrayQueue[int](capacity)
	for i := 0; i < capacity; i++ {
		queue.Enqueue(i)
	}

	// Removing half the items leaves room to enqueue without growing the queue.
	for i := 0; i < 100; i += 2 {
		for _, want := range []int{i, i + 1} {
			if got, ok := queue.Dequeue(); !ok || got != want {
				t.Fatalf("Dequeue() = %d, %t, want %d, true", got, ok, want)
			}
		}
		queue.Enqueue(i + capacity)
		queue.Enqueue(i + capacity + 1)
	}
	if got := cap(queue.data); got > capacity {
		t.Fatalf("backing capacity grew from %d to %d with at most %d items", capacity, got, capacity)
	}
}

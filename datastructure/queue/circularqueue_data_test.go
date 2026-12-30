package datastructure

import (
	"testing"

	"github.com/duke-git/lancet/v2/internal"
)

func TestCircularQueueDataIsCopy(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestCircularQueueDataIsCopy")

	queue := NewCircularQueue[int](4)
	assert.Equal([]int{}, queue.Data())

	assert.IsNil(queue.Enqueue(1))
	assert.IsNil(queue.Enqueue(2))

	data := queue.Data()
	_, err := queue.Dequeue()
	assert.IsNil(err)
	assert.Equal([]int{1, 2}, data)

	queue.Data()[0] = 9
	assert.Equal(2, queue.Front())
}

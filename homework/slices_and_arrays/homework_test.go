package main

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

/**
cap - 3
[]; h - 0; t - 0

push(1) -> [1]; h - 0; t - 1
push(2) -> [1, 2]; h - 0; t - 2
push(3) -> [1, 2, 3]; h - 0; t - 0

pop() -> [0, 2, 3]; h - 1; t - 0
push(4) -> [4, 2, 3]; h - 1; t - 1

**/

// go test -v homework_test.go

type CircularQueue struct {
	values []int
	head   int
	tail   int
	cap    int
	count  int // Отслеживаем текущее количество элементов
}

func NewCircularQueue(size int) CircularQueue {
	if size < 0 {
		size = 0
	}
	return CircularQueue{
		values: make([]int, size),
		cap:    size,
	}
}

func (q *CircularQueue) Push(value int) bool {
	if q.Full() {
		return false
	}
	q.values[q.tail] = value
	q.tail = (q.tail + 1) % q.cap
	q.count++
	return true
}

func (q *CircularQueue) Pop() bool {
	if q.Empty() {
		return false
	}
	q.head = (q.head + 1) % q.cap
	q.count--
	return true
}

func (q *CircularQueue) Front() int {
	if q.Empty() {
		return -1
	}
	return q.values[q.head]
}

func (q *CircularQueue) Back() int {
	if q.Empty() {
		return -1
	}
	// Берем индекс перед tail с учетом кольцевого сдвига
	lastIdx := (q.tail - 1 + q.cap) % q.cap
	return q.values[lastIdx]
}

func (q *CircularQueue) Empty() bool {
	return q.count == 0
}

func (q *CircularQueue) Full() bool {
	return q.count == q.cap
}

func TestCircularQueue(t *testing.T) {
	const queueSize = 3
	queue := NewCircularQueue(queueSize)

	assert.True(t, queue.Empty())
	assert.False(t, queue.Full())

	assert.Equal(t, -1, queue.Front())
	assert.Equal(t, -1, queue.Back())
	assert.False(t, queue.Pop())

	assert.True(t, queue.Push(1))
	assert.True(t, queue.Push(2))
	assert.True(t, queue.Push(3))
	assert.False(t, queue.Push(4))

	assert.True(t, reflect.DeepEqual([]int{1, 2, 3}, queue.values))

	assert.False(t, queue.Empty())
	assert.True(t, queue.Full())

	assert.Equal(t, 1, queue.Front())
	assert.Equal(t, 3, queue.Back())

	assert.True(t, queue.Pop())

	assert.False(t, queue.Empty())
	assert.False(t, queue.Full())
	assert.True(t, queue.Push(4))

	assert.True(t, reflect.DeepEqual([]int{4, 2, 3}, queue.values))

	assert.Equal(t, 2, queue.Front())
	assert.Equal(t, 4, queue.Back())

	assert.True(t, queue.Pop())
	assert.True(t, queue.Pop())
	assert.True(t, queue.Pop())
	assert.False(t, queue.Pop())

	assert.True(t, queue.Empty())
	assert.False(t, queue.Full())
}

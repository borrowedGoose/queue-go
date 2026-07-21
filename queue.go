package queue

const defaultCapacity = 16

// Queue is a generic FIFO queue backed by a dynamically
// growing ring buffer.
//
// The zero value is not ready for use.
// Use New() or NewWithCapacity() instead.
type Queue[T any] struct {
	buffer []T
	head   int
	tail   int
	size   int
}

func New[T any]() *Queue[T] {
	return NewWithCapacity[T](defaultCapacity)
}

// NewWithCapacity creates a queue with the provided
// initial capacity.
//
// If capacity is less than or equal to zero,
// the default capacity is used instead.
func NewWithCapacity[T any](cap int) *Queue[T] {
	if cap <= 0 {
		cap = defaultCapacity
	}

	return &Queue[T]{
		buffer: make([]T, cap),
	}
}

func (q *Queue[T]) Enqueue(item T) {
	if q.size == cap(q.buffer) {
		q.grow()
	}

	q.buffer[q.tail] = item
	q.tail = q.nextIndex(q.tail)
	q.size++
}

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

func (q *Queue[T]) Dequeue() (T, error) {
	if q.Empty() {
		var zero T
		return zero, ErrEmpty
	}

	item := q.buffer[q.head]
	var zero T
	q.buffer[q.head] = zero
	q.head = q.nextIndex(q.head)
	q.size--

	return item, nil
}

func (q *Queue[T]) Peek() (T, error) {
	if q.Empty() {
		var zero T
		return zero, ErrEmpty
	}

	return q.buffer[q.head], nil
}

func (q *Queue[T]) Empty() bool {
	return q.size == 0
}

func (q *Queue[T]) Len() int {
	return q.size
}

func (q *Queue[T]) Cap() int {
	return cap(q.buffer)
}

func (q *Queue[T]) Clear() {
	var zero T

	for i := 0; i < q.size; i++ {
		index := (q.head + i) % cap(q.buffer)
		q.buffer[index] = zero
	}

	q.head = 0
	q.tail = 0
	q.size = 0
}

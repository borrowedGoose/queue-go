package queue

// nextIndex returns the next index in the circular buffer.
func (q *Queue[T]) nextIndex(index int) int {
	return (index + 1) % cap(q.buffer)
}

func (q *Queue[T]) copyTo(dst []T) {
	for i := 0; i < q.size; i++ {
		src := (q.head + i) % cap(q.buffer)
		dst[i] = q.buffer[src]
	}
}

// grow() doubles the queue capacity while preserving the FIFO
func (q *Queue[T]) grow() {
	newBuffer := make([]T, cap(q.buffer)*2)

	q.copyTo(newBuffer)
	q.buffer = newBuffer
	q.head = 0
	q.tail = q.size
}

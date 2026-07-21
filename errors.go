package queue

import "errors"

// ErrEmpty is returned when an operation that requires
// at least one element is performed on an empty queue.
var ErrEmpty = errors.New("queue is empty")

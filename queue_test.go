package queue

import (
	"errors"
	"testing"
)

func assertLength[T any](t *testing.T, q *Queue[T], expected int) {
	t.Helper()

	if q.Len() != expected {
		t.Fatalf("expected length %d, got %d", expected, q.Len())
	}
}

func assertEmpty[T any](t *testing.T, q *Queue[T], expected bool) {
	t.Helper()

	if q.Empty() != expected {
		t.Fatalf("expected empty=%t, got %t", expected, q.Empty())
	}
}

func assertCapacity[T any](t *testing.T, q *Queue[T], expected int) {
	t.Helper()

	if q.Cap() != expected {
		t.Fatalf("expected capacity %d, got %d", expected, q.Cap())
	}
}

func assertEqual[T comparable](t *testing.T, got, want T) {
	t.Helper()

	if got != want {
		t.Fatalf("expected %v, got %v", want, got)
	}
}

func assertNoError(t *testing.T, err error) {
	t.Helper()

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func assertErrorIs(t *testing.T, err, target error) {
	t.Helper()

	if !errors.Is(err, target) {
		t.Fatalf("expected error %v, got %v", target, err)
	}
}

func assertDequeue[T comparable](t *testing.T, q *Queue[T], expected T) {
	t.Helper()

	got, err := q.Dequeue()

	assertNoError(t, err)
	assertEqual(t, got, expected)
}

func TestNewQueueIsEmpty(t *testing.T) {
	q := New[int]()

	assertEmpty(t, q, true)
	assertLength(t, q, 0)
}

func TestEnqueueIncreasesLength(t *testing.T) {
	q := New[int]()
	q.Enqueue(42)
	assertLength(t, q, 1)
	assertEmpty(t, q, false)
}

func TestDequeueReturnsItemsInFIFOOrder(t *testing.T) {
	q := New[int]()

	q.Enqueue(10)
	q.Enqueue(20)
	q.Enqueue(30)
	assertDequeue(t, q, 10)
	assertDequeue(t, q, 20)
	assertDequeue(t, q, 30)

	assertEmpty(t, q, true)
	assertLength(t, q, 0)
}

func TestDequeueFromEmptyQueueReturnsError(t *testing.T) {
	q := New[int]()
	_, err := q.Dequeue()
	assertErrorIs(t, err, ErrEmpty)
}

func TestQueueStateTransitions(t *testing.T) {
	// Arrange
	q := New[int]()

	// Initial state
	assertEmpty(t, q, true)
	assertLength(t, q, 0)

	// Empty -> One Item
	q.Enqueue(10)

	assertEmpty(t, q, false)
	assertLength(t, q, 1)

	// One Item -> Two Items
	q.Enqueue(20)

	assertLength(t, q, 2)

	// Two Items -> One Item
	assertDequeue(t, q, 10)

	assertLength(t, q, 1)
	assertEmpty(t, q, false)

	// One Item -> Empty
	q.Clear()

	assertEmpty(t, q, true)
	assertLength(t, q, 0)
}

func TestQueueWrapsAroundCorrectly(t *testing.T) {
	q := NewWithCapacity[int](4)

	q.Enqueue(10)
	q.Enqueue(20)
	q.Enqueue(30)
	q.Enqueue(40)

	assertDequeue(t, q, 10)
	assertDequeue(t, q, 20)

	q.Enqueue(50)
	q.Enqueue(60)

	assertDequeue(t, q, 30)
	assertDequeue(t, q, 40)
	assertDequeue(t, q, 50)
	assertDequeue(t, q, 60)

	assertEmpty(t, q, true)
}

func TestQueueGrowsWhenFull(t *testing.T) {
	q := NewWithCapacity[int](4)

	for _, v := range []int{10, 20, 30, 40} {
		q.Enqueue(v)
	}

	assertDequeue(t, q, 10)
	assertDequeue(t, q, 20)

	for _, v := range []int{50, 60} {
		q.Enqueue(v)
	}

	// Trigger growth
	q.Enqueue(70)

	for _, expected := range []int{30, 40, 50, 60, 70} {
		assertDequeue(t, q, expected)
	}

	assertEmpty(t, q, true)
	assertLength(t, q, 0)
}

func TestNewWithZeroCapacityUsesDefaultCapacity(t *testing.T) {
	q := NewWithCapacity[int](0)

	assertLength(t, q, 0)
	assertEmpty(t, q, true)

	if q.Cap() == 0 {
		t.Fatal("expected non-zero capacity")
	}
}

func TestPeekDoesNotRemoveItem(t *testing.T) {
	// Arrange
	q := New[int]()

	for _, v := range []int{10, 20, 30} {
		q.Enqueue(v)
	}

	// Act
	got, err := q.Peek()

	// Assert
	assertNoError(t, err)
	assertEqual(t, got, 10)

	assertLength(t, q, 3)
	assertEmpty(t, q, false)

	assertDequeue(t, q, 10)
	assertDequeue(t, q, 20)
	assertDequeue(t, q, 30)

	assertEmpty(t, q, true)
}

func TestPeekOnEmptyQueueReturnsError(t *testing.T) {
	q := New[int]()
	_, err := q.Peek()
	assertErrorIs(t, err, ErrEmpty)
}

func TestClearRemovesAllElements(t *testing.T) {
	q := New[int]()

	for _, v := range []int{10, 20, 30} {
		q.Enqueue(v)
	}

	q.Clear()

	assertEmpty(t, q, true)
	assertLength(t, q, 0)

	_, err := q.Dequeue()
	assertErrorIs(t, err, ErrEmpty)
}

func TestClearOnEmptyQueue(t *testing.T) {
	q := New[int]()

	q.Clear()

	assertEmpty(t, q, true)
	assertLength(t, q, 0)

	_, err := q.Dequeue()
	assertErrorIs(t, err, ErrEmpty)
}

func TestQueueCanBeReusedAfterClear(t *testing.T) {
	q := New[int]()

	for _, v := range []int{10, 20, 30} {
		q.Enqueue(v)
	}

	q.Clear()

	assertEmpty(t, q, true)

	for _, v := range []int{40, 50} {
		q.Enqueue(v)
	}

	assertLength(t, q, 2)

	assertDequeue(t, q, 40)
	assertDequeue(t, q, 50)

	assertEmpty(t, q, true)
}

func TestMultipleGrowthOperations(t *testing.T) {
	q := NewWithCapacity[int](2)

	for i := 0; i < 100; i++ {
		q.Enqueue(i)
	}

	assertLength(t, q, 100)

	for i := 0; i < 100; i++ {
		assertDequeue(t, q, i)
	}

	assertEmpty(t, q, true)
}

func TestLargeFIFOSequence(t *testing.T) {
	q := New[int]()

	const n = 1000

	for i := 0; i < n; i++ {
		q.Enqueue(i)
	}

	assertLength(t, q, n)

	for i := 0; i < n; i++ {
		assertDequeue(t, q, i)
	}

	assertEmpty(t, q, true)
}

func TestInterleavedEnqueueDequeue(t *testing.T) {
	q := New[int]()

	q.Enqueue(1)
	q.Enqueue(2)

	assertDequeue(t, q, 1)

	q.Enqueue(3)

	assertDequeue(t, q, 2)

	q.Enqueue(4)
	q.Enqueue(5)

	assertDequeue(t, q, 3)
	assertDequeue(t, q, 4)
	assertDequeue(t, q, 5)

	assertEmpty(t, q, true)
}

func TestPeekAfterMultipleOperations(t *testing.T) {
	q := New[int]()

	q.Enqueue(10)
	q.Enqueue(20)

	v, err := q.Peek()
	assertNoError(t, err)
	assertEqual(t, v, 10)

	assertDequeue(t, q, 10)

	v, err = q.Peek()
	assertNoError(t, err)
	assertEqual(t, v, 20)

	assertDequeue(t, q, 20)

	assertEmpty(t, q, true)
}

func TestQueueSupportsZeroValues(t *testing.T) {
	q := New[int]()

	q.Enqueue(0)
	q.Enqueue(0)

	assertDequeue(t, q, 0)
	assertDequeue(t, q, 0)

	assertEmpty(t, q, true)
}

func TestQueueSupportsStructs(t *testing.T) {
	type Person struct {
		ID   int
		Name string
	}

	q := New[Person]()

	q.Enqueue(Person{ID: 1, Name: "Alice"})
	q.Enqueue(Person{ID: 2, Name: "Bob"})

	got, err := q.Dequeue()
	assertNoError(t, err)
	assertEqual(t, got, Person{ID: 1, Name: "Alice"})

	got, err = q.Dequeue()
	assertNoError(t, err)
	assertEqual(t, got, Person{ID: 2, Name: "Bob"})
}

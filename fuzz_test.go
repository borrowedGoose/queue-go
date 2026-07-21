package queue

import (
	"errors"
	"testing"
)

func FuzzQueue(f *testing.F) {
	// Seed corpus
	f.Add([]int{})
	f.Add([]int{1})
	f.Add([]int{1, 2, 3})
	f.Add([]int{5, 4, 3, 2, 1})
	f.Add([]int{0, 0, 0})
	f.Add([]int{-1, -2, -3})

	f.Fuzz(func(t *testing.T, values []int) {
		q := New[int]()
		var reference []int

		for _, v := range values {
			q.Enqueue(v)
			reference = append(reference, v)
		}

		if q.Len() != len(reference) {
			t.Fatalf("length mismatch: queue=%d reference=%d", q.Len(), len(reference))
		}

		for len(reference) > 0 {
			got, err := q.Dequeue()
			if err != nil {
				t.Fatalf("unexpected dequeue error: %v", err)
			}

			expected := reference[0]
			reference = reference[1:]

			if got != expected {
				t.Fatalf("expected %d, got %d", expected, got)
			}
		}

		_, err := q.Dequeue()
		if !errors.Is(err, ErrEmpty) {
			t.Fatalf("expected ErrEmpty, got %v", err)
		}

		if !q.Empty() {
			t.Fatal("queue should be empty")
		}

		if q.Len() != 0 {
			t.Fatalf("expected length 0, got %d", q.Len())
		}
	})
}

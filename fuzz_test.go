package queue

import (
	"errors"
	"testing"
)

func FuzzQueue(f *testing.F) {
	// Seed corpus
	f.Add([]byte{})
	f.Add([]byte{0})
	f.Add([]byte{0, 1, 2, 3})
	f.Add([]byte{255, 128, 64, 32, 16})
	f.Add([]byte{1, 1, 1, 1, 1})
	f.Add([]byte{0, 0, 0, 0, 0})

	f.Fuzz(func(t *testing.T, data []byte) {
		q := New[byte]()
		var reference []byte

		for _, b := range data {
			switch b % 4 {

			// Enqueue
			case 0:
				value := b

				q.Enqueue(value)
				reference = append(reference, value)

			// Dequeue
			case 1:
				got, err := q.Dequeue()

				if len(reference) == 0 {
					if !errors.Is(err, ErrEmpty) {
						t.Fatalf("expected ErrEmpty, got %v", err)
					}
					continue
				}

				if err != nil {
					t.Fatalf("unexpected dequeue error: %v", err)
				}

				expected := reference[0]
				reference = reference[1:]

				if got != expected {
					t.Fatalf("dequeue mismatch: expected %d, got %d", expected, got)
				}

			// Peek
			case 2:
				got, err := q.Peek()

				if len(reference) == 0 {
					if !errors.Is(err, ErrEmpty) {
						t.Fatalf("expected ErrEmpty, got %v", err)
					}
					continue
				}

				if err != nil {
					t.Fatalf("unexpected peek error: %v", err)
				}

				if got != reference[0] {
					t.Fatalf("peek mismatch: expected %d, got %d", reference[0], got)
				}

				// Peek must not modify the queue.
				if q.Len() != len(reference) {
					t.Fatalf("peek modified queue length: expected %d, got %d", len(reference), q.Len())
				}

			// Clear
			case 3:
				q.Clear()
				reference = nil
			}

			// Verify invariants after every operation.

			if q.Len() != len(reference) {
				t.Fatalf("length mismatch: expected %d, got %d", len(reference), q.Len())
			}

			if q.Empty() != (len(reference) == 0) {
				t.Fatalf("empty mismatch: expected %v, got %v", len(reference) == 0, q.Empty())
			}
		}

		// Drain both implementations and compare.

		for len(reference) > 0 {
			got, err := q.Dequeue()
			if err != nil {
				t.Fatalf("unexpected dequeue error while draining: %v", err)
			}

			expected := reference[0]
			reference = reference[1:]

			if got != expected {
				t.Fatalf("drain mismatch: expected %d, got %d", expected, got)
			}
		}

		// Queue should now be empty.

		if !q.Empty() {
			t.Fatal("queue should be empty")
		}

		if q.Len() != 0 {
			t.Fatalf("expected length 0, got %d", q.Len())
		}

		_, err := q.Dequeue()
		if !errors.Is(err, ErrEmpty) {
			t.Fatalf("expected ErrEmpty after draining, got %v", err)
		}

		_, err = q.Peek()
		if !errors.Is(err, ErrEmpty) {
			t.Fatalf("expected ErrEmpty from Peek after draining, got %v", err)
		}
	})
}

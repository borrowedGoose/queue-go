package queue

import "testing"

func BenchmarkQueue(b *testing.B) {
	b.Run("Enqueue", benchmarkEnqueue)
	b.Run("Dequeue", benchmarkDequeue)
	b.Run("Peek", benchmarkPeek)
	b.Run("EnqueueDequeue", benchmarkEnqueueDequeue)
	b.Run("Growth", benchmarkGrowth)
	b.Run("LargeFIFO", benchmarkLargeFIFO)
	b.Run("Clear", benchmarkClear)
}

func benchmarkEnqueue(b *testing.B) {
	q := New[int]()

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		q.Enqueue(i)
	}
}

func benchmarkDequeue(b *testing.B) {
	q := New[int]()

	for i := 0; i < b.N; i++ {
		q.Enqueue(i)
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, _ = q.Dequeue()
	}
}

func benchmarkPeek(b *testing.B) {
	q := New[int]()
	q.Enqueue(42)

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, _ = q.Peek()
	}
}

func benchmarkEnqueueDequeue(b *testing.B) {
	q := New[int]()

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		q.Enqueue(i)
		_, _ = q.Dequeue()
	}
}

func benchmarkGrowth(b *testing.B) {
	const size = 100_000

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		q := New[int]()

		for j := 0; j < size; j++ {
			q.Enqueue(j)
		}
	}
}

func benchmarkLargeFIFO(b *testing.B) {
	const size = 100_000

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		q := New[int]()

		for j := 0; j < size; j++ {
			q.Enqueue(j)
		}

		for j := 0; j < size; j++ {
			_, _ = q.Dequeue()
		}
	}
}

func benchmarkClear(b *testing.B) {
	const size = 10_000

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		q := New[int]()

		for j := 0; j < size; j++ {
			q.Enqueue(j)
		}

		q.Clear()
	}
}

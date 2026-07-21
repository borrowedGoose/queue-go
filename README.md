# queue-go

A generic, high-performance FIFO queue implementation for Go using a dynamically growing ring buffer.

## Features

- Generic (`Queue[T]`)
- Amortized O(1) enqueue
- O(1) dequeue
- Memory-efficient ring buffer
- Zero-allocation dequeue path
- GC-friendly memory cleanup
- Comprehensive tests
- Benchmarks
- Fuzz testing

## Installation

```bash
go get github.com/yourusername/queue-go
```

## Quick Start
```go
package main

import(
	"fmt"
	"github.com/raoamogh/queue-go"
)

func main(){
	q := queue.New[int]()

	q.Enqueue(10)
	q.Enqueue(20)

	item, _ := q.Dequeue()

	fmt.Println(item)
}
```

## API
| Method | Description |
| --- | --- |
| New() | Creates a new queue |
| NewWithCapacity() | Creates a new queue with user-defined capacity |
| Enqueue() | Adds an item |
| Dequeue() | Removes and returns the front item |
| Peek() | Returns the front item without removing it |
| Len() | Current number of items |
| Cap() | Current capacity |
| Empty() | Checks whether the queue is empty |
| Clear() | Removes all elements while retaining allocated memory |

## Complexity

| Operation | Complexity     |
| --------- | -------------- |
| Enqueue   | Amortized O(1) |
| Dequeue   | O(1)           |
| Peek      | O(1)           |
| Len       | O(1)           |
| Empty     | O(1)           |
| Clear     | O(n)           |

## Benchmarks 
Coming Soon

## Tests 
Coming Soon

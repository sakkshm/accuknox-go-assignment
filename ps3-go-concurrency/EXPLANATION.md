# PS3: Go Concurrency Snippet

## Original snippet

```go
package main

import "fmt"

func main() {
    var cnp chan func()
    cnp = make(chan func(), 10)
    for i := 0; i < 4; i++ {
        go func() {
            for f := range cnp {
                f()
            }
        }()
    }
    cnp <- func() {
        fmt.Println("HERE1")
    }
    fmt.Println("Hello")
}
```

## 1. What is this code trying to do?

It creates a small worker pool: 4 goroutines consume tasks from a shared channel `cnp` of type `func()` and execute each task. The main goroutine submits one task that prints `"HERE1"`.

## 2. What Go constructs are used and what are common use cases?

- `make(chan func(), 10)` - a buffered channel that carries function values. Common use case: a task/job queue where producers enqueue work and workers consume it; the buffer absorbs short bursts.
- `go func() { ... }()` inside a loop - starts goroutines. Common use case: running concurrent workers without blocking the caller.
- `for f := range cnp { f() }` - receives tasks until the channel is closed and drained. Common use case: worker loops that process queued jobs and exit cleanly after shutdown.

## 3. What does `for i := 0; i < 4; i++ { ... }` mean?

It starts exactly 4 worker goroutines. This bounds concurrency to 4 workers instead of spawning an unbounded number of goroutines per task.

## 4. Why is `make(chan func(), 10)` used like this?

The buffer size `10` lets the sender enqueue up to 10 tasks before blocking (when no worker is ready yet). It smooths short bursts of work. It does not increase the number of workers; it only buffers pending tasks.

## 5. Why is `"HERE1"` not getting printed?

`main` sends the task into the buffered channel, prints `"Hello"`, then returns. When `main` returns, the whole Go program exits. The worker goroutines may not get scheduled in time to receive and run the task, so `"HERE1"` is never printed.

Fix: close the channel so workers stop after draining it, and wait for workers to finish (e.g. `sync.WaitGroup`). Also keep the program alive until the task is done.

## Fixed snippet

```go
package main

import (
	"fmt"
	"sync"
)

func main() {
	cnp := make(chan func(), 10)

	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for f := range cnp {
				f()
			}
		}()
	}

	cnp <- func() {
		fmt.Println("HERE1")
	}

	close(cnp)
	fmt.Println("Hello")
	wg.Wait()
}
```

With this fix, `close(cnp)` tells workers there are no more tasks, and `wg.Wait()` makes `main` wait until the submitted task has run and workers exit.
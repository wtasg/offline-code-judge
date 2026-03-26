package queue

import (
	"context"
	"fmt"
	"log"
	"runtime/debug"
	"sync"
	"sync/atomic"
)

type ProcessFunc func(ctx context.Context, submissionID int)

type Queue struct {
	jobs    chan int
	wg      sync.WaitGroup
	stopped atomic.Bool
}

func New(bufferSize int) *Queue {
	return &Queue{
		jobs: make(chan int, bufferSize),
	}
}

func (q *Queue) Enqueue(submissionID int) error {
	if q.stopped.Load() {
		return fmt.Errorf("queue is stopped, cannot enqueue submission %d", submissionID)
	}
	select {
	case q.jobs <- submissionID:
		return nil
	default:
		return fmt.Errorf("queue is full, cannot enqueue submission %d", submissionID)
	}
}

func (q *Queue) Depth() int {
	return len(q.jobs)
}

func (q *Queue) StartWorkers(ctx context.Context, count int, process ProcessFunc) {
	for i := 0; i < count; i++ {
		q.wg.Add(1)
		go func(workerID int) {
			defer q.wg.Done()
			log.Printf("Worker %d started", workerID)
			for {
				select {
				case <-ctx.Done():
					// Drain remaining jobs before exiting
					for {
						select {
						case id, ok := <-q.jobs:
							if !ok {
								log.Printf("Worker %d stopped (drained)", workerID)
								return
							}
							q.safeProcess(workerID, id, ctx, process)
						default:
							log.Printf("Worker %d stopped", workerID)
							return
						}
					}
				case id, ok := <-q.jobs:
					if !ok {
						log.Printf("Worker %d stopped (channel closed)", workerID)
						return
					}
					q.safeProcess(workerID, id, ctx, process)
				}
			}
		}(i)
	}
}

func (q *Queue) safeProcess(workerID, submissionID int, ctx context.Context, process ProcessFunc) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("Worker %d PANIC processing submission %d: %v\n%s",
				workerID, submissionID, r, debug.Stack())
		}
	}()
	log.Printf("Worker %d processing submission %d", workerID, submissionID)
	process(ctx, submissionID)
}

func (q *Queue) Stop() {
	q.stopped.Store(true)
	close(q.jobs)
	q.wg.Wait()
}

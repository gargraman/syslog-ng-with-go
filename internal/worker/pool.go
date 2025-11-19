package worker

import (
        "sync"
        
        "github.com/logparser/parserd/internal/models"
)

type batchJob struct {
        batch []*models.EventWrapper
        done  chan struct{}
}

type Pool struct {
        workers []*Worker
}

func NewPool(size int) *Pool {
        workers := make([]*Worker, size)
        for i := 0; i < size; i++ {
                workers[i] = NewWorker(i)
        }
        
        return &Pool{
                workers: workers,
        }
}

func (p *Pool) Start() {
        for _, w := range p.workers {
                w.Start()
        }
}

func (p *Pool) SubmitRoundRobin(batches [][]*models.EventWrapper) {
        var wg sync.WaitGroup
        wg.Add(len(batches))
        
        for i, batch := range batches {
                workerIdx := i % len(p.workers)
                go func(b []*models.EventWrapper, idx int) {
                        defer wg.Done()
                        done := make(chan struct{})
                        p.workers[idx].SubmitWithDone(b, done)
                        <-done
                }(batch, workerIdx)
        }
        
        wg.Wait()
}

func (p *Pool) Stop() {
        for _, w := range p.workers {
                w.Stop()
        }
}

func (p *Pool) GetWorkers() []*Worker {
        return p.workers
}

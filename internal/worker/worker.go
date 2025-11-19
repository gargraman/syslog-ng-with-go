package worker

import (
        "fmt"
        "sync"
        "time"
        
        "github.com/logparser/parserd/internal/engine"
        "github.com/logparser/parserd/internal/models"
)

type Worker struct {
        ID       models.WorkerId
        in       chan []*models.EventWrapper
        reloadCh chan *models.ReloadMessage
        resultCh chan engine.KVPair
        metrics  *models.WorkerMetrics
        mu       sync.RWMutex
        running  bool
}

func NewWorker(id int) *Worker {
        w := &Worker{
                ID: models.WorkerId{
                        ASINT:    id,
                        ASSTRING: fmt.Sprintf("worker-%d", id),
                },
                in:       make(chan []*models.EventWrapper, 10),
                reloadCh: make(chan *models.ReloadMessage, 1),
                resultCh: make(chan engine.KVPair, 100),
                metrics:  &models.WorkerMetrics{},
        }
        
        engine.RegisterWorkerCB(id, w.resultCh)
        
        return w
}

func (w *Worker) Start() {
        w.mu.Lock()
        w.running = true
        w.mu.Unlock()
        
        go w.run()
}

func (w *Worker) run() {
        for {
                w.mu.RLock()
                running := w.running
                w.mu.RUnlock()
                
                if !running {
                        break
                }
                
                select {
                case batch := <-w.in:
                        w.processBatch(batch)
                case reload := <-w.reloadCh:
                        w.handleReload(reload)
                case <-time.After(100 * time.Millisecond):
                }
        }
}

func (w *Worker) processBatch(batch []*models.EventWrapper) {
        start := time.Now()
        
        for _, event := range batch {
                if event.Error != nil {
                        w.metrics.Errors++
                        continue
                }
                
                event.Meta = make(map[string]interface{})
                
                engine.MatchPattern(event.Raw.Rawmsg, event.Raw.Program, w.ID.ASINT, w.resultCh)
                
                timeout := time.After(50 * time.Millisecond)
                collecting := true
                matched := false
                
                for collecting {
                        select {
                        case kv := <-w.resultCh:
                                event.Meta[kv.K] = kv.V
                                if kv.K == "matched" && kv.V == "true" {
                                        matched = true
                                }
                        case <-timeout:
                                collecting = false
                        }
                }
                
                event.Matched = matched
                if matched {
                        w.metrics.Matched++
                } else {
                        w.metrics.Unmatched++
                }
                w.metrics.Processed++
        }
        
        elapsed := time.Since(start)
        w.metrics.TotalLatency += elapsed.Microseconds()
}

func (w *Worker) handleReload(reload *models.ReloadMessage) {
        defer func() {
                if reload.Wait != nil {
                        reload.Wait <- true
                }
        }()
}

func (w *Worker) Stop() {
        w.mu.Lock()
        w.running = false
        w.mu.Unlock()
        
        engine.UnregisterWorkerCB(w.ID.ASINT)
}

func (w *Worker) Submit(batch []*models.EventWrapper) {
        w.in <- batch
}

func (w *Worker) GetMetrics() *models.WorkerMetrics {
        w.mu.RLock()
        defer w.mu.RUnlock()
        
        metrics := *w.metrics
        return &metrics
}

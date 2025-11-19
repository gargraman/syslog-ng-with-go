package main

import (
        "context"
        "encoding/json"
        "flag"
        "fmt"
        "io/ioutil"
        "log"
        "os"
        "os/signal"
        "path/filepath"
        "runtime/debug"
        "syscall"
        
        "github.com/logparser/parserd/internal/config"
        "github.com/logparser/parserd/internal/engine"
        "github.com/logparser/parserd/internal/metrics"
        "github.com/logparser/parserd/internal/models"
        "github.com/logparser/parserd/internal/output"
        "github.com/logparser/parserd/internal/patterns"
        "github.com/logparser/parserd/internal/worker"
)

var (
        configPath = flag.String("config", "config.yaml", "Path to configuration file")
)

type Service struct {
        cfg        *config.Config
        pool       *worker.Pool
        patternMgr *patterns.Manager
        writer     *output.Writer
        reloadCh   chan *models.ReloadMessage
        collector  *metrics.Collector
}

func NewService(cfg *config.Config) (*Service, error) {
        reloadCh := make(chan *models.ReloadMessage, 10)
        
        patternMgr := patterns.NewManager(cfg.PatternDB.DefaultPath, cfg.PatternDB.CustomersPath, reloadCh)
        if err := patternMgr.Initialize(); err != nil {
                return nil, fmt.Errorf("failed to initialize pattern manager: %w", err)
        }
        
        writer, err := output.NewWriter(cfg.Output.Path, cfg.Output.MatchedDir, 
                cfg.Output.UnmatchedDir, cfg.Output.ErrorsDir)
        if err != nil {
                return nil, fmt.Errorf("failed to create output writer: %w", err)
        }
        
        pool := worker.NewPool(cfg.App.Workers)
        for i := 0; i < cfg.App.Workers; i++ {
                if err := patternMgr.LoadPatterns(i); err != nil {
                        log.Printf("Warning: failed to load patterns for worker %d: %v", i, err)
                }
        }
        
        return &Service{
                cfg:        cfg,
                pool:       pool,
                patternMgr: patternMgr,
                writer:     writer,
                reloadCh:   reloadCh,
                collector:  metrics.NewCollector(),
        }, nil
}

func (s *Service) Start(ctx context.Context) error {
        log.Println("Starting log parsing service...")
        
        s.pool.Start()
        
        if err := s.processInputFiles(); err != nil {
                return fmt.Errorf("failed to process input files: %w", err)
        }
        
        log.Println("Processing complete")
        return nil
}

func (s *Service) processInputFiles() error {
        files, err := ioutil.ReadDir(s.cfg.Input.Path)
        if err != nil {
                if os.IsNotExist(err) {
                        log.Printf("Input directory does not exist: %s", s.cfg.Input.Path)
                        return nil
                }
                return fmt.Errorf("failed to read input directory: %w", err)
        }
        
        for _, file := range files {
                if file.IsDir() {
                        continue
                }
                
                filePath := filepath.Join(s.cfg.Input.Path, file.Name())
                if err := s.processFile(filePath); err != nil {
                        log.Printf("Error processing file %s: %v", filePath, err)
                }
        }
        
        return nil
}

func (s *Service) processFile(filePath string) error {
        log.Printf("Processing file: %s", filePath)
        
        data, err := ioutil.ReadFile(filePath)
        if err != nil {
                return fmt.Errorf("failed to read file: %w", err)
        }
        
        var rawMessages []models.RawMessage
        if err := json.Unmarshal(data, &rawMessages); err != nil {
                var singleMsg models.RawMessage
                if err := json.Unmarshal(data, &singleMsg); err != nil {
                        return fmt.Errorf("failed to unmarshal JSON: %w", err)
                }
                rawMessages = append(rawMessages, singleMsg)
        }
        
        events := make([]*models.EventWrapper, len(rawMessages))
        for i, raw := range rawMessages {
                events[i] = &models.EventWrapper{
                        Raw: &raw,
                }
        }
        
        batches := s.createBatches(events, s.cfg.App.BatchSize)
        
        s.pool.SubmitRoundRobin(batches)
        
        for _, w := range s.pool.GetWorkers() {
                workerMetrics := w.GetMetrics()
                s.collector.RecordProcessed(workerMetrics.Processed)
                s.collector.RecordMatched(workerMetrics.Matched)
                s.collector.RecordUnmatched(workerMetrics.Unmatched)
                s.collector.RecordError(workerMetrics.Errors)
                if workerMetrics.Processed > 0 {
                        s.collector.RecordLatency(workerMetrics.TotalLatency / workerMetrics.Processed)
                }
        }
        
        if err := s.writer.WriteEvents(events); err != nil {
                return fmt.Errorf("failed to write events: %w", err)
        }
        
        return nil
}

func (s *Service) createBatches(events []*models.EventWrapper, batchSize int) [][]*models.EventWrapper {
        var batches [][]*models.EventWrapper
        
        for i := 0; i < len(events); i += batchSize {
                end := i + batchSize
                if end > len(events) {
                        end = len(events)
                }
                batches = append(batches, events[i:end])
        }
        
        return batches
}

func (s *Service) Shutdown() {
        log.Println("Shutting down workers...")
        
        s.pool.Stop()
        
        engine.CleanupEngine()
        
        summary := s.collector.GetSummary()
        log.Print(summary.String())
        
        summaryPath := filepath.Join(s.cfg.Output.Path, "summary.json")
        data, _ := json.MarshalIndent(summary, "", "  ")
        os.WriteFile(summaryPath, data, 0644)
        log.Printf("Summary written to: %s", summaryPath)
}

func main() {
        flag.Parse()
        
        cfg, err := config.LoadConfig(*configPath)
        if err != nil {
                log.Fatalf("Failed to load config: %v", err)
        }
        
        if cfg.App.HighThroughput {
                debug.SetGCPercent(300)
        }
        
        svc, err := NewService(cfg)
        if err != nil {
                log.Fatalf("Failed to create service: %v", err)
        }
        
        ctx, cancel := context.WithCancel(context.Background())
        defer cancel()
        
        sigCh := make(chan os.Signal, 1)
        signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
        
        go func() {
                if err := svc.Start(ctx); err != nil {
                        log.Printf("Service error: %v", err)
                }
                svc.Shutdown()
                os.Exit(0)
        }()
        
        <-sigCh
        log.Println("Received shutdown signal")
        svc.Shutdown()
}

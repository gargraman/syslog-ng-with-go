package metrics

import (
	"fmt"
	"sync"
	"time"
)

type Summary struct {
	TotalProcessed int64
	TotalMatched   int64
	TotalUnmatched int64
	TotalErrors    int64
	AvgLatencyUs   int64
	StartTime      time.Time
	EndTime        time.Time
	Duration       time.Duration
}

type Collector struct {
	mu      sync.RWMutex
	summary Summary
}

func NewCollector() *Collector {
	return &Collector{
		summary: Summary{
			StartTime: time.Now(),
		},
	}
}

func (c *Collector) RecordProcessed(count int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.summary.TotalProcessed += count
}

func (c *Collector) RecordMatched(count int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.summary.TotalMatched += count
}

func (c *Collector) RecordUnmatched(count int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.summary.TotalUnmatched += count
}

func (c *Collector) RecordError(count int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.summary.TotalErrors += count
}

func (c *Collector) RecordLatency(latencyUs int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.summary.TotalProcessed > 0 {
		c.summary.AvgLatencyUs = (c.summary.AvgLatencyUs + latencyUs) / 2
	} else {
		c.summary.AvgLatencyUs = latencyUs
	}
}

func (c *Collector) GetSummary() Summary {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	summary := c.summary
	summary.EndTime = time.Now()
	summary.Duration = summary.EndTime.Sub(summary.StartTime)
	
	return summary
}

func (s *Summary) String() string {
	return fmt.Sprintf(`
Processing Summary:
==================
Total Processed:  %d
Total Matched:    %d (%.2f%%)
Total Unmatched:  %d (%.2f%%)
Total Errors:     %d
Avg Latency:      %d μs
Duration:         %s
Throughput:       %.2f events/sec
`,
		s.TotalProcessed,
		s.TotalMatched,
		float64(s.TotalMatched)/float64(s.TotalProcessed+1)*100,
		s.TotalUnmatched,
		float64(s.TotalUnmatched)/float64(s.TotalProcessed+1)*100,
		s.TotalErrors,
		s.AvgLatencyUs,
		s.Duration,
		float64(s.TotalProcessed)/s.Duration.Seconds(),
	)
}

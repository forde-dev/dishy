package collector

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/forde-dev/dishy/internal/dish"
)

// History window size is determined by buffer size and polling interval. With defaultBufferSize=300 and 1s interval, we get 5 minutes of history.
const defaultBufferSize = 300 // 5 minutes at 1s interval

// Collector periodically polls the Starlink Dishy and stores metrics.
type Collector struct {
	client   *dish.Client
	interval time.Duration

	mu      sync.RWMutex
	samples []dish.DishStatus
	maxSize int

	events    []dish.ConnectionEvent
	maxEvents int
	lastState string

	downlinkStats    metricStats
	uplinkStats      metricStats
	latencyStats     metricStats
	dropRateStats    metricStats
	snrStats         metricStats
	obstructionStats metricStats

	// Set on first successful history fetch
	historyOnce sync.Once
	history     *dish.DishHistory

	lastErr error
}

type metricStats struct {
	count int
	sum   float64
	min   float64
	max   float64
}

// New creates a Collector that polls at the given interval.
func New(client *dish.Client, interval time.Duration) *Collector {
	return &Collector{
		client:    client,
		interval:  interval,
		samples:   make([]dish.DishStatus, 0, defaultBufferSize),
		maxSize:   defaultBufferSize,
		events:    make([]dish.ConnectionEvent, 0, 100),
		maxEvents: 100,
	}
}

// Run starts the polling loop. Blocks until ctx is cancelled.
func (c *Collector) Run(ctx context.Context) {
	// Fetch initial history for bootstrap data
	c.fetchHistory(ctx)

	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	// Collect an immediate first sample
	c.collect(ctx)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			c.collect(ctx)
		}
	}
}

func (c *Collector) collect(ctx context.Context) {
	status, err := c.client.GetStatus(ctx)
	if err != nil {
		c.mu.Lock()
		c.lastErr = err
		c.addEvent(dish.ConnectionEvent{
			Timestamp: time.Now(),
			Kind:      "error",
			Message:   err.Error(),
		})
		c.mu.Unlock()
		return
	}

	status.Timestamp = time.Now()

	c.mu.Lock()
	defer c.mu.Unlock()

	c.lastErr = nil

	// Track state changes
	if c.lastState != "" && c.lastState != status.State {
		c.addEvent(dish.ConnectionEvent{
			Timestamp: status.Timestamp,
			Kind:      "state_change",
			Message:   c.lastState + " → " + status.State,
		})
	}
	c.lastState = status.State

	// Track obstruction events
	if status.CurrentlyObstructed {
		// Only log if this is a new obstruction (previous sample was not obstructed)
		if len(c.samples) > 0 && !c.samples[len(c.samples)-1].CurrentlyObstructed {
			c.addEvent(dish.ConnectionEvent{
				Timestamp: status.Timestamp,
				Kind:      "obstruction",
				Message:   fmt.Sprintf("Obstructed (%.1f%%)", status.FractionObstructed*100),
			})
		}
	}

	updateMetricStats(&c.downlinkStats, float64(status.DownlinkThroughputBps)/1_000_000)
	updateMetricStats(&c.uplinkStats, float64(status.UplinkThroughputBps)/1_000_000)
	updateMetricStats(&c.latencyStats, float64(status.PopPingLatencyMs))
	updateMetricStats(&c.dropRateStats, float64(status.PopPingDropRate))
	updateMetricStats(&c.snrStats, float64(status.Snr))
	updateMetricStats(&c.obstructionStats, float64(status.FractionObstructed)*100)

	if len(c.samples) >= c.maxSize {
		copy(c.samples, c.samples[1:])
		c.samples[len(c.samples)-1] = *status
	} else {
		c.samples = append(c.samples, *status)
	}
}

func (c *Collector) addEvent(e dish.ConnectionEvent) {
	if len(c.events) >= c.maxEvents {
		copy(c.events, c.events[1:])
		c.events[len(c.events)-1] = e
	} else {
		c.events = append(c.events, e)
	}
}

func (c *Collector) fetchHistory(ctx context.Context) {
	hist, err := c.client.GetHistory(ctx)
	if err != nil {
		return
	}
	c.historyOnce.Do(func() {
		c.history = hist
	})
}

// Latest returns the most recent status sample, or nil if none.
func (c *Collector) Latest() *dish.DishStatus {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if len(c.samples) == 0 {
		return nil
	}
	s := c.samples[len(c.samples)-1]
	return &s
}

// LastError returns the most recent polling error, if any.
func (c *Collector) LastError() error {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.lastErr
}

// SampleCount returns how many samples are buffered.
func (c *Collector) SampleCount() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.samples)
}

// DownlinkHistory returns buffered downlink throughput values in Mbps.
func (c *Collector) DownlinkHistory() []float64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.extractFloat64(func(s *dish.DishStatus) float64 {
		return float64(s.DownlinkThroughputBps) / 1_000_000
	})
}

// UplinkHistory returns buffered uplink throughput values in Mbps.
func (c *Collector) UplinkHistory() []float64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.extractFloat64(func(s *dish.DishStatus) float64 {
		return float64(s.UplinkThroughputBps) / 1_000_000
	})
}

// LatencyHistory returns buffered latency values in ms.
func (c *Collector) LatencyHistory() []float64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.extractFloat64(func(s *dish.DishStatus) float64 {
		return float64(s.PopPingLatencyMs)
	})
}

// DropRateHistory returns buffered ping drop rate values (0-1).
func (c *Collector) DropRateHistory() []float64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.extractFloat64(func(s *dish.DishStatus) float64 {
		return float64(s.PopPingDropRate)
	})
}

// SNRHistory returns buffered signal-to-noise ratio values in dB.
func (c *Collector) SNRHistory() []float64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.extractFloat64(func(s *dish.DishStatus) float64 {
		return float64(s.Snr)
	})
}

// ObstructionHistory returns buffered fraction obstructed values (0-1 as %).
func (c *Collector) ObstructionHistory() []float64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.extractFloat64(func(s *dish.DishStatus) float64 {
		return float64(s.FractionObstructed) * 100
	})
}

// Events returns a copy of the connection event log.
func (c *Collector) Events() []dish.ConnectionEvent {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]dish.ConnectionEvent, len(c.events))
	copy(out, c.events)
	return out
}

// Timestamps returns buffered timestamps.
func (c *Collector) Timestamps() []time.Time {
	c.mu.RLock()
	defer c.mu.RUnlock()
	ts := make([]time.Time, len(c.samples))
	for i := range c.samples {
		ts[i] = c.samples[i].Timestamp
	}
	return ts
}

// BootstrapHistory returns the initial history fetch, if available.
func (c *Collector) BootstrapHistory() *dish.DishHistory {
	return c.history
}

func (c *Collector) extractFloat64(fn func(*dish.DishStatus) float64) []float64 {
	vals := make([]float64, len(c.samples))
	for i := range c.samples {
		vals[i] = fn(&c.samples[i])
	}
	return vals
}

func updateMetricStats(m *metricStats, v float64) {
	if m.count == 0 {
		m.count = 1
		m.sum = v
		m.min = v
		m.max = v
		return
	}

	m.count++
	m.sum += v
	if v < m.min {
		m.min = v
	}
	if v > m.max {
		m.max = v
	}
}

func statsValues(m metricStats) (avg, min, max float64, ok bool) {
	if m.count == 0 {
		return 0, 0, 0, false
	}
	return m.sum / float64(m.count), m.min, m.max, true
}

// DownlinkStats returns lifetime avg/min/max downlink throughput in Mbps.
func (c *Collector) DownlinkStats() (avg, min, max float64, ok bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return statsValues(c.downlinkStats)
}

// UplinkStats returns lifetime avg/min/max uplink throughput in Mbps.
func (c *Collector) UplinkStats() (avg, min, max float64, ok bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return statsValues(c.uplinkStats)
}

// LatencyStats returns lifetime avg/min/max latency in ms.
func (c *Collector) LatencyStats() (avg, min, max float64, ok bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return statsValues(c.latencyStats)
}

// DropRateStats returns lifetime avg/min/max ping drop rate as 0-1 fraction.
func (c *Collector) DropRateStats() (avg, min, max float64, ok bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return statsValues(c.dropRateStats)
}

// SNRStats returns lifetime avg/min/max SNR in dB.
func (c *Collector) SNRStats() (avg, min, max float64, ok bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return statsValues(c.snrStats)
}

// ObstructionStats returns lifetime avg/min/max obstruction as percentage.
func (c *Collector) ObstructionStats() (avg, min, max float64, ok bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return statsValues(c.obstructionStats)
}

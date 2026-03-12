package dish

import "time"

// DishStatus holds the current point-in-time metrics from the dish.
type DishStatus struct {
	// Throughput
	DownlinkThroughputBps float32
	UplinkThroughputBps   float32

	// Latency and packet loss
	PopPingLatencyMs float32
	PopPingDropRate  float32
	Snr              float32

	// Device info
	State           string
	SoftwareVersion string
	HardwareVersion string
	DeviceID        string
	UptimeSeconds   float64

	// Obstruction
	FractionObstructed float32
	CurrentlyObstructed bool

	// Timestamp when this sample was captured
	Timestamp time.Time
}

// DishHistory holds the historical arrays returned by get_history.
type DishHistory struct {
	Current               uint64
	DownlinkThroughputBps []float32
	UplinkThroughputBps   []float32
	PopPingLatencyMs      []float32
	PopPingDropRate       []float32
	Snr                   []float32
}

// ConnectionEvent records a state transition or obstruction event.
type ConnectionEvent struct {
	Timestamp time.Time
	Kind      string // "state_change", "obstruction", "error"
	Message   string
}

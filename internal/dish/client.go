package dish

import (
	"context"
	"fmt"
	"time"

	device "github.com/starlink-community/starlink-grpc-go/pkg/spacex.com/api/device"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const defaultTimeout = 5 * time.Second

// Client communicates with the Starlink Dishy over gRPC.
type Client struct {
	addr   string
	conn   *grpc.ClientConn
	device device.DeviceClient
}

// NewClient creates a new gRPC client for the Starlink Dishy.
func NewClient(addr string) *Client {
	return &Client{addr: addr}
}

// Connect establishes the gRPC connection.
func (c *Client) Connect() error {
	conn, err := grpc.NewClient(c.addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return fmt.Errorf("grpc dial %s: %w", c.addr, err)
	}
	c.conn = conn
	c.device = device.NewDeviceClient(conn)
	return nil
}

// Close shuts down the gRPC connection.
func (c *Client) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

// GetStatus queries the dish for current status metrics.
func (c *Client) GetStatus(ctx context.Context) (*DishStatus, error) {
	ctx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()

	req := &device.Request{
		Request: &device.Request_GetStatus{
			GetStatus: &device.GetStatusRequest{},
		},
	}

	resp, err := c.device.Handle(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("get_status: %w", err)
	}

	dishStatus := resp.GetDishGetStatus()
	if dishStatus == nil {
		return nil, fmt.Errorf("get_status: response did not contain dish status")
	}

	return parseDishStatus(dishStatus), nil
}

// GetHistory queries the dish for historical metrics arrays.
func (c *Client) GetHistory(ctx context.Context) (*DishHistory, error) {
	ctx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()

	req := &device.Request{
		Request: &device.Request_GetHistory{
			GetHistory: &device.GetHistoryRequest{},
		},
	}

	resp, err := c.device.Handle(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("get_history: %w", err)
	}

	dishHistory := resp.GetDishGetHistory()
	if dishHistory == nil {
		return nil, fmt.Errorf("get_history: response did not contain dish history")
	}

	return parseDishHistory(dishHistory), nil
}

func parseDishStatus(s *device.DishGetStatusResponse) *DishStatus {
	ds := &DishStatus{
		DownlinkThroughputBps: s.GetDownlinkThroughputBps(),
		UplinkThroughputBps:   s.GetUplinkThroughputBps(),
		PopPingLatencyMs:      s.GetPopPingLatencyMs(),
		PopPingDropRate:       s.GetPopPingDropRate(),
		Snr:                   s.GetSnr(),
	}

	ds.State = dishStateString(s)

	if info := s.GetDeviceInfo(); info != nil {
		ds.SoftwareVersion = info.GetSoftwareVersion()
		ds.HardwareVersion = info.GetHardwareVersion()
		ds.DeviceID = info.GetId()
	}

	if devState := s.GetDeviceState(); devState != nil {
		ds.UptimeSeconds = float64(devState.GetUptimeS())
	}

	if obs := s.GetObstructionStats(); obs != nil {
		ds.FractionObstructed = obs.GetFractionObstructed()
		ds.CurrentlyObstructed = obs.GetCurrentlyObstructed()
	}

	return ds
}

func dishStateString(s *device.DishGetStatusResponse) string {
	state := s.GetState().String()
	if state != "UNKNOWN" {
		return state
	}

	// Newer firmware can report UNKNOWN while live link metrics are present.
	if s.GetDownlinkThroughputBps() > 0 || s.GetUplinkThroughputBps() > 0 || s.GetPopPingLatencyMs() > 0 || s.GetSnr() > 0 {
		return "CONNECTED"
	}

	return state
}

func parseDishHistory(h *device.DishGetHistoryResponse) *DishHistory {
	return &DishHistory{
		Current:               h.GetCurrent(),
		DownlinkThroughputBps: h.GetDownlinkThroughputBps(),
		UplinkThroughputBps:   h.GetUplinkThroughputBps(),
		PopPingLatencyMs:      h.GetPopPingLatencyMs(),
		PopPingDropRate:       h.GetPopPingDropRate(),
		Snr:                   h.GetSnr(),
	}
}

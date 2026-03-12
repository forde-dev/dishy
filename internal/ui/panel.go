package ui

import "github.com/charmbracelet/lipgloss"

// PanelKind identifies the type of panel.
type PanelKind string

const (
	PanelDownlink    PanelKind = "downlink"
	PanelUplink      PanelKind = "uplink"
	PanelLatency     PanelKind = "latency"
	PanelDropRate    PanelKind = "drop_rate"
	PanelSNR         PanelKind = "snr"
	PanelObstruction PanelKind = "obstruction"
	PanelDeviceInfo  PanelKind = "device_info"
	PanelNetStats    PanelKind = "net_stats"
	PanelConnLog     PanelKind = "conn_log"
)

// PanelCategory groups panels for the picker UI.
type PanelCategory string

const (
	CategoryGraph PanelCategory = "graph"
	CategoryTable PanelCategory = "table"
)

// PanelDef defines a panel type with its metadata.
type PanelDef struct {
	Kind     PanelKind
	Title    string
	Icon     string
	Color    lipgloss.Color
	Category PanelCategory
}

// Panel is an active panel instance in the dashboard.
type Panel struct {
	Def PanelDef
}

// PanelCatalog is the ordered list of all available panel types.
var PanelCatalog = []PanelDef{
	{Kind: PanelDownlink, Title: "Downlink", Icon: "↓ ", Color: colorSecondary, Category: CategoryGraph},
	{Kind: PanelUplink, Title: "Uplink", Icon: "↑ ", Color: colorSecondary, Category: CategoryGraph},
	{Kind: PanelLatency, Title: "Latency", Icon: "⏱ ", Color: colorWarning, Category: CategoryGraph},
	{Kind: PanelDropRate, Title: "Drop Rate", Icon: "⚡", Color: colorDanger, Category: CategoryGraph},
	{Kind: PanelSNR, Title: "SNR", Icon: "📶", Color: colorPrimary, Category: CategoryGraph},
	{Kind: PanelObstruction, Title: "Obstruction", Icon: "🌫 ", Color: colorDanger, Category: CategoryGraph},
	{Kind: PanelDeviceInfo, Title: "Device Info", Icon: "📡", Color: colorPrimary, Category: CategoryTable},
	{Kind: PanelNetStats, Title: "Network Stats", Icon: "📊", Color: colorSecondary, Category: CategoryTable},
	{Kind: PanelConnLog, Title: "Connection Log", Icon: "📋", Color: colorWarning, Category: CategoryTable},
}

// DefaultPanels returns the initial set of panels for a fresh dashboard.
func DefaultPanels() []Panel {
	return []Panel{
		{Def: PanelCatalog[0]}, // Downlink
		{Def: PanelCatalog[1]}, // Uplink
		{Def: PanelCatalog[2]}, // Latency
		{Def: PanelCatalog[6]}, // Device Info (replaces old status panel)
	}
}

// FindDef looks up a PanelDef by kind.
func FindDef(kind PanelKind) (PanelDef, bool) {
	for _, d := range PanelCatalog {
		if d.Kind == kind {
			return d, true
		}
	}
	return PanelDef{}, false
}

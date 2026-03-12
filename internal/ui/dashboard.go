package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/forde-dev/dishy/internal/collector"
	"github.com/forde-dev/dishy/internal/dish"
	"github.com/mattn/go-runewidth"
)

// renderDashboard renders the full TUI layout.
func renderDashboard(c *collector.Collector, panels []Panel, width, height int, focusedIdx int, zoomed, showPicker bool, pickerCursor int) string {
	latest := c.Latest()
	lastErr := c.LastError()

	header := renderHeader(width)

	if latest == nil && lastErr != nil {
		errMsg := errorStyle.Render(fmt.Sprintf("  ⚠ Cannot reach dish: %v", lastErr))
		waiting := labelStyle.Render("  Retrying...")
		return lipgloss.JoinVertical(lipgloss.Left, header, "", errMsg, waiting)
	}

	if latest == nil {
		return lipgloss.JoinVertical(lipgloss.Left, header, "", labelStyle.Render("  Waiting for data from dish..."))
	}

	if len(panels) == 0 {
		hint := labelStyle.Render("  No panels. Press 'a' to add one.")
		return lipgloss.JoinVertical(lipgloss.Left, header, "", hint)
	}

	var grid string

	if zoomed && focusedIdx < len(panels) {
		// Fullscreen: render single panel at full size
		p := panels[focusedIdx]
		panelW := width - 4
		panelH := height - 6
		content := renderPanelContent(p, c, panelW-4, panelH-2)
		style := focusedPanelStyle.Width(panelW).Height(panelH)
		grid = style.Render(content)
	} else {
		// Grid layout
		gridRows := layoutGrid(len(panels), width, height-6)
		var rowStrings []string
		for _, row := range gridRows {
			var rowPanels []string
			for _, slot := range row.Slots {
				p := panels[slot.Index]
				content := renderPanelContent(p, c, slot.Width-4, slot.Height-2)
				style := panelStyle.Width(slot.Width)
				if slot.Index == focusedIdx {
					style = focusedPanelStyle.Width(slot.Width)
				}
				rowPanels = append(rowPanels, style.Height(slot.Height).Render(content))
			}
			rowStrings = append(rowStrings, lipgloss.JoinHorizontal(lipgloss.Top, rowPanels...))
		}
		grid = lipgloss.JoinVertical(lipgloss.Left, rowStrings...)
	}

	statusBar := renderBottomBar(latest, lastErr, c.SampleCount(), width, zoomed)
	view := lipgloss.JoinVertical(lipgloss.Left, header, grid, statusBar)

	if showPicker {
		overlay := renderPicker(pickerCursor, width, height)
		view = overlayCenter(view, overlay, width, height)
	}

	return view
}

// renderPanelContent dispatches rendering based on panel kind.
func renderPanelContent(p Panel, c *collector.Collector, width, height int) string {
	switch p.Def.Kind {
	case PanelDownlink:
		avg, min, max, ok := c.DownlinkStats()
		return renderGraphPanel(p.Def, c.DownlinkHistory(), width, height, avg, min, max, ok)
	case PanelUplink:
		avg, min, max, ok := c.UplinkStats()
		return renderGraphPanel(p.Def, c.UplinkHistory(), width, height, avg, min, max, ok)
	case PanelLatency:
		avg, min, max, ok := c.LatencyStats()
		return renderGraphPanel(p.Def, c.LatencyHistory(), width, height, avg, min, max, ok)
	case PanelDropRate:
		data := c.DropRateHistory()
		// Convert 0-1 to percentage for display
		pct := make([]float64, len(data))
		for i, v := range data {
			pct[i] = v * 100
		}
		avg, min, max, ok := c.DropRateStats()
		return renderGraphPanel(p.Def, pct, width, height, avg*100, min*100, max*100, ok)
	case PanelSNR:
		avg, min, max, ok := c.SNRStats()
		return renderGraphPanel(p.Def, c.SNRHistory(), width, height, avg, min, max, ok)
	case PanelObstruction:
		avg, min, max, ok := c.ObstructionStats()
		return renderGraphPanel(p.Def, c.ObstructionHistory(), width, height, avg, min, max, ok)
	case PanelDeviceInfo:
		return renderDeviceInfoPanel(c, width, height)
	case PanelNetStats:
		return renderNetStatsPanel(c, width, height)
	case PanelConnLog:
		return renderConnLogPanel(c, width, height)
	default:
		return labelStyle.Render("Unknown panel type")
	}
}

// renderGraphPanel renders a sparkline graph panel with title and current value.
func renderGraphPanel(def PanelDef, data []float64, width, height int, avg, min, max float64, hasStats bool) string {
	titleStr := titleStyle.Render(def.Icon + " " + def.Title)

	if len(data) == 0 {
		return lipgloss.JoinVertical(lipgloss.Left, titleStr, labelStyle.Render("No data yet"))
	}

	current := data[len(data)-1]
	unit := unitForPanel(def.Kind)
	currentStr := valueStyle.Render(fmt.Sprintf(" %.1f %s", current, unit))

	statsLine := ""
	chartH := height - 2
	if hasStats {
		statsLine = statSummaryStyle.Render(fmt.Sprintf(" [avg] %.1f  [min] %.1f  [max] %.1f %s\n", avg, min, max, unit))
		chartH = height - 3
	}
	if chartH < 1 {
		chartH = 1
	}

	chart := buildSparkChart(data, width, chartH, def.Color)
	if statsLine == "" {
		return lipgloss.JoinVertical(lipgloss.Left, titleStr+" "+currentStr, chart)
	}

	return lipgloss.JoinVertical(lipgloss.Left, titleStr+" "+currentStr, statsLine, chart)
}

func unitForPanel(kind PanelKind) string {
	switch kind {
	case PanelDownlink, PanelUplink:
		return "Mbps"
	case PanelLatency:
		return "ms"
	case PanelDropRate, PanelObstruction:
		return "%"
	case PanelSNR:
		return "dB"
	default:
		return ""
	}
}

// --- Tabular Panels ---

func renderDeviceInfoPanel(c *collector.Collector, width, height int) string {
	titleStr := titleStyle.Render("📡 Device Info")
	s := c.Latest()
	if s == nil {
		return lipgloss.JoinVertical(lipgloss.Left, titleStr, labelStyle.Render("No data"))
	}

	rows := [][]string{
		{"State", stateEmoji(s.State) + " " + s.State},
		{"Uptime", formatDuration(s.UptimeSeconds)},
		{"Software", s.SoftwareVersion},
		{"Hardware", s.HardwareVersion},
		{"Device ID", s.DeviceID},
		{"Obstructed", fmt.Sprintf("%.1f%%", s.FractionObstructed*100)},
		{"Samples", fmt.Sprintf("%d", c.SampleCount())},
	}

	return lipgloss.JoinVertical(lipgloss.Left, titleStr, renderTable(rows, width))
}

func renderNetStatsPanel(c *collector.Collector, width, height int) string {
	titleStr := titleStyle.Render("📊 Network Stats")
	s := c.Latest()
	if s == nil {
		return lipgloss.JoinVertical(lipgloss.Left, titleStr, labelStyle.Render("No data"))
	}

	downlinkAvg, downlinkMin, downlinkMax, hasDownlinkStats := c.DownlinkStats()
	uplinkAvg, uplinkMin, uplinkMax, hasUplinkStats := c.UplinkStats()
	latencyAvg, latencyMin, latencyMax, hasLatencyStats := c.LatencyStats()
	dropRateAvg, dropRateMin, dropRateMax, hasDropRateStats := c.DropRateStats()
	snrAvg, snrMin, snrMax, hasSNRStats := c.SNRStats()

	rows := [][]string{
		{"Downlink", formatMetricSummary(float64(s.DownlinkThroughputBps)/1_000_000, downlinkAvg, downlinkMin, downlinkMax, hasDownlinkStats, "Mbps", 1)},
		{"Uplink", formatMetricSummary(float64(s.UplinkThroughputBps)/1_000_000, uplinkAvg, uplinkMin, uplinkMax, hasUplinkStats, "Mbps", 1)},
		{"Latency", formatMetricSummary(float64(s.PopPingLatencyMs), latencyAvg, latencyMin, latencyMax, hasLatencyStats, "ms", 1)},
		{"Drop Rate", formatMetricSummary(float64(s.PopPingDropRate)*100, dropRateAvg*100, dropRateMin*100, dropRateMax*100, hasDropRateStats, "%", 2)},
		{"SNR", formatMetricSummary(float64(s.Snr), snrAvg, snrMin, snrMax, hasSNRStats, "dB", 1)},
	}

	// Add sparkline of drop rates
	dropRates := c.DropRateHistory()
	table := renderStyledTable(rows, width)
	if len(dropRates) > 0 {
		sparkWidth := width - 2
		if sparkWidth > 60 {
			sparkWidth = 60
		}
		table += "\n" + labelStyle.Render("Drop Rate:") + "\n" + buildMiniSparkline(dropRates, sparkWidth)
	}

	return lipgloss.JoinVertical(lipgloss.Left, titleStr, table)
}

func formatMetricSummary(current, avg, min, max float64, hasStats bool, unit string, precision int) string {
	format := fmt.Sprintf("%%.%df %%s", precision)
	currentStr := valueStyle.Render(fmt.Sprintf(format, current, unit))
	if !hasStats {
		return currentStr
	}

	statsFormat := fmt.Sprintf("%%.%df", precision)
	summary := fmt.Sprintf(
		"%s | [avg] %s [min] %s [max] %s %s",
		"",
		fmt.Sprintf(statsFormat, avg),
		fmt.Sprintf(statsFormat, min),
		fmt.Sprintf(statsFormat, max),
		unit,
	)

	return currentStr + " " + statSummaryStyle.Render(strings.TrimSpace(summary))
}

func renderConnLogPanel(c *collector.Collector, width, height int) string {
	titleStr := titleStyle.Render("📋 Connection Log")
	events := c.Events()
	if len(events) == 0 {
		return lipgloss.JoinVertical(lipgloss.Left, titleStr, labelStyle.Render("No events yet"))
	}

	// Show most recent events that fit in the panel
	maxLines := height - 1
	if maxLines < 1 {
		maxLines = 1
	}
	start := 0
	if len(events) > maxLines {
		start = len(events) - maxLines
	}

	var lines []string
	for _, e := range events[start:] {
		ts := e.Timestamp.Format("15:04:05")
		icon := "•"
		switch e.Kind {
		case "state_change":
			icon = "⚡"
		case "obstruction":
			icon = "🌫"
		case "error":
			icon = "⚠"
		}
		line := labelStyle.Render(ts) + " " + icon + " " + valueStyle.Render(e.Message)
		lines = append(lines, line)
	}

	return lipgloss.JoinVertical(lipgloss.Left, titleStr, strings.Join(lines, "\n"))
}

// renderTable renders a key-value table.
func renderTable(rows [][]string, width int) string {
	// Find max key width
	maxKeyW := 0
	for _, r := range rows {
		if len(r[0]) > maxKeyW {
			maxKeyW = len(r[0])
		}
	}

	var lines []string
	for _, r := range rows {
		key := fmt.Sprintf("%-*s", maxKeyW+1, r[0])
		lines = append(lines, labelStyle.Render(key)+" "+valueStyle.Render(r[1]))
	}
	return strings.Join(lines, "\n")
}

func renderStyledTable(rows [][]string, width int) string {
	maxKeyW := 0
	for _, r := range rows {
		if len(r[0]) > maxKeyW {
			maxKeyW = len(r[0])
		}
	}

	var lines []string
	for _, r := range rows {
		key := fmt.Sprintf("%-*s", maxKeyW+1, r[0])
		lines = append(lines, labelStyle.Render(key)+" "+r[1])
	}
	return strings.Join(lines, "\n")
}

// --- Picker Overlay ---

func renderPicker(cursor int, width, height int) string {
	title := pickerTitleStyle.Render("  Add Panel")
	var lines []string
	lines = append(lines, title)
	lines = append(lines, "")

	for i, def := range PanelCatalog {
		prefix := "  "
		if i == cursor {
			prefix = pickerCursorStyle.Render("▸ ")
		}
		cat := ""
		if def.Category == CategoryTable {
			cat = labelStyle.Render(" [table]")
		}
		name := def.Icon + " " + def.Title + cat
		if i == cursor {
			name = pickerSelectedStyle.Render(name)
		} else {
			name = pickerItemStyle.Render(name)
		}
		lines = append(lines, prefix+name)
	}

	lines = append(lines, "")
	lines = append(lines, labelStyle.Render("  ↑↓ navigate • enter add • esc cancel"))

	content := strings.Join(lines, "\n")

	pickerW := 40
	if pickerW > width-4 {
		pickerW = width - 4
	}

	return pickerBoxStyle.Width(pickerW).Render(content)
}

// overlayCenter places an overlay string at the center of the background.
func overlayCenter(bg, overlay string, width, height int) string {
	bgLines := strings.Split(bg, "\n")
	overlayLines := strings.Split(overlay, "\n")

	startRow := (height - len(overlayLines)) / 2
	startCol := (width - lipgloss.Width(overlay)) / 2
	if startRow < 0 {
		startRow = 0
	}
	if startCol < 0 {
		startCol = 0
	}

	for len(bgLines) < height {
		bgLines = append(bgLines, strings.Repeat(" ", width))
	}

	for i, line := range overlayLines {
		row := startRow + i
		if row >= len(bgLines) {
			break
		}
		bgLine := bgLines[row]
		// Pad background line to full width
		for lipgloss.Width(bgLine) < width {
			bgLine += " "
		}

		// Replace the section with overlay content
		if startCol > 0 {
			bgLines[row] = prefixToWidth(bgLine, startCol) + line
		} else {
			bgLines[row] = line
		}
	}

	return strings.Join(bgLines, "\n")
}

// prefixToWidth returns a prefix with exact display width w.
// ANSI sequences are stripped and wide runes are measured in terminal cells.
func prefixToWidth(s string, w int) string {
	if w <= 0 {
		return ""
	}

	plain := ansi.Strip(s)
	if runewidth.StringWidth(plain) <= w {
		if pad := w - runewidth.StringWidth(plain); pad > 0 {
			return plain + strings.Repeat(" ", pad)
		}
		return plain
	}

	var b strings.Builder
	cellWidth := 0
	for _, r := range plain {
		rw := runewidth.RuneWidth(r)
		if rw < 0 {
			rw = 0
		}
		if cellWidth+rw > w {
			break
		}
		b.WriteRune(r)
		cellWidth += rw
		if cellWidth == w {
			break
		}
	}

	if pad := w - cellWidth; pad > 0 {
		b.WriteString(strings.Repeat(" ", pad))
	}

	return b.String()
}

func renderHeader(width int) string {
	title := headerStyle.Width(width).Render("🛰  Dishy — Starlink Monitor")
	return title
}

func renderBottomBar(s *dish.DishStatus, lastErr error, samples int, width int, zoomed bool) string {
	hints := "quit: [q] focus: [tab] zoom: [enter] add: [a] remove: [d]"
	if zoomed {
		hints = "esc:back [q] :quit"
	}
	left := statusBarStyle.Render(fmt.Sprintf("  %s │ %d samples │ %s", hints, samples, s.DeviceID))
	if lastErr != nil {
		left += errorStyle.Render(fmt.Sprintf(" │ err: %v", lastErr))
	}
	return left
}

// --- Helpers ---

func formatDuration(seconds float64) string {
	d := time.Duration(seconds) * time.Second
	days := int(d.Hours()) / 24
	hours := int(d.Hours()) % 24
	mins := int(d.Minutes()) % 60
	if days > 0 {
		return fmt.Sprintf("%dd %dh %dm", days, hours, mins)
	}
	if hours > 0 {
		return fmt.Sprintf("%dh %dm", hours, mins)
	}
	return fmt.Sprintf("%dm", mins)
}

func stateEmoji(state string) string {
	switch state {
	case "CONNECTED":
		return "🟢"
	case "SEARCHING", "BOOTING":
		return "🟡"
	default:
		return "🔴"
	}
}

// buildSparkChart renders a bar-chart using Unicode block characters.
// Each column is one data point, filled from bottom up with ▁▂▃▄▅▆▇█.
func buildSparkChart(data []float64, width, height int, color lipgloss.Color) string {
	if width <= 0 || height <= 0 || len(data) == 0 {
		return ""
	}

	if len(data) > width {
		data = data[len(data)-width:]
	}

	// Find min/max for scaling
	minVal, maxVal := data[0], data[0]
	for _, v := range data {
		if v < minVal {
			minVal = v
		}
		if v > maxVal {
			maxVal = v
		}
	}

	// Reserve room for Y-axis labels so chart rows stay within panel width.
	maxLabel := fmt.Sprintf("%.0f", maxVal)
	minLabel := fmt.Sprintf("%.0f", minVal)
	labelW := len(maxLabel)
	if len(minLabel) > labelW {
		labelW = len(minLabel)
	}

	plotW := width - labelW - 1
	if plotW < 1 {
		plotW = 1
		labelW = 0
	}

	if len(data) > plotW {
		data = data[len(data)-plotW:]
		minVal, maxVal = data[0], data[0]
		for _, v := range data {
			if v < minVal {
				minVal = v
			}
			if v > maxVal {
				maxVal = v
			}
		}
		maxLabel = fmt.Sprintf("%.0f", maxVal)
		minLabel = fmt.Sprintf("%.0f", minVal)
	}

	// Ensure a minimum range so small variations don't fill the chart
	valRange := maxVal - minVal
	if valRange < 1e-9 {
		midVal := (maxVal + minVal) / 2
		if midVal > 1 {
			minVal = midVal * 0.9
			maxVal = midVal * 1.1
		} else {
			minVal = 0
			maxVal = 1
		}
		valRange = maxVal - minVal
	}

	sparkChars := []rune{' ', '▁', '▂', '▃', '▄', '▅', '▆', '▇', '█'}
	totalSubLevels := height * 8
	style := lipgloss.NewStyle().Foreground(color)

	// Pre-compute sub-character height for each data point
	subHeights := make([]int, len(data))
	for i, v := range data {
		normalized := (v - minVal) / valRange
		if normalized < 0 {
			normalized = 0
		} else if normalized > 1 {
			normalized = 1
		}
		subHeights[i] = int(normalized * float64(totalSubLevels))
		if subHeights[i] > totalSubLevels {
			subHeights[i] = totalSubLevels
		}
	}

	// Build rows from top (row 0) to bottom (row height-1)
	rows := make([]string, height)
	for row := 0; row < height; row++ {
		var sb strings.Builder
		rowFromBottom := height - 1 - row
		rowBaseSub := rowFromBottom * 8

		for _, sh := range subHeights {
			if sh >= rowBaseSub+8 {
				sb.WriteRune('█')
			} else if sh > rowBaseSub {
				sb.WriteRune(sparkChars[sh-rowBaseSub])
			} else {
				sb.WriteRune(' ')
			}
		}
		rows[row] = style.Render(sb.String())
	}

	// Y-axis labels
	labeled := make([]string, height)
	for i, row := range rows {
		if labelW == 0 {
			labeled[i] = row
			continue
		}

		var label string
		if i == 0 {
			label = fmt.Sprintf("%*s", labelW, maxLabel)
		} else if i == height-1 {
			label = fmt.Sprintf("%*s", labelW, minLabel)
		} else {
			label = strings.Repeat(" ", labelW)
		}
		labeled[i] = labelStyle.Render(label) + "│" + row
	}

	return strings.Join(labeled, "\n")
}

// buildMiniSparkline renders a single-line sparkline for drop rate etc.
func buildMiniSparkline(data []float64, width int) string {
	if len(data) > width {
		data = data[len(data)-width:]
	}

	maxVal := 0.0
	for _, v := range data {
		if v > maxVal {
			maxVal = v
		}
	}
	if maxVal == 0 {
		maxVal = 1
	}

	sparkChars := []rune{'▁', '▂', '▃', '▄', '▅', '▆', '▇', '█'}
	var sb strings.Builder
	for _, v := range data {
		normalized := v / maxVal
		idx := int(normalized * float64(len(sparkChars)-1))
		if idx >= len(sparkChars) {
			idx = len(sparkChars) - 1
		}
		if idx < 0 {
			idx = 0
		}
		sb.WriteRune(sparkChars[idx])
	}

	return lipgloss.NewStyle().Foreground(colorDanger).Render(sb.String())
}

package ui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/forde-dev/dishy/internal/collector"
)

// tickMsg fires periodically to trigger re-render.
type tickMsg time.Time

// Model is the Bubble Tea application model.
type Model struct {
	collector    *collector.Collector
	width        int
	height       int
	panels       []Panel
	focusedIdx   int
	zoomed       bool
	showPicker   bool
	pickerCursor int
	tickInterval time.Duration
	quitting     bool
}

// NewModel creates a new TUI model.
func NewModel(c *collector.Collector, tickInterval time.Duration) Model {
	return Model{
		collector:    c,
		panels:       DefaultPanels(),
		tickInterval: tickInterval,
	}
}

// Init implements tea.Model.
func (m Model) Init() tea.Cmd {
	return tea.Batch(
		tickCmd(m.tickInterval),
	)
}

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.showPicker {
			return m.updatePicker(msg)
		}
		return m.updateNormal(msg)

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tickMsg:
		return m, tickCmd(m.tickInterval)
	}

	return m, nil
}

func (m Model) updateNormal(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		m.quitting = true
		return m, tea.Quit
	case "tab":
		if len(m.panels) > 0 {
			m.focusedIdx = (m.focusedIdx + 1) % len(m.panels)
		}
	case "shift+tab":
		if len(m.panels) > 0 {
			m.focusedIdx = (m.focusedIdx + len(m.panels) - 1) % len(m.panels)
		}
	case "enter":
		if len(m.panels) > 0 {
			m.zoomed = !m.zoomed
		}
	case "esc":
		m.zoomed = false
	case "d":
		if len(m.panels) > 1 && !m.zoomed {
			m.panels = append(m.panels[:m.focusedIdx], m.panels[m.focusedIdx+1:]...)
			if m.focusedIdx >= len(m.panels) {
				m.focusedIdx = len(m.panels) - 1
			}
		}
	case "a":
		if !m.zoomed {
			m.showPicker = true
			m.pickerCursor = 0
		}
	}
	return m, nil
}

func (m Model) updatePicker(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "a":
		m.showPicker = false
	case "up", "k":
		if m.pickerCursor > 0 {
			m.pickerCursor--
		}
	case "down", "j":
		if m.pickerCursor < len(PanelCatalog)-1 {
			m.pickerCursor++
		}
	case "enter":
		def := PanelCatalog[m.pickerCursor]
		m.panels = append(m.panels, Panel{Def: def})
		m.focusedIdx = len(m.panels) - 1
		m.showPicker = false
	case "q", "ctrl+c":
		m.quitting = true
		return m, tea.Quit
	}
	return m, nil
}

// View implements tea.Model.
func (m Model) View() string {
	if m.quitting {
		return ""
	}

	w := m.width
	h := m.height
	if w == 0 {
		w = 80
	}
	if h == 0 {
		h = 24
	}

	return renderDashboard(m.collector, m.panels, w, h, m.focusedIdx, m.zoomed, m.showPicker, m.pickerCursor)
}

func tickCmd(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

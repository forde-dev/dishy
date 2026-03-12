package ui

// PanelSlot holds the computed dimensions for one panel in the grid.
type PanelSlot struct {
	Index  int // index into the panels slice
	Width  int
	Height int
}

// GridRow is a row of panel slots.
type GridRow struct {
	Slots []PanelSlot
}

// layoutGrid computes a grid of panel slots for n panels.
// Adapts layout based on count:
//
//	1 → 1 row of 1
//	2 → 1 row of 2
//	3 → 1 row of 2 + 1 row of 1 (last panel full-width)
//	4 → 2 rows of 2
//	5 → 2 rows of 2 + 1 row of 1
//	6 → 3 rows of 2
//	etc.
func layoutGrid(n, totalWidth, totalHeight int) []GridRow {
	if n <= 0 {
		return nil
	}

	// Determine number of rows and columns
	cols := 2
	if n == 1 {
		cols = 1
	}

	rows := (n + cols - 1) / cols // ceiling division
	rowHeight := (totalHeight - 2) / rows
	if rowHeight < 6 {
		rowHeight = 6
	}

	// Each panel has a rounded border (1+1) and padding (1+1) = 4 chars of
	// horizontal overhead. Subtract that per column so the row fits exactly.
	colWidth := (totalWidth - 2*cols) / cols
	if colWidth < 30 {
		colWidth = 30
	}

	var grid []GridRow
	idx := 0
	for r := 0; r < rows; r++ {
		remaining := n - idx
		rowCols := cols
		if remaining < cols {
			rowCols = remaining
		}

		w := colWidth
		if rowCols == 1 {
			w = totalWidth - 2 // single panel gets full width minus its own border+padding
		}

		var slots []PanelSlot
		for c := 0; c < rowCols; c++ {
			slots = append(slots, PanelSlot{
				Index:  idx,
				Width:  w,
				Height: rowHeight,
			})
			idx++
		}
		grid = append(grid, GridRow{Slots: slots})
	}

	return grid
}

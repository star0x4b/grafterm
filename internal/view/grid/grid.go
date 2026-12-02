package grid

import (
	"fmt"
	"math"
	"sort"

	"github.com/slok/grafterm/internal/model"
)

const (
	maxWidthPercent = 100
)

// Element is a "placeable" element on the grid, depending on the
// implementation of the renderer will be created in one way or another.
type Element struct {
	// Percent size is the percent of the total in the horizontal axis.
	PercentSize int
	// Empty marks the element as an empty block that will not be used.
	Empty bool
	// Widget is the widget to be placed.
	Widget model.Widget
	// Rows, when set, makes the element a column split into rows, so
	// widgets on a fixed grid can span more than one row (gridPos.h).
	Rows []*Row
}

// Row is composed by multiple elements.
type Row struct {
	// Elements are the elements that will be placed on the row. The
	// elements of a row are horizontally placed. also known as
	// the X axis.
	Elements []*Element
	// PercentSize is the size in percentage of the total vertical axis.
	PercentSize int
}

// Grid is the grid itself, it's composed by rows that inside of the rows
// are the columns, the elements are the columns.
//
// ----------------------------------------------------
// [------element------] [--element--] [---element---]
// ----------------------------------------------------
// [element] [element] [------------element----------]
// ----------------------------------------------------
// [-element-]       [----element----]        [element]
// ----------------------------------------------------
type Grid struct {
	// Is the max size of the X axis. This is equal to a 100 percentage.
	MaxWidth int
	// Is the max size of the y axis. This is equal to a 100 percentage.
	MaxHeight int
	// Rows are the rows the grid has (inside the rows are the columns).
	// the rows are vertically placed, also know as the Y axis.
	Rows []*Row
}

// NewAdaptiveGrid returns a grid that places the widgets in the received order
// without checking its position (x, y) only using the size of the widgets.
// It will adapt the rows dinamically so the widgets that are bigger than the empty
// space on the row, will be placed in the next row an so own, on after the other
// creating new rows until all the widgets have been placed.
func NewAdaptiveGrid(maxWidth int, widgets []model.Widget) (*Grid, error) {
	d := &Grid{
		MaxWidth: maxWidth,
	}

	d.fillAdaptiveGrid(widgets)
	return d, nil
}

func (g *Grid) fillAdaptiveGrid(widgets []model.Widget) {
	g.Rows = []*Row{}
	filledRow := 0
	currentRow := 0
	for _, cfg := range widgets {
		// Initial row check existence.
		if len(g.Rows) <= currentRow {
			g.Rows = append(g.Rows, &Row{})
		}

		r := g.Rows[currentRow]

		// Create the widget element.
		e := &Element{
			PercentSize: percent(cfg.GridPos.W, g.MaxWidth),
			Widget:      cfg,
		}

		// To get he correct row of the widget then we need to see if
		// the widget is from this row or next row .
		// TODO(slok): check if widget is greater than grid totalX
		if filledRow+e.PercentSize > maxWidthPercent {
			// If there is spare space on the row, before creating a new row
			// create an empty widget to fill the row until the end.
			if filledRow < maxWidthPercent {
				r.Elements = append(r.Elements, &Element{
					Empty:       true,
					PercentSize: maxWidthPercent - filledRow,
				})
			}

			// Next and new row.
			currentRow++
			filledRow = 0
			g.Rows = append(g.Rows, &Row{})
			r = g.Rows[currentRow]
		}

		// Add widget to row.
		filledRow += e.PercentSize
		r.Elements = append(r.Elements, e)
	}

	// Set the size of the rows, the rows have been dinamically created so until
	// we had all the rows we can't be sure what is the total of the vertical axis,
	// set the same vertical percent size of the rows to all the rows
	// (e.g 4 rows of 25% or 3 rows of 33% or 10 rows of 10% ).
	totalRows := len(g.Rows) // This is the 100%.
	for _, row := range g.Rows {
		row.PercentSize = percent(1, totalRows)
	}
}

// NewFixedGrid returns a new grid using a fixed grid, it will place the
// widgets in their x, y position and size them with w and h (rows, default 1).
// The space is cut into rows and columns wherever no widget crosses the cut, so a
// widget taller than one row ends up next to a column of shorter widgets.
func NewFixedGrid(maxWidth int, widgets []model.Widget) (*Grid, error) {
	maxHeight := 0
	for _, w := range widgets {
		if bottom := w.GridPos.Y + height(w); bottom > maxHeight {
			maxHeight = bottom
		}
	}

	sortwidgets(widgets)
	rows, err := fixedRows(widgets, area{x1: maxWidth, y1: maxHeight})
	if err != nil {
		return nil, err
	}

	return &Grid{
		MaxHeight: maxHeight,
		MaxWidth:  maxWidth,
		Rows:      rows,
	}, nil
}

// area is a rectangle on a fixed grid, [x0, x1) x [y0, y1).
type area struct{ x0, x1, y0, y1 int }

func height(w model.Widget) int {
	if w.GridPos.H > 0 {
		return w.GridPos.H
	}
	return 1
}

func ySpan(w model.Widget) (int, int) { return w.GridPos.Y, w.GridPos.Y + height(w) }
func xSpan(w model.Widget) (int, int) { return w.GridPos.X, w.GridPos.X + w.GridPos.W }

// crossed returns true when any widget spans over the cut.
func crossed(widgets []model.Widget, cut int, span func(model.Widget) (int, int)) bool {
	for _, w := range widgets {
		if a, b := span(w); a < cut && cut < b {
			return true
		}
	}
	return false
}

// isEdge returns true when a widget starts or ends at x, so gaps stay one empty column.
func isEdge(widgets []model.Widget, x int) bool {
	for _, w := range widgets {
		if a, b := xSpan(w); a == x || b == x {
			return true
		}
	}
	return false
}

// inside returns the widgets that start within [from, to).
func inside(widgets []model.Widget, from, to int, span func(model.Widget) (int, int)) []model.Widget {
	res := []model.Widget{}
	for _, w := range widgets {
		if a, _ := span(w); a >= from && a < to {
			res = append(res, w)
		}
	}
	return res
}

// fixedRows cuts the area into rows wherever no widget crosses the cut.
func fixedRows(widgets []model.Widget, a area) ([]*Row, error) {
	rows := []*Row{}
	start := a.y0
	for y := a.y0 + 1; y <= a.y1; y++ {
		if y < a.y1 && crossed(widgets, y, ySpan) {
			continue
		}
		elements, err := fixedColumns(inside(widgets, start, y, ySpan), area{x0: a.x0, x1: a.x1, y0: start, y1: y})
		if err != nil {
			return nil, err
		}
		rows = append(rows, &Row{
			PercentSize: percent(y-start, a.y1-a.y0),
			Elements:    elements,
		})
		start = y
	}
	return rows, nil
}

// fixedColumns cuts a row into columns wherever no widget crosses the cut. A column
// holding more than one widget (a taller neighbour made the row) is split into rows again.
func fixedColumns(widgets []model.Widget, a area) ([]*Element, error) {
	elements := []*Element{}
	start := a.x0
	for x := a.x0 + 1; x <= a.x1; x++ {
		if x < a.x1 && (crossed(widgets, x, xSpan) || !isEdge(widgets, x)) {
			continue
		}
		col := inside(widgets, start, x, xSpan)
		e := &Element{PercentSize: percent(x-start, a.x1-a.x0)}
		switch {
		case len(col) == 0:
			e.Empty = true
		case len(col) == 1 && col[0].GridPos.Y == a.y0 && height(col[0]) == a.y1-a.y0:
			e.Widget = col[0]
		default:
			// Splitting needs a row cut inside the column, otherwise widgets overlap
			// and we would recurse forever.
			hasCut := false
			for y := a.y0 + 1; y < a.y1; y++ {
				if !crossed(col, y, ySpan) {
					hasCut = true
					break
				}
			}
			if !hasCut {
				return nil, fmt.Errorf("widgets overlap on the fixed grid (x %d-%d, y %d-%d)", start, x, a.y0, a.y1)
			}
			rows, err := fixedRows(col, area{x0: start, x1: x, y0: a.y0, y1: a.y1})
			if err != nil {
				return nil, err
			}
			e.Rows = rows
		}
		elements = append(elements, e)
		start = x
	}
	return elements, nil
}

func percent(value, total int) int {
	perc := float64(value) * 100 / float64(total)
	return int(math.Round(perc))
}

// sortwidgets sorts the widgets in left-right and top-down
// order.
func sortwidgets(widgets []model.Widget) {
	sort.Slice(widgets, func(i, j int) bool {
		gpi := widgets[i].GridPos
		gpj := widgets[j].GridPos

		switch {
		case gpi.Y > gpj.Y:
			return false
		case gpi.Y < gpj.Y:
			return true
		case gpi.X < gpj.X:
			return true
		case gpi.X > gpj.X:
			return false
		// If are the same then doesn't matter, we shouldn't reach here.
		default:
			return true
		}
	})
}

package termdash

import (
	"github.com/mum4k/termdash/cell"
	"github.com/mum4k/termdash/container"
	"github.com/mum4k/termdash/container/grid"
	"github.com/mum4k/termdash/linestyle"
	"github.com/mum4k/termdash/widgets/donut"

	"github.com/slok/grafterm/internal/model"
)

// gauge satisfies render.GaugeWidget interface.
type gauge struct {
	cfg model.Widget

	widget  *donut.Donut
	element grid.Element
	color   cell.Color
}

func newGauge(cfg model.Widget) (*gauge, error) {
	// Create the widget.
	donut, err := donut.New(donut.CellOpts(cell.FgColor(cell.ColorWhite)))
	if err != nil {
		return nil, err
	}

	// Create the element using the new widget.
	element := grid.Widget(donut,
		container.Border(linestyle.Light),
		container.BorderTitle(cfg.Title),
	)

	return &gauge{
		widget:  donut,
		cfg:     cfg,
		element: element,
		color:   cell.ColorWhite,
	}, nil
}

func (g *gauge) getElement() grid.Element {
	return g.element
}

func (g *gauge) GetWidgetCfg() model.Widget {
	return g.cfg
}

func (g *gauge) Sync(isPercent bool, value float64) error {
	var err error
	colorOpt := donut.CellOpts(cell.FgColor(g.color))
	if isPercent {
		err = g.widget.Percent(int(value), colorOpt)
	} else {
		max := float64(g.cfg.Gauge.Max)
		if max < value {
			max = value
		}
		err = g.widget.Absolute(int(value), int(max), colorOpt)
	}

	if err != nil {
		return err
	}

	return nil
}

func (g *gauge) SetColor(hexColor string) error {
	color, err := colorHexToTermdash(hexColor)
	if err != nil {
		return err
	}

	// Applied on the next Sync through the donut's per-call options, instead of
	// copying a new Donut (and its mutex) over the one the renderer may be drawing.
	g.color = color
	return nil
}

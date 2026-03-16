package plots

import (
	"fmt"
	"image/color"

	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg"
	"gonum.org/v1/plot/vg/draw"
)

// XYs converts the floats to XYs
func XYs(points []float64) plotter.XYs {
	pts := make(plotter.XYs, len(points))
	for i := range points {
		pts[i].X = float64(i)
		pts[i].Y = points[i]
	}
	return pts
}

// LineProperty are the line properties. To draw lines, specify its
// color, width or dashes. Default default values are used when needed.
// To draw points, specify its Glyph, color or radius. Default values are
// used when needed.
// type LineProperty struct {
// 	Width       vg.Length        // Line width.
// 	Color       color.Color      // Line color.
// 	Dashes      []vg.Length      // Line dashes.
// 	DashOffs    vg.Length        // Dashes offset.
// 	Glyph       draw.GlyphDrawer // Glyph to draw.
// 	GlyphColor  color.Color      // Glyph color.
// 	GlyphRadius vg.Length        // Glyph size.
// }

// Line is a line to be drawn with its properties. To draw lines, specify its
// color, width or dashes. Default default values are used when needed.
// To draw points, specify its Glyph, color or radius. Default values are
// used when needed.
type Line struct {
	Label       string           // Line label for the legend, not in legend if empty.
	Points      plotter.XYer     // Line points.
	Width       vg.Length        // Line width.
	Color       color.Color      // Line color.
	Dashes      []vg.Length      // Line dashes.
	DashOffs    vg.Length        // Dashes offset.
	Glyph       draw.GlyphDrawer // Glyph to draw.
	GlyphColor  color.Color      // Glyph color.
	GlyphRadius vg.Length        // Glyph size.
}

// Lines is a set of lines to be drawn.
type Lines struct {
	Title  string      // Line plot title.
	XLabel string      // X axis label, none if empty.
	YLabel string      // Y axis label, none if empty.
	Lines  []Line      // Lines to draw in plot.
	GridX  bool        // Show X grid.
	GridY  bool        // Show Y grid.
	XDim   vg.Length   // X dimension of saved plot, use default if 0.
	YDim   vg.Length   // Y dimension of saved plot, use default if 0.
	XMin   float64     // minimum x value, use value range if equal to XMax.
	XMax   float64     // maximum x value, use value range if equal to XMin.
	YMin   float64     // minimum y value, use value range if equal to YMax.
	YMax   float64     // maximum y value, use value range if equal to YMin.
	Legend plot.Legend // Legend.
}

// MakeLinePlot generates the line plot.
func MakeLinePlot(lines Lines, fileNames ...string) error {
	p := plot.New()
	if lines.Legend.Left {
		p.Legend.Left = lines.Legend.Left
	}
	p.Legend.Top = lines.Legend.Top
	p.Legend.Left = lines.Legend.Left
	p.Legend.Padding = lines.Legend.Padding
	p.Legend.XOffs = lines.Legend.XOffs
	p.Legend.YOffs = lines.Legend.YOffs
	if lines.Legend.ThumbnailWidth != 0 {
		p.Legend.ThumbnailWidth = lines.Legend.ThumbnailWidth
	}
	p.Legend.TextStyle.Color = lines.Legend.TextStyle.Color
	p.Legend.TextStyle.Rotation = lines.Legend.TextStyle.Rotation
	p.Legend.TextStyle.XAlign = lines.Legend.TextStyle.XAlign
	p.Legend.TextStyle.YAlign = lines.Legend.TextStyle.YAlign
	if lines.Legend.TextStyle.Font.Typeface != "" {
		p.Legend.TextStyle.Font = lines.Legend.TextStyle.Font
	}

	p.Title.Text = lines.Title
	p.X.Label.Text = lines.XLabel
	p.Y.Label.Text = lines.YLabel
	if lines.GridX || lines.GridY {
		grid := plotter.NewGrid()
		if !lines.GridY {
			grid.Vertical.Width = 0
		} else if !lines.GridX {
			grid.Horizontal.Width = 0
		}
		p.Add(grid)
	}
	for i := range lines.Lines {
		err := Add(p, lines.Lines[i])
		if err != nil {
			return fmt.Errorf("line plot '%s': %w", lines.Lines[i].Label, err)
		}
	}
	if lines.XMin != lines.XMax {
		p.X.Min = lines.XMin
		p.X.Max = lines.XMax
	}
	if lines.YMin != lines.YMax {
		p.Y.Min = lines.YMin
		p.Y.Max = lines.YMax
	}

	xDim, yDim := lines.XDim, lines.YDim
	if xDim == 0 {
		xDim = 15 * vg.Centimeter
	}
	if yDim == 0 {
		yDim = 15 * vg.Centimeter
	}
	for _, fileName := range fileNames {
		err := p.Save(xDim, yDim, fileName)
		if err != nil {
			return fmt.Errorf("line plot: %w", err)
		}
	}
	return nil
}

// Add adds the points to the plot using the given style options.
func Add(plt *plot.Plot, line Line) error {
	var hasProperty bool
	if line.Color != nil || line.Width != 0 ||
		line.Dashes != nil || line.DashOffs != 0 {
		hasProperty = true
		if line.Color == nil {
			line.Color = rgb(20, 20, 20)
		}
		if line.Width == 0 {
			line.Width = vg.Points(1)
		}
		if line.DashOffs != 0 {
			if line.Dashes == nil {
				line.Dashes = Dashes.Id(0)
			}
		}
	}
	if line.Glyph != nil || line.GlyphColor != nil || line.GlyphRadius != 0 {
		hasProperty = true
		if line.Glyph == nil {
			line.Glyph = Glyphs.Id(0)
		}
		if line.GlyphColor == nil {
			line.GlyphColor = line.Color
			if line.GlyphColor == nil {
				line.GlyphColor = rgb(20, 20, 20)
			}
			if line.GlyphRadius == 0 {
				line.GlyphRadius = line.Width + vg.Points(1)
			}
		}
	}
	if !hasProperty {
		line.Color = rgb(20, 20, 20)
		line.Width = vg.Points(1)
	}

	var l *plotter.Line
	var s *plotter.Scatter
	xys, err := plotter.CopyXYs(line.Points)
	if err != nil {
		return err
	}
	if line.Width != 0 {
		l = &plotter.Line{
			XYs: xys,
			LineStyle: draw.LineStyle{
				Color:    line.Color,
				Width:    line.Width,
				Dashes:   line.Dashes,
				DashOffs: line.DashOffs,
			},
		}
	}
	if line.GlyphRadius != 0 {
		s = &plotter.Scatter{
			XYs: xys,
			GlyphStyle: draw.GlyphStyle{
				Shape:  line.Glyph,
				Color:  line.GlyphColor,
				Radius: line.GlyphRadius,
			},
		}
	}
	switch {
	case l != nil && s != nil:
		plt.Add(l, s)
	case l != nil && s == nil:
		plt.Add(l)
	case l == nil && s != nil:
		plt.Add(s)
	}
	if line.Label != "" {
		switch {
		case l != nil && s != nil:
			plt.Legend.Add(line.Label, l, s)
		case l != nil && s == nil:
			plt.Legend.Add(line.Label, l)
		case l == nil && s != nil:
			plt.Legend.Add(line.Label, s)
		}
	}
	return nil
}

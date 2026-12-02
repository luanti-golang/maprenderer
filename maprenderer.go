package maprenderer

import (
	"image"
	"image/color"
	"math"

	"github.com/luanti-golang/types"
)

type MapRenderOpts struct {
	// HeightShading shades the terrain by its height difference to the west and north neighbors,
	// as if lit from the north-west (top-left of the image). Replaces the default one-node neighbor shadows.
	HeightShading bool
	// ContourInterval draws a darker contour line every n nodes of height, 0 disables the lines
	ContourInterval int
	// ElevationTint brightens the highest and darkens the lowest terrain by up to this amount,
	// relative to the y-range of the render, 0 disables the tint
	ElevationTint int
}

func NewDefaultMapRenderOpts() *MapRenderOpts {
	return &MapRenderOpts{}
}

const (
	// brightness change per node of height difference to a neighbor
	heightShadingFactor = 8
	// maximum brightness change of the height shading
	heightShadingLimit = 40
	// brightness change of a contour line
	contourAdjust = -30
	// marks a column without any rendered node
	noHeight = math.MinInt
)

func RenderMap(na types.NodeAccessor, cr types.ColorResolver, from, to *types.Pos, opts *MapRenderOpts) (*image.NRGBA, error) {
	if opts == nil {
		opts = NewDefaultMapRenderOpts()
	}

	// from = lowest, to = highest
	from, to = types.SortPos(from, to)
	cr = cachedColorResolver(cr)
	search_dir := &types.Pos{0, -1, 0}

	width := to.X() - from.X() + 1
	depth := to.Z() - from.Z() + 1

	// per-column results of the first pass, indexed by the image pixel (x + y*width)
	colors := make([]*color.RGBA, width*depth)
	heights := make([]int, width*depth)

	for x := from.X(); x <= to.X(); x++ {
		for z := from.Z(); z <= to.Z(); z++ {
			i := (x - from.X()) + (to.Z()-z)*width
			heights[i] = noHeight

			// top-down search
			nodes, err := Probe(from, to, types.NewPos(x, to.Y(), z), search_dir, na, cr, false)
			if err != nil {
				return nil, err
			}

			if len(nodes) < 1 {
				continue
			}

			top_node := nodes[0]
			heights[i] = top_node.Pos.Y()
			c := top_node.Color

			if len(nodes) == 1 && top_node.Color.A == 255 {
				// a single opaque node
				if !opts.HeightShading {
					c, err = neighborShadows(na, cr, top_node, c)
					if err != nil {
						return nil, err
					}
				}
			} else {
				// multiple nodes with alpha channel
				c = nodes[len(nodes)-1].Color

				// bottom up color blending
				for i := len(nodes) - 2; i >= 0; i-- {
					node := nodes[i]
					c = BlendColor(c, node.Color, 3)
				}
			}

			colors[i] = c
		}
	}

	img := image.NewNRGBA(image.Rect(0, 0, width, depth))
	for y := 0; y < depth; y++ {
		for x := 0; x < width; x++ {
			i := x + y*width
			c := colors[i]
			if c == nil {
				continue
			}

			h := heights[i]
			// west and north neighbors (left and above in the image), the own height outside of the image or above empty columns
			hw, hn := h, h
			if x > 0 && heights[i-1] != noHeight {
				hw = heights[i-1]
			}
			if y > 0 && heights[i-width] != noHeight {
				hn = heights[i-width]
			}

			adjust := 0
			if opts.HeightShading {
				// higher than the neighbors towards the light: brighter, lower: darker
				adjust += clampInt(((h-hw)+(h-hn))*heightShadingFactor, -heightShadingLimit, heightShadingLimit)
			}
			if opts.ElevationTint != 0 {
				adjust += elevationTint(h, from.Y(), to.Y(), opts.ElevationTint)
			}
			if opts.ContourInterval > 0 && isContour(h, hw, hn, opts.ContourInterval) {
				adjust += contourAdjust
			}
			if adjust != 0 {
				c = ColorAdjust(c, adjust)
			}

			// the color values are not alpha-premultiplied, set them as-is
			img.SetNRGBA(x, y, color.NRGBA{R: c.R, G: c.G, B: c.B, A: c.A})
		}
	}

	return img, nil
}

// neighborShadows darkens the color for view-blocking neighbors and lightens it if no nodes are directly nearby
func neighborShadows(na types.NodeAccessor, cr types.ColorResolver, top_node *NodeWithColor, c *color.RGBA) (*color.RGBA, error) {
	// add shadows for view-blocking neighbors
	for _, above_pos := range []*types.Pos{{-1, 1, 0}, {0, 1, 1}} {
		nn, err := na(top_node.Pos.Add(above_pos))
		if err != nil {
			return nil, err
		}
		if isRenderable(nn) && cr(nn.Name, 0) != nil {
			c = ColorAdjust(c, -10)
		}
	}

	// lighten up if no nodes directly nearby
	for _, near_pos := range []*types.Pos{{-1, 0, 0}, {0, 0, 1}} {
		nn, err := na(top_node.Pos.Add(near_pos))
		if err != nil {
			return nil, err
		}
		if !isRenderable(nn) || cr(nn.Name, 0) == nil {
			c = ColorAdjust(c, 10)
		}
	}

	return c, nil
}

// elevationTint maps the height linearly from -strength (min_y) to +strength (max_y)
func elevationTint(h, min_y, max_y, strength int) int {
	span := max_y - min_y
	if span <= 0 {
		return 0
	}
	return (2*(h-min_y) - span) * strength / span
}

// isContour returns true if a contour line passes between the column and its west or north neighbor.
// Only the higher side of the step is marked to get one pixel wide lines.
func isContour(h, hw, hn, interval int) bool {
	band := floorDiv(h, interval)
	return band > floorDiv(hw, interval) || band > floorDiv(hn, interval)
}

// floorDiv divides and rounds towards negative infinity (contour bands below y=0)
func floorDiv(a, b int) int {
	q := a / b
	if (a%b != 0) && ((a < 0) != (b < 0)) {
		q--
	}
	return q
}

func clampInt(v, lo, hi int) int {
	return max(lo, min(hi, v))
}

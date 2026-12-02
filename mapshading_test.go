package maprenderer_test

import (
	"image"
	"testing"

	"github.com/luanti-golang/maprenderer"
	"github.com/luanti-golang/types"
	"github.com/stretchr/testify/assert"
)

// stone columns from y=-10 up to the height given by the function of x
func heightmapNodeAccessor(height func(x int) int) types.NodeAccessor {
	return func(p *types.Pos) (*types.Node, error) {
		if p.Y() >= -10 && p.Y() <= height(p.X()) {
			return &types.Node{Name: "stone", Pos: p}, nil
		}
		return nil, nil
	}
}

func renderHeightmap(t *testing.T, height func(x int) int, opts *maprenderer.MapRenderOpts) *image.NRGBA {
	img, err := maprenderer.RenderMap(heightmapNodeAccessor(height), markerColorResolver, types.NewPos(0, -10, 0), types.NewPos(9, 10, 3), opts)
	assert.NoError(t, err)
	return img
}

// red channel of the image row in the middle (stone is r=g=b=100)
func redRow(img *image.NRGBA) []int {
	row := make([]int, img.Bounds().Dx())
	for x := range row {
		row[x] = int(img.NRGBAAt(x, 1).R)
	}
	return row
}

func TestRenderMapHeightShading(t *testing.T) {
	// a ridge: y=0, y=2 for x in 4..6, y=0
	ridge := func(x int) int {
		if x >= 4 && x <= 6 {
			return 2
		}
		return 0
	}
	img := renderHeightmap(t, ridge, &maprenderer.MapRenderOpts{HeightShading: true})

	// west side of the ridge faces the light (+2*8), east foot lies in its shadow (-2*8), flat terrain is unchanged
	assert.Equal(t, []int{100, 100, 100, 100, 116, 100, 100, 84, 100, 100}, redRow(img))
}

func TestRenderMapHeightShadingClamped(t *testing.T) {
	cliff := func(x int) int {
		if x >= 5 {
			return 10
		}
		return -10
	}
	img := renderHeightmap(t, cliff, &maprenderer.MapRenderOpts{HeightShading: true})
	assert.Equal(t, 140, redRow(img)[5])
}

func TestRenderMapContours(t *testing.T) {
	// slope from y=-4 to y=5, contours every 2 nodes, including the bands below zero
	slope := func(x int) int { return x - 4 }
	base := renderHeightmap(t, slope, &maprenderer.MapRenderOpts{HeightShading: true})
	img := renderHeightmap(t, slope, &maprenderer.MapRenderOpts{HeightShading: true, ContourInterval: 2})

	b, c := redRow(base), redRow(img)
	for x := range c {
		h := x - 4
		if x > 0 && h%2 == 0 {
			assert.Equal(t, b[x]-30, c[x], "contour at x=%d (y=%d)", x, h)
		} else {
			assert.Equal(t, b[x], c[x], "no contour at x=%d (y=%d)", x, h)
		}
	}
}

func TestRenderMapElevationTint(t *testing.T) {
	// y-range of the render is -10..10: y=-10 gets -20, y=0 stays, y=10 gets +20
	steps := func(x int) int {
		switch {
		case x < 3:
			return -10
		case x < 6:
			return 0
		}
		return 10
	}
	base := renderHeightmap(t, steps, &maprenderer.MapRenderOpts{HeightShading: true})
	img := renderHeightmap(t, steps, &maprenderer.MapRenderOpts{HeightShading: true, ElevationTint: 20})

	b, c := redRow(base), redRow(img)
	assert.Equal(t, b[1]-20, c[1])
	assert.Equal(t, b[4], c[4])
	assert.Equal(t, b[8]+20, c[8])
}

func TestRenderMapNilOpts(t *testing.T) {
	flat := func(x int) int { return 0 }
	assert.Equal(t, renderHeightmap(t, flat, &maprenderer.MapRenderOpts{}), renderHeightmap(t, flat, nil))
}

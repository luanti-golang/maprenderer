package maprenderer_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/luanti-golang/maprenderer"
	"github.com/luanti-golang/types"
	"github.com/stretchr/testify/assert"
)

// flat stone plate at y=0 with a marker node at one corner
func markerNodeAccessor(marker *types.Pos) types.NodeAccessor {
	return func(p *types.Pos) (*types.Node, error) {
		if p.Y() != 0 {
			return nil, nil
		}
		if *p == *marker {
			return &types.Node{Name: "marker", Pos: p}, nil
		}
		return &types.Node{Name: "stone", Pos: p}, nil
	}
}

func markerColorResolver(name string, param2 int) *color.RGBA {
	switch name {
	case "stone":
		return &color.RGBA{R: 100, G: 100, B: 100, A: 255}
	case "marker":
		return &color.RGBA{R: 255, G: 0, B: 0, A: 255}
	}
	return nil
}

func TestRenderIsometricRotationCameraCorner(t *testing.T) {
	// non-square box, x: 0..3, z: 0..5
	from := types.NewPos(0, 0, 0)
	to := types.NewPos(3, 0, 5)
	cube_len := 8

	// the corner the camera looks from for every rotation
	corners := map[int]*types.Pos{
		0:   types.NewPos(0, 0, 0), // south-west
		90:  types.NewPos(3, 0, 0), // south-east
		180: types.NewPos(3, 0, 5), // north-east
		270: types.NewPos(0, 0, 5), // north-west
	}

	for rotation, corner := range corners {
		opts := &maprenderer.IsoRenderOpts{CubeLen: cube_len, Rotation: rotation}
		img, err := maprenderer.RenderIsometric(markerNodeAccessor(corner), markerColorResolver, from, to, opts)
		assert.NoError(t, err)

		// the nearest cube is drawn at the bottom of the image, at the iso center offset
		size := img.Bounds().Size()
		view_size := types.NewPos(4, 1, 6)
		if rotation == 90 || rotation == 270 {
			view_size = types.NewPos(6, 1, 4)
		}
		w, h := maprenderer.GetIsometricImageSize(view_size, cube_len)
		assert.Equal(t, image.Point{X: w, Y: h}, size, "rotation %d", rotation)

		cx, cy := maprenderer.GetIsoCenterCubeOffset(view_size, cube_len)
		c := img.(*image.RGBA).RGBAAt(cx+cube_len/2, cy+cube_len/2)
		// marker red, possibly shaded by the face brightness adjustment
		assert.Greater(t, c.R, uint8(200), "rotation %d", rotation)
		assert.Equal(t, uint8(0), c.G, "rotation %d", rotation)
	}
}

func TestRenderIsometricRotation180IsPointMirror(t *testing.T) {
	// a 180 degree rotation has to equal rendering the world mirrored on both x and z
	from := types.NewPos(0, 0, 0)
	to := types.NewPos(7, 3, 5)
	na := func(p *types.Pos) (*types.Node, error) {
		// asymmetric terrain: height depends on x and z
		if p.Y() <= (p.X()+2*p.Z())%4 {
			name := "stone"
			if p.X() == 1 && p.Z() == 4 {
				name = "marker"
			}
			return &types.Node{Name: name, Pos: p}, nil
		}
		return nil, nil
	}
	mirrored := func(p *types.Pos) (*types.Node, error) {
		n, err := na(types.NewPos(-p.X(), p.Y(), -p.Z()))
		if n != nil {
			n.Pos = p
		}
		return n, err
	}

	rotated, err := maprenderer.RenderIsometric(na, markerColorResolver, from, to, &maprenderer.IsoRenderOpts{CubeLen: 8, Rotation: 180})
	assert.NoError(t, err)

	expected, err := maprenderer.RenderIsometric(mirrored, markerColorResolver, types.NewPos(-7, 0, -5), types.NewPos(0, 3, 0), &maprenderer.IsoRenderOpts{CubeLen: 8})
	assert.NoError(t, err)
	assert.Equal(t, expected, rotated)
}

func TestRenderIsometricRotationZeroUnchanged(t *testing.T) {
	from := types.NewPos(0, 0, 0)
	to := types.NewPos(7, 3, 5)
	expected, err := maprenderer.RenderIsometric(layeredNodeAccessor, layeredColorResolver, from, to, nil)
	assert.NoError(t, err)

	img, err := maprenderer.RenderIsometric(layeredNodeAccessor, layeredColorResolver, from, to, &maprenderer.IsoRenderOpts{CubeLen: 8, Rotation: 0})
	assert.NoError(t, err)
	assert.Equal(t, expected, img)
}

func TestRenderIsometricTileRotation(t *testing.T) {
	from := types.NewPos(0, 0, 0)
	to := types.NewPos(15, 3, 15)
	for _, rotation := range []int{0, 90, 180, 270} {
		img, err := maprenderer.RenderIsometricTile(layeredNodeAccessor, layeredColorResolver, from, to, &maprenderer.IsoTileRenderOpts{CubeLen: 8, Rotation: rotation})
		assert.NoError(t, err)
		assert.NotNil(t, img)
	}
}

func TestRenderIsometricInvalidRotation(t *testing.T) {
	p := types.NewPos(0, 0, 0)
	_, err := maprenderer.RenderIsometric(layeredNodeAccessor, layeredColorResolver, p, p, &maprenderer.IsoRenderOpts{CubeLen: 8, Rotation: 45})
	assert.Error(t, err)
	_, err = maprenderer.RenderIsometricTile(layeredNodeAccessor, layeredColorResolver, p, p, &maprenderer.IsoTileRenderOpts{CubeLen: 8, Rotation: -90})
	assert.Error(t, err)
}

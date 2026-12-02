package maprenderer

import (
	"fmt"
	"image"

	"github.com/luanti-golang/types"
)

type IsoTileRenderOpts struct {
	CubeLen int
	// Rotation of the view around the y-axis in degrees: 0, 90, 180 or 270 (see rotateView for the camera positions)
	Rotation int
}

func NewDefaultIsoTileRenderOpts() *IsoTileRenderOpts {
	return &IsoTileRenderOpts{
		CubeLen: 8,
	}
}

func RenderIsometricTile(na types.NodeAccessor, cr types.ColorResolver, from, to *types.Pos, opts *IsoTileRenderOpts) (image.Image, error) {
	if opts == nil {
		opts = NewDefaultIsoTileRenderOpts()
	}

	err := validateCubeLen(opts.CubeLen)
	if err != nil {
		return nil, err
	}
	err = validateRotation(opts.Rotation)
	if err != nil {
		return nil, err
	}
	cr = cachedColorResolver(cr)

	min, max := types.SortPos(from, to)
	na, min, max = rotateView(na, min, max, opts.Rotation)
	size := max.Subtract(min).Add(types.NewPos(1, 1, 1))
	top_size := types.NewPos(size.X(), 1, size.Z())

	// extend the bounds for probing
	probe_bounds_min := types.NewPos(min.X()-(size.Y()*2), min.Y(), min.Z()-(size.Y()*2))
	probe_bounds_max := types.NewPos(max.X()+(size.Y()*2), max.Y(), max.Z()+(size.Y()*2))

	width, height := GetIsometricImageSize(top_size, opts.CubeLen)
	center_x, center_y := GetIsoCenterCubeOffset(size, opts.CubeLen)
	img := image.NewRGBA(image.Rectangle{Min: image.Point{}, Max: image.Point{X: width, Y: height}})

	ipos := types.NewPos(1, -1, 1)

	nodes := []*NodeWithColor{}

	// top layer
	for x := min.X(); x <= max.X(); x++ {
		for z := min.Z(); z <= max.Z(); z++ {
			nodes, err = probeInto(nodes, probe_bounds_min, probe_bounds_max, types.NewPos(x, max.Y(), z), ipos, na, cr, true)
			if err != nil {
				return nil, fmt.Errorf("probe error, top layer: %v", err)
			}
		}
	}

	// bottom right corner
	for zi := 0; zi <= size.Z(); zi++ {
		for x := min.X() + zi - 3; x <= max.X()-zi+1; x++ {
			pos := types.NewPos(x, max.Y(), min.Z()-zi)
			nodes, err = probeInto(nodes, probe_bounds_min, probe_bounds_max, pos, ipos, na, cr, true)
			if err != nil {
				return nil, fmt.Errorf("probe error, bottom right corner: %v", err)
			}
		}
	}

	// bottom left corner
	for xi := 0; xi <= size.X(); xi++ {
		for z := min.Z() + xi - 3; z <= max.Z()-xi+1; z++ {
			pos := types.NewPos(min.X()-xi, max.Y(), z)
			nodes, err = probeInto(nodes, probe_bounds_min, probe_bounds_max, pos, ipos, na, cr, true)
			if err != nil {
				return nil, fmt.Errorf("probe error, bottom left corner: %v", err)
			}
		}
	}

	// top left corner
	for zi := 0; zi <= size.Z(); zi++ {
		for x := min.X() + zi - 3; x <= max.X()-zi+1; x++ {
			pos := types.NewPos(x, max.Y(), max.Z()+zi)
			nodes, err = probeInto(nodes, probe_bounds_min, probe_bounds_max, pos, ipos, na, cr, true)
			if err != nil {
				return nil, fmt.Errorf("probe error, top left corner: %v", err)
			}
		}
	}

	// top right corner
	for xi := 0; xi <= size.X(); xi++ {
		for z := min.Z() + xi - 3; z <= max.Z()-xi+1; z++ {
			pos := types.NewPos(max.X()+xi, max.Y(), z)
			nodes, err = probeInto(nodes, probe_bounds_min, probe_bounds_max, pos, ipos, na, cr, true)
			if err != nil {
				return nil, fmt.Errorf("probe error, top right corner: %v", err)
			}
		}
	}

	nodes = sortNodesByIsoOrder(nodes)

	for _, n := range nodes {
		rel_pos := n.Pos.Subtract(min)
		c1 := toNRGBA(n.Color)
		// disable alpha channel
		c1.A = 255

		// brighter/darker colors for the other sides
		c2 := adjustNRGBA(c1, -10)
		c3 := adjustNRGBA(c1, 10)

		x, y := GetIsoCubePosition(center_x, center_y, opts.CubeLen, rel_pos)
		drawIsoCube(img, opts.CubeLen, x, y, premultiplyNRGBA(c1), premultiplyNRGBA(c2), premultiplyNRGBA(c3))
	}

	return img, nil
}

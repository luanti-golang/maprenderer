package maprenderer

import (
	"fmt"

	"github.com/luanti-golang/types"
)

// validateRotation checks for one of the supported view rotations (0, 90, 180, 270)
func validateRotation(rotation int) error {
	switch rotation {
	case 0, 90, 180, 270:
		return nil
	}
	return fmt.Errorf("rotation must be 0, 90, 180 or 270, got %d", rotation)
}

// rotateView rotates the world around the y-axis so the isometric renderer can look at it from another side
// without changing its projection. The returned accessor and bounds are in "view" coordinates: the renderer
// works on them as usual and the accessor maps every lookup back to world coordinates.
//
// The rotation pivots on min, view and world share the same min position. The camera looks at the
// world from these corners (+x is east, +z is north):
//
//	0:   south-west (-x, -z)
//	90:  south-east (+x, -z)
//	180: north-east (+x, +z)
//	270: north-west (-x, +z)
func rotateView(na types.NodeAccessor, min, max *types.Pos, rotation int) (types.NodeAccessor, *types.Pos, *types.Pos) {
	if rotation == 0 {
		return na, min, max
	}

	size := max.Subtract(min).Add(types.NewPos(1, 1, 1))
	sx, sz := size.X(), size.Z()

	// maps a view position (relative to min) to the world position (relative to min).
	// all of these are proper rotations (determinant +1), a reflection would mirror the image.
	var toWorld func(dx, dz int) (int, int)
	view_sx, view_sz := sx, sz
	switch rotation {
	case 90:
		toWorld = func(dx, dz int) (int, int) { return sx - 1 - dz, dx }
		view_sx, view_sz = sz, sx
	case 180:
		toWorld = func(dx, dz int) (int, int) { return sx - 1 - dx, sz - 1 - dz }
	case 270:
		toWorld = func(dx, dz int) (int, int) { return dz, sz - 1 - dx }
		view_sx, view_sz = sz, sx
	}

	view_max := types.NewPos(min.X()+view_sx-1, max.Y(), min.Z()+view_sz-1)

	rotated := func(p *types.Pos) (*types.Node, error) {
		wx, wz := toWorld(p.X()-min.X(), p.Z()-min.Z())
		node, err := na(types.NewPos(min.X()+wx, p.Y(), min.Z()+wz))
		if node == nil || err != nil {
			return node, err
		}
		// the renderer places and sorts the nodes by their position, report it in view coordinates
		view_node := *node
		view_node.Pos = p
		return &view_node, nil
	}

	return rotated, min, view_max
}

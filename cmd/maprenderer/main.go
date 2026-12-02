package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/hashicorp/golang-lru/v2/expirable"
	"github.com/luanti-golang/colormapping"
	"github.com/luanti-golang/mapparser"
	"github.com/luanti-golang/maprenderer"
	"github.com/luanti-golang/mtdb"
	"github.com/luanti-golang/mtdb/block"
	"github.com/luanti-golang/types"
)

var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

var help = flag.Bool("help", false, "shows the help")
var show_version = flag.Bool("version", false, "shows the version")
var map_type = flag.String("type", "map", "map-type to render: 'map' or 'isometric'")
var output = flag.String("output", "map.png", "png to write to")
var from_pos = flag.String("from", "0,0,0", "from-position to use, in 'x,y,z' format")
var to_pos = flag.String("to", "100,100,100", "to-position to use, in 'x,y,z' format")
var world_dir = flag.String("world", "./", "world directory")
var rotation = flag.Int("rotation", 0, "view rotation in degrees for the 'isometric' type: 0 (from south-west), 90 (south-east), 180 (north-east) or 270 (north-west)")
var height_shading = flag.Bool("heightshading", false, "shade the terrain by height differences (lit from the north-west), only for the 'map' type")
var contours = flag.Int("contours", 0, "draw contour lines every n nodes of height, 0 disables, only for the 'map' type")
var elevation_tint = flag.Int("elevationtint", 0, "brighten high and darken low terrain by up to this amount (0-255), 0 disables, only for the 'map' type")
var transparency = flag.Bool("transparency", false, "render translucent nodes (water, glass) see-through, only for the 'isometric' type")

func parsePos(str string) (*types.Pos, error) {
	parts := strings.Split(str, ",")
	if len(parts) != 3 {
		return nil, fmt.Errorf("unexpected part-count: %d", len(parts))
	}

	x, err := strconv.ParseInt(parts[0], 10, 32)
	if err != nil {
		return nil, fmt.Errorf("could not parse x-component: '%s'", parts[0])
	}

	y, err := strconv.ParseInt(parts[1], 10, 32)
	if err != nil {
		return nil, fmt.Errorf("could not parse y-component: '%s'", parts[1])
	}

	z, err := strconv.ParseInt(parts[2], 10, 32)
	if err != nil {
		return nil, fmt.Errorf("could not parse z-component: '%s'", parts[2])
	}

	return types.NewPos(int(x), int(y), int(z)), nil
}

var airOnlyMapblock = &types.MapBlock{AirOnly: true}

func NewNodeAccessor(repo block.BlockRepository) types.NodeAccessor {
	cache := expirable.NewLRU[int64, *types.MapBlock](1000, nil, time.Second*10)

	return func(p *types.Pos) (*types.Node, error) {
		mb_pos := p.Divide(16)
		key := int64(mb_pos[0]) +
			int64(mb_pos[1])<<16 +
			int64(mb_pos[2])<<32

		mb, found := cache.Get(key)
		if found && mb == airOnlyMapblock {
			return nil, nil
		}

		if !found {
			block, err := repo.GetByPos(mb_pos.X(), mb_pos.Y(), mb_pos.Z())
			if err != nil {
				return nil, fmt.Errorf("GetByPos error @ %s: %v", p, err)
			}

			if block != nil {
				mb, err = mapparser.Parse(block.Data)
				if err != nil {
					return nil, fmt.Errorf("parse error @ %s: %v", p, err)
				}
				if mb.AirOnly {
					// mark as air-only
					cache.Add(key, airOnlyMapblock)
					return nil, nil
				}
				cache.Add(key, mb)
			} else {
				// not found, mark as air-only
				cache.Add(key, airOnlyMapblock)
				return nil, nil
			}
		}

		rel_pos := p.Subtract(mb_pos.Multiply(16))
		return &types.Node{
			Name:   mb.GetNodeName(rel_pos),
			Param1: 0,
			Param2: mb.GetParam2(rel_pos),
			Pos:    p,
		}, nil
	}
}

func main() {
	flag.Parse()

	if *help {
		flag.Usage()
		return
	}

	if *show_version {
		fmt.Printf("maprenderer %s, commit %s, built at %s\n", version, commit, date)
		return
	}

	wd, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	if *world_dir != "./" {
		wd = *world_dir
	}

	repo, err := mtdb.NewBlockDB(wd)
	if err != nil {
		panic(err)
	}
	na := NewNodeAccessor(repo)

	cm := colormapping.NewColorMapping()
	err = cm.LoadDefaults()
	if err != nil {
		panic(err)
	}

	//load provided colors, if available
	colors_path := path.Join(wd, "colors.txt")
	info, err := os.Stat(colors_path)
	if info != nil && err == nil {
		data, err := os.ReadFile(colors_path)
		if err != nil {
			panic(err)
		}

		count, err := cm.LoadBytes(data)
		if err != nil {
			panic(err)
		}

		fmt.Printf("Loaded %d custom colors from '%s'\n", count, colors_path)
	}

	from, err := parsePos(*from_pos)
	if err != nil {
		panic(err)
	}

	to, err := parsePos(*to_pos)
	if err != nil {
		panic(err)
	}

	var img image.Image
	if *map_type == "isometric" {
		opts := maprenderer.NewDefaultIsoRenderOpts()
		opts.EnableTransparency = *transparency
		opts.Rotation = *rotation
		img, err = maprenderer.RenderIsometric(na, cm.GetColor, from, to, opts)
	} else {
		opts := maprenderer.NewDefaultMapRenderOpts()
		opts.HeightShading = *height_shading
		opts.ContourInterval = *contours
		opts.ElevationTint = *elevation_tint
		img, err = maprenderer.RenderMap(na, cm.GetColor, from, to, opts)
	}

	if err != nil {
		panic(err)
	}

	// create or truncate the output file
	f, err := os.Create(*output)
	if err != nil {
		panic(err)
	}

	err = png.Encode(f, img)
	if err != nil {
		f.Close()
		panic(err)
	}

	err = f.Close()
	if err != nil {
		panic(err)
	}

	fmt.Printf("Map rendering complete\n")
}

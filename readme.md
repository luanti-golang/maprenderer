
Luanti map renderer go-library and cli

![](https://github.com/luanti-golang/maprenderer/workflows/test/badge.svg)

# Usage

```sh
# show help and usage
./maprenderer -help
```

## Isometric map

```sh
./maprenderer -world /home/user/.luanti/worlds/myworld/ -from -200,-50,-200 -to 200,100,200 -type isometric -transparency
```

Add `-transparency` to render translucent nodes (water, glass, ...) see-through.

Use `-rotation` to look at the area from another side: `0` (from south-west, default), `90` (south-east), `180` (north-east) or `270` (north-west).

Example output:

![](./iso_example.png)

## Flat map

```sh
./maprenderer -world /home/user/.luanti/worlds/myworld/ -from -200,-50,-200 -to 200,100,200 -type map -transparency
```

![](./map_example.png)

Options for the flat map:
* `-heightshading` shades the terrain by height differences, lit from the north-west
* `-contours 5` draws a contour line every 5 nodes of height
* `-elevationtint 30` brightens high and darkens low terrain by up to 30, relative to the y-range of `-from`/`-to`

# Custom `colors.txt`

If a custom color-mapping is needed a `colors.txt` can be placed in the world-directory in the following format:
```
# node:name r g b
nc_terrain:cobble 10 20 30
```

# Binary downloads

See: https://github.com/luanti-golang/maprenderer/releases

# License

Code: **MIT**

Other assets
* `colormapping/testdata/unifieddyes_palette_extended.png` GPL 2.0 https://github.com/mt-mods/unifieddyes/blob/master/textures/unifieddyes_palette_extended.png
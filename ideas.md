# Feature ideas

Features found in other common map and isometric renderers (minetestmapper and mapserver for Luanti, Overviewer, Mapcrafter, BlueMap, uNmINeD and dynmap from the Minecraft world) that this renderer doesn't have yet.

## Quick wins (small, self-contained)

1. **Height shading on the flat map.** Shade each pixel by how much higher or lower it is than its neighbour, with an optional elevation tint or contour lines every N nodes. `RenderMap` only does the ±10 neighbour shadow today. The probe already knows the top node's Y, so this only changes how the colour is worked out.
2. **Background colour and zoom for the flat map.** The flat map is fixed at 1 px per node on a transparent background. Add `Zoom int` and `Background color.Color` to `MapRenderOpts`.
3. **Fit the area to existing blocks.** minetestmapper renders the whole world by default. `mtdb`'s `BlockRepository` has an `Iterator`, so the CLI could find the area that holds blocks when `-from` and `-to` are left out.
4. **Hide or show only certain nodes.** For example `-exclude default:stone,default:dirt` for an ore (x-ray) view, or hiding leaves to show buildings under trees. A wrapper around the color resolver that returns `nil` is enough: the probes skip those nodes with no other changes.
5. **Adjustable face shading in the isometric view.** Face brightness is fixed at ±10 in `isorenderer.go`. Make it an option for stronger contrast, or flat shading for pixel-art output.

## Medium effort

6. **Cave and slice views.**
   - *Cave mode:* skip the surface and start drawing below the first air gap.
   - *Slice mode:* a horizontal cut at a fixed Y (`from`/`to` with Y=Y nearly gives this already), plus a vertical cut along a line.

   Both are new probe start rules.
7. **Side view (elevation).** A straight-on view from one side, with no isometric angle. Works like `RenderMap` but probes along X or Z instead of Y. Could reuse the rotation wrapper in `rotation.go`.
8. **Overlays.** Grid, scale bars, origin marker, coordinate labels and player positions. Players need the player table from `mtdb`; the rest is drawing code.
9. **Parallel rendering.** Split the area into strips, render them concurrently and stitch them together. `cachedColorResolver` isn't safe for concurrent use (give each worker its own cache or add a lock). The CLI's node accessor uses a shared LRU cache, which is already safe for concurrent use.
10. **Edge outlines and ambient occlusion in the isometric view.** Darken cube edges where the neighbouring height changes, so terraces and walls are easier to read. Draw a 1 px darker line on a cube's top face when the neighbour behind it is higher or missing.

## Large features

11. **Tiles and zoom levels for a web map.** `RenderIsometricTile` exists. Missing: a tile generator, downscaled zoom levels, a Leaflet/OpenLayers HTML page, and incremental re-rendering. Luanti blocks carry no timestamp, so change tracking would come from file mtime or a hash of each block.
12. **Light levels and night renders.** Luanti stores light in `param1`, but `types.MapBlock` only exposes `GetParam2` and the CLI hard-codes `Param1: 0`. Needs a `GetParam1` in `types`/`mapparser` first, then shading based on light.
13. **Node shapes.** Slabs, stairs, plants and torches are drawn as full cubes. Drawing partial shapes needs drawtype and nodebox information from the game's node definitions, which the colour mapping doesn't have.
14. **Building `colors.txt` from textures.** Average each node's texture to generate the colour table. Would cut down on unmapped nodes a lot. Could live in `colormapping` rather than here.

## Suggested order

1. Height shading (1), hide/show nodes (4), zoom and background (2): small, and the flat map looks much better with them.
2. Cave mode (6) and edge outlines (10) for the isometric view.
3. Web tiles (11): the biggest payoff, but a project of its own.

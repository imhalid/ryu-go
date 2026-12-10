# Ryugo for MyGo

Ryugo is a design system with weight: controls lit from above, wells pressed
into the surface, cards that lift, lean and land, checks that draw
themselves. Its components are for [MyGo](https://github.com/egoist/mygo)'s
native UI (package `ui`), drawn by MyGo itself on macOS, Linux, Windows and
in the browser, in pure Go without cgo.

Everything stands on two surfaces: a raised control that takes the light
from above, and an inset well you type into, with tokens written in OKLCH,
three size steps and one type scale. Behavior (focus, keyboard,
accessibility) comes from MyGo's unstyled `…Base` widgets; Ryugo gives them
the look.

![Controls in the light theme](docs/controls-light.png)

## Install

Coming soon: the package isn't published yet. Its first release will say
here how to add it to an app.

## Use

```go
import (
	"github.com/egoist/mygo/ui"
	ryugo "github.com/imhalid/ryu-go"
)

func (a *app) view(c *ui.Context) {
	t := ryugo.Root(c, ryugo.Options{})
	ryugo.Card(c, ryugo.CardOptions{Title: "Report", Pad: true}, func() {
		ryugo.Field(c, ryugo.FieldOptions{Label: "Search"}, func() {
			ryugo.Input(c.Key("q"), &a.query, ryugo.InputOptions{Label: "Search", Clearable: true})
		})
		if ryugo.Button(c.Key("go"), "Apply", ryugo.ButtonOptions{Color: t.Colors.Accent, Variant: ryugo.Solid}).Clicked() {
			a.apply()
		}
	})
	ryugo.Toaster(c)
}
```

Run the gallery, a tour of every component, from a clone of this
repository:

```sh
go run ./cmd/gallery
```

## Theming

`Root` themes the window and `Scope` a region; fields left unset are
inherited, and the nearest scope wins.

- **Mode:** `Light`, `Dark`, or the system's appearance.
- **Size:** `Sm`, `Md`, `Lg`. A button and a field of the same step are the same height.
- **Corners:** `CornersSm`, `CornersMd`, `CornersLg`: the radii of cards, fields, menus and tables at half, at, or one and a half times Ryugo's. Pills and circles keep their shape, and a surface nested inside another keeps its corners concentric with it (`Concentric`: the outer radius less the padding).
- **Glass:** `Options{Glass: true}` makes the raised material liquid glass: buttons, triggers, the pills of Segmented and Pagination, knobs, tooltips, toolbars and lifted cards. One button alone takes it with `ButtonOptions{Glass: true}`.
- **Gel:** `Options{Gel: true}` makes the raised material gel: buttons, the triggers of Select and DatePicker, and whatever else is raised. One button alone takes it with `ButtonOptions{Gel: true}`, and a gel button can point back or forward with `Arrow: ryugo.ArrowBack` or `ryugo.ArrowForward`. Where Glass and Gel are both set, Gel wins.
- **Accent:** a brand color. The accent ramp, selection fills and rings take its hue and chroma at Ryugo's lightness steps, so contrast holds in both themes.

```go
ryugo.Root(c, ryugo.Options{Accent: ui.Oklch(0.56, 0.2, 295), Corners: ryugo.CornersLg})
ryugo.Scope(c, ryugo.Options{Size: ryugo.Sm}).Children(func() { ... })
ryugo.Root(c, ryugo.Options{Glass: true}) // liquid glass in place of the raised material
ryugo.Root(c, ryugo.Options{Gel: true})   // gel in place of the raised material
ryugo.Button(c.Key("next"), "Next", ryugo.ButtonOptions{Color: t.Colors.Accent, Variant: ryugo.Solid, Gel: true, Arrow: ryugo.ArrowForward})
```

The tokens are Go values in [tokens.go](tokens.go), written in OKLCH.

![A violet accent, dark theme](docs/accent-violet-dark.png)

## Components

| Group | Components |
| --- | --- |
| Controls | `Button`, `CopyButton`, `SplitButton`, `Input`, `Select`, `Field`, `Card` |
| Selection | `Checkbox`, `Radio`, `Choice`, `Switch`, `Segmented`, `LiquidPicker`, `Slider` |
| Forms | `Textarea`, `NumberInput`, `Combobox`, `DatePicker`, `TagInput` |
| Navigation | `Tabs`, `TabPanel`, `Link` |
| Disclosure | `Collapsible`, `Accordion` |
| Toolbars | `Toggle`, `ToggleGroup`, `Separator` |
| Layers | `Dialog`, `Sheet`, `Popover`, `Menu`, `MenuButton`, `Tooltip`, `Toaster` |
| Chat | `Chat`, `Message`, `Typing`, `DaySeparator`, `Composer` |
| Drag and drop | `Sortable`, `DragCard`, `DropArea`, `DropZone`, `FileItem` |
| Indicators | `Badge`, `Tag`, `StatusDot`, `Kbd`, `Avatar`, `EmptyState` |
| Feedback | `Progress`, `Meter`, `Spinner`, `Skeleton`, `SkeletonText` |
| Data | `Table`, `Pagination` |
| Workspace (experimental) | `Dock` (with `ryu-go/dockwin` for its windows) |

![Chat and drag and drop, dark theme](docs/chat-drag-dark.png)

![Form fields with the date picker open, dark theme](docs/forms-dark.png)

## Layers

Layers move on quick springs: they spring in, and leave faster than they came.

- **Buttons:** with `Options{Waves: true}` a press sends a wave through the button from where it landed: the surface, its outline and its label swing out and back as a sine that dies away, a shader distorting what the button draws, a very faint white light on its crests (a press by keyboard sends it from the middle). The same wave, tuned to each, runs through a dropped card as it lands, a DropZone where files fell, a new Chat bubble from its tail corner, a Switch's track as it turns and Segmented's track as the pill goes. A Dialog closed by its Danger button burns away instead of fading: a ragged front of fire in the accent's blue runs out from the press, charring the card to a clean edge of pale ash, with flames, a glow on the page, and sparks and flakes rising (Cancel, Escape and the scrim still fade). With Reduce Motion no wave or burn plays. With `Options{Sounds: true}` the press is heard too: a short muted tap from the side pressed, lower and fuller for a solid button and low and short for a dangerous one. Waves and sounds are off by default.
- **LiquidPicker:** only the chosen item shows its icon and label, in a capsule of glass; the others are dots. The glass is a liquid drawn by a shader: a dot the pointer comes onto leans in and a neck of glass reaches out to meet it, and a new choice makes the glass flow there, stretched thin between where it was and where it goes, melting over the dots it passes. The label leaving blurs away, the new one sharpens as it comes; near the edge what is under the glass bends, and a rim of light from the top left runs round it. Resting on a dot, a tooltip names it.
- **Liquid glass** (`Options{Glass: true}`): every raised control becomes a drop of glass that swells under the pointer, gives when held and springs back, with what is under its edge bent and a rim of light from the top left. Segmented's and Pagination's pills flow from choice to choice, stretched thin between where they were and where they go; a Switch's or Slider's knob turns clear while held, the track showing through it; a chosen Choice fades in as a sheet of glass; an open or invalid field's ring goes round its glass.
- **Gel** (`Options{Gel: true}`): every raised control becomes a soft drop of gel, so it looks slightly blurred. A glossy light fills its top half and fades out by its middle; the light that went in comes back up from the bottom as a glow along its lower edges, and gathers in a soft bright patch under the label and the icons; a fine outline holds it; under it the gel glows its own color (a neutral one casts a soft shadow), mostly downward. A colored gel is deep and saturated with a light label on a faint dark shadow; Danger is a dark wine. The corners are about a third of the height and the label over half of it. Under the pointer a little more light comes in; held, it gives to 97% and springs back; its focus ring follows its shape, the point of an arrow included. It is one shader with no backdrop read, about as cheap as a gradient.
- **SplitButton** of liquid glass (`SplitButtonOptions{Glass: true}`, or a glass scope; clear, tinted or solid): the action and the arrow are two drops melted into one, a waist between them instead of a line. The one under the pointer swells and fills the waist out; held, it shrinks away from the other as the neck between them thins, and springs back.
- **Dialogs** drag by their header: they lean into the motion, glide on when thrown and spring back inside the window.
- **Dialogs and sheets** come in over a soft scrim that fades in with them: a dialog rises from 94%, a sheet slides in from the edge, tilted a little. As it settles, the panel is set down: pressed about 1% flat and springing back (a sheet gives against the window's edge), while a thin light in the accent runs once along its top edge (down a sheet's leading edge). The content never bends. With Reduce Motion they just show. Closing, they fade or slide out, and let the pointer through to the page at once.
- **Scroll edges:** content scrolling inside a dialog or sheet fades into its header and footer.
- **Drag and drop:** a card picked up lifts and follows the pointer, leaning into the motion; the cards where it would go slide apart, and it flies into its place when let go. A column taking it glows, a cloud's shadow of the accent drifting across it, and a light runs up both its sides as it lands. Sortable rows also move with Alt+Up and Alt+Down.
- **Table:** rows built only as far as they show, sorted by a click on a header (Shift-click adds a key), chosen with checkboxes (Shift-click for a range) under a selection bar that springs in over the toolbar. A column picked up by its header lifts and the others slide aside for it; its end edge resizes it. Rows slide to their new places as the sort changes, new ones fade in, removed ones fade where they were, and a page turns sideways. Search, a view menu for columns and density, opening rows for details, a pinned first column, pages, and loading, empty and error states come with it. A click on a row, or Enter, opens it (`Open`), `Row` hands every row to the app for a context menu, and `Labels` (with `PaginationLabels`) puts the words in the app's language. A table wider than its room fades at the edge with more beyond it. A column's `Foot` (a sum, a count) shows in a footer row that stays under the rows. With `Group`, rows show under a heading per group, in the order the groups come in the rows, sorted within them; a click on a heading folds it. With `Reorder`, a row is dragged by its grip (or moved with Alt+Up and Alt+Down) and the others slide apart for it; the app moves its own slice, and no grip shows while a header sorts.
- **Glass:** popovers, menus and toasts are frosted glass, from MyGo's `plugins/glass`. Tooltips are raised, as buttons are, follow the pointer along their element, and get out of its way when it comes onto them.
- **Toasts:** they come from MyGo's `Context.AddToast`. A new one rises from below, growing to its size, as two lights of Ryugo's border beam run round it from opposite sides; older ones tuck behind it and spread out under the pointer. A swipe to the side sends one away, and a `ToastLoading` toast turns into its result in place.

![A dialog over its scrim](docs/dialog-light.png)

![A menu and a stack of toasts on glass](docs/menu-toasts-light.png)

## Dock (experimental)

**Experimental:** what `Dock` is for isn't settled yet; its API may change
or go without notice.

`Dock` fills a window with areas as Blender does: edge to edge, every
edge shared. Its layout is plain data the app owns (`Layout`), saved as
JSON and read back as it was; a pane is a view of the app's data, never
its holder, so it goes anywhere without losing what it shows.

- **Edges** drag, and the edges lined up with them move along; Option
  moves one alone, cut where edges across it meet it. An edge dragged
  settles onto an edge it would line up with, and a light runs along it.
  Where edges meet, a drag moves both ways.
- **Corners** split an area (dragged inward) or join it to a neighbor
  (dragged into it). Undo and Redo go back and forth through every change.
- **Tabs:** every pane is a tab of its area's stack, the chosen one on a
  raised pill that slides between them, as Segmented's. Dragged, a tab lifts;
  over an area, a compass in its middle and targets on the window's edges
  say where it would dock, and a region shows it. A right click splits the
  area with it, sends it to a window of its own, or closes it; a double
  click maximizes the area (Ctrl+Space too).
- **Tabs elsewhere:** `DockOptions.NoHeaders` leaves the main window's
  areas without their headers, and the app shows the tabs where it likes:
  `Layout.Tabs` lists them (the area each is in, and whether it is the one
  shown), `ShowPane` shows one and focuses its area, `ClosePane` closes one
  as its × does (a step of Undo; an area left empty folds away). Windows
  torn off keep their headers.
- **Windows:** with a `DockHost` (`dockwin.New`, on MyGo's windows), a tab
  dragged out of the window tears off into a window of its own where it is
  let go, and docks into another window it is let go over. Windows torn
  off have no title bar: their headers move them, a window's only tab
  carries it to dock it elsewhere, and their top right area closes them,
  giving what they hold back to the main one. Windows keep their places
  in the layout. On Wayland, where the system doesn't say where windows
  are, tabs tear off but don't dock from one window into another by a
  drag; their menu moves them back.

```go
layout := ryugo.NewLayout(ryugo.DockSplit(ryugo.DockRow, []float32{0.25, 0.75},
	ryugo.DockArea(&ryugo.Pane{Kind: "files", Title: "Files"}),
	ryugo.DockArea(&ryugo.Pane{Kind: "editor", Title: "main.go"}),
))
ryugo.Dock(c.Key("dock"), layout, ryugo.DockOptions{
	Kinds:    []ryugo.DockKind{{Kind: "files", Title: "Files", Build: app.files}, {Kind: "editor", Title: "Editor", Build: app.editor}},
	OnChange: app.saveLayout,
}).Fill()
```

![A tab docking onto the right half of an area](docs/dock-light.png)

## Development

```sh
go vet ./...
go test ./...         # interaction tests through ui.Tester
go test -short ./...  # skips the tests that draw glass on the CPU
RYUGO_SNAPSHOTS=/tmp/ryugo go test -run 'Snapshot|SelectOpen' ./gallery/   # PNGs of every page
```

The website, with a page and a live preview of every component, is in
[website](website) (its pages in [docs](docs)): `bun install && bun run dev`
there.

Everything builds with `CGO_ENABLED=0` for Linux, macOS, Windows and
`js/wasm`. CI runs all of it and keeps the snapshots as an artifact.

## License

[MIT](LICENSE)

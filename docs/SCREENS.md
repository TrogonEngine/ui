# Screens

A `.screen` file is the layout of a window, a panel or a game's menu. It is data: a running program shows a saved change at once, and a file with a mistake leaves the last good layout in place.

```qml
// settings.screen
Column {
    padding: 24
    gap: 12

    Text { text: "Mail"; style: heading }
    TextField { placeholder: "Address"; value: mail.address; width: fill }
    Checkbox { text: "Tell me about new mail"; checked: mail.notify }

    List {
        items: mail.folders
        Row {
            gap: 8
            Text { text: item.name; width: fill }
            Button { text: "Open"; action: item.open }
        }
    }
    Button { text: "Save"; action: mail.save }
}
```

The program gives the names their meaning. A signal goes both ways.

```go
root := screen.Open("settings.screen", screen.Options{
	Files: os.DirFS("ui"), // or an embed.FS
	Data: screen.Data{
		Values: map[string]any{
			"mail.address": address, // state.Signal[string]
			"mail.notify":  notify,  // state.Signal[bool]
			"mail.folders": folders, // state.Signal[screen.Items]
		},
		Actions: map[string]func(){"mail.save": save},
	},
}).Watch(300 * time.Millisecond)
```

## Lists and grids

With no widget selected, the inspector shows the current canvas dimensions and the number of widgets. Select the root or jump to a widget by its ID under **Named widgets**. Give important controls an `id` such as `destination` to make them easy to find.

In the screen designer, open **Add → Lists**. Use **ListView** for a scrollable column of choices or **GridView** for tiles. Both draw only the visible part of the collection. Choose **List** when each item needs its own layout and actions, as in the folder example above.

```qml
Row {
    gap: 16
    ListView {
        width: 240
        height: 160
        rowHeight: 40
        label: "Destination"
        items: ["Pine Ridge", "Moon Bay", "High Pass"]
        selected: 1
    }
    GridView {
        width: 318
        height: 160
        cellWidth: 96
        cellHeight: 54
        gap: 6
        label: "Supplies"
        items: bag.names
        selected: bag.index
        onChange: bag.pick
    }
}
```

For an inventory, set `icons: ["items/key.png", "", "items/map.png"]` on the grid. Paths are relative to the screen file. Each tile uses the icon at its own index. Empty or omitted slots stay text-only. Use a `cellHeight` of 80 or more for large icons. Compact tiles keep the label when space is tight.

Give each view a width and height to define its viewport. The grid fits as many columns as it can. Set `divider: false` to hide the lines between list rows. In the inspector, enter comma-separated labels for `items` or a binding such as `{bag.names}`. If a label contains a comma, use the quoted list form, for example `["Port, North", "Pier"]`.

The default game look marks the selected row or tile in mint. The active selection turns amber as keyboard focus moves between controls. A click or the arrow keys change the single selection. The first item is index `0`, and `-1` means no selection. A literal sets the initial selection. To share changes with the game, supply `bag.names` as a `[]string` or a signal of that type, and `bag.index` as a writable `state.NewSignal(-1)` in `Data.Values`. Register `bag.pick` in `Data.Actions` to read the updated index after a selection changes. Set `enabled: false` to prevent interaction.

## Sizes

| `width` or `height` | |
|---|---|
| not set | As large as its content, unless its container stretches it |
| `120` | That size |
| `50%` | That part of its container |
| `hug` | As large as its content, always |
| `fill` | The space that the others leave, shared by `weight` |

`minWidth`, `maxWidth`, `minHeight` and `maxHeight` limit all of these. In a `Stack`, `anchor` names the edge or corner that `x` and `y` count from. `visible: false` takes no space.

All sizes are points. A point has as many pixels as the display, the system's settings and the program's own scale ask for, so nothing in a file depends on the resolution.

## Auto layout

Choose **Add → Auto layout** in the designer. **AutoGrid** puts its children into equal columns. It subtracts padding and gaps from the available width and fits as many columns as it can, up to `maxColumns`. A parent narrower than one column gets a single column. Hidden children leave no empty slots.

```qml
AutoGrid {
    width: fill
    minCellWidth: 144
    maxColumns: 4
    padding: 16
    gap: 12
    Button { text: "Map" }
    Button { text: "Journal" }
    Button { text: "Supplies" }
}
```

**Wrap** keeps the individual widths and starts a new line when the next child would overflow. Use it for tags or a row of actions. Use **Grid** for a fixed column count. To repeat a custom widget for game records, set `minCellWidth` on a vertical **List**. Its optional `columns` value caps the number that fit.

### Relative placement

**Add → Auto layout → Relative** positions children against the parent or another child. Give the reference widget an `id`. Select its sibling and use **Relative placement** in the inspector to choose the target for each axis.

```qml
Relative {
    width: fill
    height: fill
    gap: 8
    padding: 24
    Text { id: title; anchor: top; text: "Expedition" }
    Button {
        text: "Start"
        xTarget: title
        xAlign: center
        yTarget: title
        yAlign: below
        margin: [12, 6]
    }
}
```

| Axis | Sibling | Placement |
|---|---|---|
| Horizontal | `xTarget` | `rightOf` (default), `leftOf`, `left`, `center`, `right` |
| Vertical | `yTarget` | `below` (default), `above`, `top`, `center`, `bottom` |

The parent’s `gap` separates adjacent widgets. On linked axes `x` and `y` add signed offsets. Unlinked axes and links to hidden widgets use the parent anchor. Targets can appear later in the file. The editor rejects unknown names and cycles on the same axis.

### Spacing

Set **margin** for space outside the widget and **padding** for room inside. Use one number for all sides, two for horizontal and vertical, or four in left, top, right, bottom order. For example, `margin: [12, 8]` places 12 points on each side and 8 above and below. A fixed width includes padding. The margin adds to that width. A filling widget shares the available space including its margins. `SafeArea.margin` keeps its special meaning as a fraction of the screen.

### Right to left

A screen for Arabic, Hebrew, Persian or Urdu is laid out right to left. Set `Options.Direction` to `widget.RightToLeft` when you load it, or call `widget.SetLayoutDirection` on the window, and the whole screen is mirrored: the first child of a row stands at the right, left padding and margins are at the right, and a row justified to the end ends at the left. You write the file once, in left-to-right terms.

```qml
Reading { direction: leftToRight
    Row {
        Icon { name: "play" }
        Slider {}
    }
}
```

`Reading` lays its child out in a direction of its own. Use `leftToRight` for a part that keeps its order in every language, such as media controls or a phone number keypad.

Text needs no direction. Each paragraph takes it from its first letter, so Arabic reads right to left in an English screen and English left to right in an Arabic one; text with no letters, such as `12:30`, follows the screen. Text aligns to its `start` unless `align` says otherwise. `start` and `end` follow the direction of the text, `left` and `right` do not. Text fields work the same way: the caret moves through the text in reading order, and a selection across Arabic and English words is lit in several pieces.

Icons that point the way text reads, such as `arrow_back` and `chevron_right`, are flipped in a right-to-left layout. Set `mirror: false` to keep one, or `mirror: true` to flip another.

## Display scale

The designer resolution is in pixels. **Auto DPI** follows the host display. Select a percentage to preview another device. At 200% a 1280 × 720 screen has 640 × 360 layout points. The preview relays the new size to all widgets and reevaluates `when` rules. **Fit** and zoom only change magnification.

For a game, supply the render window as `Display` so the UI follows its framebuffer and scale as the window moves between monitors.

```go
ui := game.New(game.Options{
    Options: screen.Options{Files: files},
    Display: window,
})
```

Call `ui.Step(dt)` each frame. Send pointer positions in framebuffer pixels. For a host that reports changes through events, leave `Display` unset and call `ui.ResizeDPI(width, height, pixelsPerPoint)` on each size or scale change. The player's `ui.SetScale` multiplies this density. Games that use a fixed design height can continue using `ui.Resize(width, height)`.

## Sizes of the screen

`when` has values for some sizes only. They replace those outside, and the last block that applies wins.

```qml
Row {
    gap: 24
    when width < 600 { direction: vertical; gap: 8 }

    Column { width: 30%; when width < 600 { width: fill } }
    Text { text: "Drag a file here"; when width < 600 { visible: false } }
}
```

| Test | |
|---|---|
| `width < 600` | Also `<=`, `>`, `>=` and `height` |
| `portrait`, `landscape` | Higher than wide, or not |
| `width < 600 and portrait` | Both |

The size is that of the whole screen in points, also inside a form. Larger text leaves fewer points, so the layout for small screens also serves people who need that. Widgets with an `id` keep the focus when the layout changes, and what was typed or scrolled is still there when the old size comes back.

A `Text` with a `minSize` gets smaller before it is cut off or a word is split: `Text { text: title; size: 96; minSize: 28; maxLines: 1 }`. Its effects get smaller with it.

`uiscreen check` looks at the layout on both sides of each test.

## Forms

A file is also a widget for the other files in its folder. `property` declares what it takes, with or without a default.

```qml
// Field.screen
Row {
    property label
    property value: ""
    gap: 8
    Text { text: label; width: 120 }
    TextField { value: value; width: fill }
}
```

`Field { label: "Name"; value: user.name }` uses it. Widgets written in Go join through `Library.Register`; see [Widgets that the program draws](#widgets-that-the-program-draws).

## Text and fonts

A `Text` wraps where its width ends and grows in height. `maxLines` keeps the first lines, `ellipsis: true` ends text that was cut off in dots, and `wrap: false` keeps each line whole, so lines break only where the text has a line break.

```qml
Text {
    text: dialogue.line
    font: "Harbour"
    weight: 600
    italic: true
    maxLines: 3
    ellipsis: true
}
```

`font` names a family the program registered, and `weight` goes from 100 (thin) to 900 (black): 400 is regular and 700 bold, and it wins over `bold`. A family without that weight shows its closest one.

A game lays out and paints its texts with its own fonts by giving the screen a shaper, such as the engine's text module after it registered the game's fonts: `screen.Options{Shaper: shaper}`. Its texts then wrap, end in dots and take the families and weights of that module. A `Text` with effects keeps the window's own text, which effects are made for. Without a shaper, `font` names a family registered with `render.RegisterFontFamily`.

## Text effects

A `Text` takes effects, and so does a `Button` for its label. They paint in order, the first at the bottom, and do not change the layout.

```qml
// title.screen
Text {
    text: "GAME OVER"
    size: 96
    Shadow { y: 6; blur: 8; color: "#0008" }
    Outline { width: 4; color: "#2a0500" }
    Fill { colors: ["#fff3b0", "#ff8a00", "#c01800"]; angle: 90 }
    Bevel { depth: 3; light: 225 }
    Shine { every: 3 }
    Move { motion: wave; size: 4 }
}
```

| Effect | | Its own properties |
|---|---|---|
| `Fill` | Paints the letters | |
| `Outline` | A line around the letters | `width`, `offset`, `soft` |
| `Shadow` | The shape of the letters behind them | `x`, `y`, `blur`, `spread`, `inner` |
| `Glow` | Light around the letters | `size`, `strength`, `heat`, `inner`, `flicker`, `pulse`, `speed` |
| `Bevel` | A raised edge | `depth`, `round`, `light`, `elevation`, `shine`, `sunken`, `highlight`, `shade`, `soft`, `mirror`, `mirrorStops`, `mirrorSpeed` |
| `Extrude` | Solid sides | `depth`, `angle`, `shade`, `spread` |
| `Pattern` | Stripes, dots, checks or noise | `figure`, `size`, `amount`, `angle`, `soft`, `speed` |
| `Shine` | A band of light that passes | `width`, `angle`, `every`, `at` |
| `Move` | Moves each letter | `motion`, `size`, `speed`, `delay`, `every` |
| `Reveal` | Shows the letters one by one | `entrance`, `amount`, `overlap` |
| `Dissolve` | Burns holes into what is before it | `amount`, `size`, `edge`, `seed` |
| `Glitch` | Tears what is before it | `size`, `speed`, `seed` |
| `Reflection` | Mirrors what is before it | `height`, `gap`, `opacity` |
| `Trace` | Draws the edge as a pen does, and shows what is before it where the pen has been | `amount`, `width` |
| `Wipe` | Paints over the letters from one side, as the words of a song | `amount`, `angle`, `soft`, `byLine` |
| `Liquid` | Fills the letters up to a level | `level`, `wave`, `speed`, `foam` |
| `Particles` | Sparkles, sparks, snow, confetti, bubbles, dust or petals | `grain`, `amount`, `size`, `reach`, `speed`, `inner`, `seed` |
| `Veil` | Hides what is before it behind shimmering dust | `amount`, `size`, `speed`, `seed` |
| `Flame` | Fire that burns up from the letters | `height`, `heat`, `speed`, `seed` |
| `Lightning` | Sparks that jump along and off the edge | `reach`, `width`, `amount`, `speed`, `seed` |
| `Echo` | Fainter and fainter copies behind what is before it | `count`, `x`, `y`, `grow`, `fade`, `speed` |
| `Rough` | Uneven edges, as of chalk | `size`, `scale`, `speed`, `seed` |
| `Pixelate` | Turns what is before it into squares | `size`, `hard` |

Effects with a color take `color` (by default that of the text, black for `Shadow` and white for `Shine`), or `colors` with `stops`, `kind` (`linear`, `radial`, `sweep` or `contour`), `angle`, `perLetter` and `speed`. Where the effect has an angle or a speed of its own, those of the colors are `colorAngle` and `colorSpeed`. `Particles` takes only `color` or `colors`, one for each grain. `Extrude` lays its colors from front to back, so it has only `color`, `colors`, `stops` and `speed`. With a `spread` as wide as an `Outline` after it, the outline stands on the sides.

A value of the program can drive most of the numbers, such as `Reveal { amount: intro.progress }`. `uiscreen docs` marks them.

An unfinished effect is a good transition: `Trace`, `Wipe`, `Veil`, `Reveal` and `Dissolve` go from 0 to 1 with their `amount`, and `Liquid` with its `level`, so `Liquid { level: player.mana }` is a bar.

A form keeps a style for other files: a `Text` of its own, or only the effects.

```qml
// Lava.screen
Effects {
    property heat: 0.5
    Glow { size: 14; heat: heat; color: "#ff5000" }
    Fill { colors: ["#fff3b0", "#ff8a00", "#c01800"]; angle: 90 }
}
```

`Text { text: "Level 3"; Lava { heat: 0.8 } }` uses it. A program adds effects with `Library.Register` and a `Type` that has `Effect`, for example one that returns a `textfx.Func`.

### Looks

A look is a ready-made list of effects that grows with the font size of its text. It stands among other effects, before and after it, and `scale` makes it stronger or finer:

```qml
Text {
    text: "Level 3"
    size: 64
    Gold { scale: 1.2 }
    Shine { every: 4 }
}
```

Many looks have options of their own, and presets, which are settings with a name. What the file sets wins over the preset:

```qml
Gold { preset: rose; shine: 0.8 }
```

`uiscreen docs` lists the looks with their presets and options. Numbers and colors follow a value of the program if the file names one; such a number is kept within the limits of the option, while a number in the file that is outside of them is a mistake.

A form with the name of a look takes its place, and can use the look itself to add to it. A form can also be a look with settings of its own, such as `Gold { property tint: "#ffd700"; preset: rose; color: tint }`.

A program adds its own with `Library.RegisterLook`. Its options need names that a file can have, and not `preset` or `scale`:

```go
lib.RegisterLook(looks.Look{
	Name: "Tin", Doc: "Dull grey metal.", Group: "Metal", Tags: []string{"grey"},
	Options: []looks.Option{{Name: "shine", Doc: "How bright it is.", Kind: looks.Number, Max: 1, Default: float32(.3)}},
	Presets: []looks.Preset{{Name: "dull"}, {Name: "polished", Settings: looks.Settings{"shine": float32(.9)}}},
	Make: func(size float32, s looks.Settings) []textfx.Effect {
		return []textfx.Effect{textfx.Fill{Paint: textfx.Solid(grey)}, textfx.Bevel{Depth: size / 20, Shine: s["shine"].(float32)}}
	},
})
```

### Smooth edges

`antialias` of a `Text` or a `Button` is `normal`, `high` for finer edges that take about four times as long to paint, or `off` for hard pixels. Without it the window decides: see `TextSettings` below.

## Widgets that the program draws

A `Type` with `Draw` paints a widget itself, such as a compass, a radar or a map. Everything else is as with the other widgets: the file sets its properties and its place, mistakes have a line and a column, a saved file shows at once, and the visual editor offers it.

```go
library := screen.NewLibrary()
library.Register(screen.Type{
    Name: "Compass", Doc: "Shows where the player looks.", Example: `Compass { heading: 30 }`,
    Props: []screen.Prop{
        {Name: "heading", Kind: screen.KindNumber, Live: true, Doc: "In degrees."},
        {Name: "shape", Kind: screen.KindChoice, Choices: []string{"strip", "circle"}},
        {Name: "color", Kind: screen.KindColor, Live: true},
    },
    Size: func(a *screen.Args) geometry.Size {
        if a.Choice("shape", 0) == 1 {
            return geometry.Sz(96, 96)
        }
        return geometry.Sz(260, 28)
    },
    Draw: func(p *screen.Painting) {
        color, ok := p.Color("color")
        if !ok {
            color = widget.ColorWhite
        }
        p.Canvas.StrokeRect(p.Bounds, color, 2)
        drawNeedle(p.Canvas, p.Bounds, p.Number("heading", 0))
    },
})
```

`Compass { id: compass; heading: player.heading; anchor: top }` uses it, with the library in `screen.Options`.

| When | What happens |
|---|---|
| The file is loaded | `Size` runs, and can report mistakes with `Failf` |
| Layout | `Size` says how large it is, unless the file has a `width` or a `height` |
| Drawing | `Draw` paints within `p.Bounds`; what is outside is cut off |
| A `Live` value changes | It is drawn again. There is a new layout only if `Size` returns something else |
| It leaves the window | It no longer follows the values |

`Number`, `Bool`, `Choice` and `Color` return the values of this moment, and so do `LiveText`, `LiveTexts` and `LiveItems` with `.Get()`. A drawing that asks for `p.Time()` is drawn again in the next frame, so ask only while something moves.

A widget that takes input or has others inside comes from `New` instead, which returns any `widget.Widget`.

To draw the `Gauge`s and `Crosshair`s of all screens in the style of the program, set `Gauge` and `Crosshair` of the `Look`, as for a button. Their painters get the value, the shape and the color, and can leave a shape to `DefaultPainter`.

## Editing

```sh
go run ./cmd/uiscreen edit settings.screen      # visual editor
go run ./cmd/uiscreen check -json ui/           # mistakes, and what does not fit
go run ./cmd/uiscreen draw -o out.png settings.screen
go run ./cmd/uiscreen docs                      # every widget and property
```

Package `screen/designer` is that editor as a widget, for other programs. It keeps comments and the order of properties.

### Reorder menu entries and list items

Drag a row in a **ListView**, a tile in a **GridView** or an option in a **Radio** group directly on the canvas. For a **Dropdown**, click the field to expand it and drag its entries in place. The line marks the drop position. Release outside the choices or press **Esc** to cancel. To move the entire widget, hold **Shift** as you start dragging.

Scroll over a list or grid to reach more entries. For keyboard editing, select the widget and press **Enter** to open the full list of choices. Use **Up** or **Down** to pick an entry and **Alt+Up** or **Alt+Down** to move it. **Ctrl+Z** reverses one move, including its icon and numeric selection. The designer edits literal lists of two or more choices. For a live binding or a repeating **List**, change the order in the data source.

### Add widgets

What can be added stands under headings with an icon each, and a tooltip says what it is. Type in the field above to search, and Enter adds the best. A type that a program registers can bring both with `Type.Group` and `Type.Icon`, the text of an SVG file:

```go
lib.Register(screen.Type{Name: "Minimap", Doc: "Shows the level from above.", Group: "Game",
	Icon: `<svg viewBox="0 0 16 16"><path d="M2 4l4-2 4 2 4-2v10l-4 2-4-2-4 2z" fill="none" stroke="#000" stroke-width="1.5"/><circle class="accent" cx="8" cy="8" r="1.5"/></svg>`,
	// ...
})
```

The colors are those of the editor: shapes with `class="accent"` have its accent, and the others that of the text.

"Changes for" in the inspector says which sizes of the screen a change is for. With "All sizes" it is for all. With a condition such as "When width < 600" it goes into a `when` block, and the canvas gets such a size. A property with a colored name has its value from a `when` block at the size of the canvas, and a change goes there in both cases, so that it always shows. The options of a look are for all sizes.

Select a text, a button or a look in them, and the inspector has the section "Look":

- It shows the look on a word of the text. The arrows on both sides, or the left and the right key, go to the one before and after. Many steps are undone as one.
- A click, Enter or typing opens all looks, with the forms of effects in the folder and the looks of the program. Type to search in names, groups and tags, and choose a group below the field, with Tab and the arrows or the pointer. The canvas shows the look that the keys or the pointer are on, and Escape brings back the old one. "None" takes the look away. Other effects stay in each case.
- Below are the presets as small pictures, and a control for each option. Only what differs from the preset is written to the file. The arrow at an option takes its setting back, and "Reset all options" does it for all.
- "New look" in the list makes a look of what the text has, or a simple one if it has nothing. A name that nothing is called is taken from the search.
- "Save as a look" writes all effects and looks of the text, in their order, into a file of the folder such as `MyGold.screen`. The text uses that form then, and it is under "Saved". A value that is bound to a property of the screen becomes an option of the look.
- The pencil edits a saved look. At a look of the engine it is "Customize", and makes a copy first. "Duplicate the look" copies a saved one. The tile that is marked in the list has the same, with Ctrl+Enter and Ctrl+D, and Ctrl+Delete deletes a saved look after a question. That is refused while a file of the folder uses it, or cannot be read. Screens that a program builds in code are not checked.
- "Split into effects" writes the effects of the look into the file, to change each of them.

If a text has several looks, the section is for the selected one, or else for the first.

### Editing a look

While a look is edited, the inspector shows its effects in the order in which they are painted, and the canvas shows each change in all texts that use it. The line at the top says how many those are.

| Key in the list | |
| --- | --- |
| Up, Down, Home, End | selects an effect |
| Alt+Up, Alt+Down | moves it, as dragging does |
| Space | hides it on the canvas, as the eye does |
| Ctrl+D, Delete | duplicates or deletes it |

- Hidden effects are only not shown. "Done" writes them too.
- The button after a property makes it an option of the look, with a name and a default. Each text can set it then, under "Look". The bin after an option takes it away again, and puts its default where it was used.
- "Done" writes the file, and "Cancel" drops the changes since the last save. A look that was made only now goes with "Cancel". Undo and redo are for the look until then.
- If something else has changed the file, "Done" says so, and only the next one writes over it.

In a program, `Editor.WriteFile` allows all this, and without it none of it is shown. `designer.Folder` writes into a folder of the disk:

```go
ed.WriteFile = designer.Folder("ui")
```

Call `Editor.WriteLook` when the user saves, as the open look is a file of its own. `Editor.LookDraft` and `ResumeLook` are for programs that keep what is not saved yet, to open it again after a crash. `uiscreen edit` does not keep it.

## Games

Package `screen/game` shows screens over a game: a HUD, menus on top of each other, and focus by keyboard, gamepad or pointer. It draws into an image, so it works with any renderer.

```go
ui := game.New(game.Options{Menu: "pause", Options: screen.Options{Files: files, Data: data}})
err := ui.Show("hud")
```

`ui.SetTextSettings` is for the options menu of the game. It changes all texts at once, also in screens that are open: how smooth those are that do not say it, and whether texts have effects at all.

```go
ui.SetTextSettings(primitives.TextSettings{Antialias: textfx.High, NoEffects: player.Plain})
```

Programs with a window of their own have the same in `app.App`.

It adds these forms, which a file of the game with the same name replaces: `Meter`, `Hotbar`, `Wheel`, `Prompt`, `Subtitles`, `Slot`, `ItemGrid`, `PauseMenu` and `HudMenu`. Use `-game` to have them in `uiscreen`.

Without a `Look` in the options, a game has `game.Look()`: cream on dark plates that can be read over any scene, with amber only for what has the focus. To start from it, change its colors, text styles or painters:

```go
look := game.Look()
look.Colors["error"] = widget.Hex(0xE0457B)
ui := game.New(game.Options{Options: screen.Options{Files: files, Data: data, Look: look}})
```

```qml
// hud.screen
SafeArea {
    Hud {
        gap: 12
        Meter { id: health; label: "Health"; value: player.health; low: 0.25; anchor: bottomLeft }
        Meter { id: air; label: "Air"; value: player.air; shape: circle; anchor: bottomLeft }
        Crosshair { id: aim; shape: crossDot; spread: weapon.spread; anchor: center }
        Hotbar { id: hand; items: player.hand; anchor: bottom }
        Prompt { id: prompt; key: "E"; text: hud.prompt; anchor: bottom; visible: hud.near }
    }
}
```

### Text fields

A `TextField` in a menu gets characters from `ui.Type`, and the buttons `Erase`, `Delete`, `Home`, `End`, `SelectAll`, `Undo` and `Redo` edit it as Backspace, Delete, Home, End, Ctrl+A, Ctrl+Z and Ctrl+Y do. `Left` and `Right` move its caret, `Accept` submits it, and a held `Erase` or `Delete` repeats. `ui.Paste` puts the text of the platform's clipboard in, without line breaks and no longer than its `maxLength`. While `ui.TextInput()` reports true, give the keys of letters to `Type` and not to the game:

```go
if _, typing := ui.TextInput(); typing && r != 0 {
	ui.Type(r)
} else if b, ok := menuButtons[key]; ok {
	ui.Button(b, down)
}
```

An input method composes at the caret: set `Options.IME` to the platform's `gpucontext.IMEController`, which the focused field turns on and tells where its caret is, and give its events to `ui.IME`. `TextInput` has the same for a platform of another kind.

### A HUD that the player arranges

In a `Hud`, children at the same anchor stand in a column instead of over each other, the first one next to the edge. One with an `x` or a `y` has a place of its own. The player can move each child with an `id` to the top, the bottom or anywhere else, and change its shape:

| Widget | Shapes |
|---|---|
| `Gauge`, and so `Meter` | `bar`, `circle`, `arc`, `column` |
| `Crosshair` | `cross`, `crossDot`, `dot`, `circle`, `circleDot`, `tee` |
| `List` without columns, and so `Hotbar` | `vertical`, `horizontal`, `circle` |
| One that the program draws | the choices of its property `shape` |

`ui.EditHUD()`, or a button with `action: hud.edit`, starts it. The pointer drags a part. With a gamepad, `Next` and `Previous` choose one, the directions move it, `Accept` changes its shape and `Back` ends it. Parts that the program hides show meanwhile, those that the player hides are faint, and those that cover each other have a frame in the color `error`. Pause the game while `ui.EditingHUD()`.

| What the player does | Pointer | Button |
|---|---|---|
| Change the size of the part | wheel | `Larger`, `Smaller` |
| Change its color, if it is a `Gauge`, a `Crosshair` or drawn by the program with a property `color` | | `Recolor` |
| Hide it, or show it again | | `Hide` |
| Take back a change | | `Undo`, `Redo` |

The game decides which keys these are, and calls `ui.Button` with them. `HudMenu { id: hud }` is a ready-made menu for the rest. It is made of these, which any button or slider can use:

| Name | |
|---|---|
| `hud.edit` | Action: the player arranges the parts |
| `hud.layout.top`, `.bottom`, `.left`, `.right`, `.circle` | Action: arranges all of them at once. `Options.Layouts` adds more |
| `hud.undo`, `hud.redo`, `hud.reset` | Action: takes back a change, or all |
| `hud.scale` | Value from 0.5 to 2 |
| `hud.opacity` | Value from 0.1 to 1 |

`ui.HUD()` returns the result to save as JSON, and `ui.SetHUD` brings it back. A program can change everything there:

```go
hud := ui.HUD()
hud.Scale, hud.Opacity = 1.25, 0.8
hud.Parts["hand"] = screen.Part{Anchor: "top", Shape: "circle", Scale: 1.5, Opacity: 0.6, Show: screen.ShowAlways}
hud.Parts["aim"] = screen.Part{Color: "#00ff00"}
err := ui.SetHUD(hud)
```

The player arranges [widgets that the program draws](#widgets-that-the-program-draws) like the others. `Draw` gets the shape and the color that the player wants from `p.Choice("shape", 0)` and `p.Color("color")`, and the layout `circle` takes the shape of that name. A widget from `New` follows `Args.PartShape` and `Args.PartColor`.

`Circle` puts any widgets around a circle, and `Wheel` is a menu in one.

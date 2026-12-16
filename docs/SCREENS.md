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

## Sizes

| `width` or `height` | |
|---|---|
| not set | As large as its content, unless its container stretches it |
| `120` | That size |
| `hug` | As large as its content, always |
| `fill` | The space that the others leave, shared by `weight` |

`minWidth`, `maxWidth`, `minHeight` and `maxHeight` limit all of these. In a `Stack`, `anchor` names the edge or corner that `x` and `y` count from. `visible: false` takes no space.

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
| `Move` | Moves each letter | `motion`, `size`, `speed`, `delay` |
| `Reveal` | Shows the letters one by one | `entrance`, `amount`, `overlap` |
| `Dissolve` | Burns holes into what is before it | `amount`, `size`, `edge`, `seed` |
| `Glitch` | Tears what is before it | `size`, `speed`, `seed` |
| `Reflection` | Mirrors what is before it | `height`, `gap`, `opacity` |

Effects with a color take `color` (by default that of the text, black for `Shadow` and white for `Shine`), or `colors` with `stops`, `kind` (`linear`, `radial`, `sweep` or `contour`), `angle`, `perLetter` and `speed`. Where the effect has an angle or a speed of its own, those of the colors are `colorAngle` and `colorSpeed`. `Extrude` lays its colors from front to back, so it has only `color`, `colors`, `stops` and `speed`. With a `spread` as wide as an `Outline` after it, the outline stands on the sides.

A value of the program can drive most of the numbers, such as `Reveal { amount: intro.progress }`. `uiscreen docs` marks them.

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

`uiscreen docs` lists the looks, and the visual editor has them above the effects. Its button "Replace by its effects" writes the effects of a look into the file, to change each of them. A form with the name of a look takes its place, and can use the look itself to add to it. A program adds its own with `Library.RegisterLook`.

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

It adds these forms, which a file of the game with the same name replaces: `Meter`, `Hotbar`, `Wheel`, `Prompt`, `Subtitles`, `Slot`, `ItemGrid`, `PauseMenu`, `HudMenu` and `StyleMenu`. Use `-game` to have them in `uiscreen`.

Without a `Look` or a [`Style`](#styles-and-glass) in the options, a game has `game.Look()`: cream on dark plates that can be read over any scene, with amber only for what has the focus. To start from it, change its colors, text styles or painters:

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

### Styles and glass

A `game.Style` is how everything looks, in a few colors. `Options.Style` names the first one, and the player can choose another while the game runs:

| Style | |
|---|---|
| `trogon` | Dark plates. The default |
| `glass` | Glass that blurs what is behind it and bends it at the edges, with a bright rim |
| `clear` | The same, almost without blur |
| `frosted` | Only colors show through |
| `light` | Bright glass with dark texts |
| `prism` | Clear and thick, so that the edges split the light into colors |
| `aurora` | Violet glass with strong colors, and mint for the focus |
| `ember` | Smoked amber glass |
| `ice` | A thick block of bright glass, with colors in its edges |
| `obsidian` | Almost black glass with gold |
| `blueprint` | Blue plates with thin white lines and sharp corners |
| `contrast` | Black, white and yellow with thick lines, for those who see little |
| `neon` | Dark violet with cyan lines, and pink for the focus |
| `paper` | Bright paper with dark ink |
| `terminal` | Green on black |

Glass keeps its brightness within limits, so texts on it can be read over any scene.

Icons that are white, gray or black get the color of texts in the forms, so they show in every style. Other pictures stay as they are. `ink: onSurface` does it for any `Image`.

#### A style of your own, in code

Each style is a function, such as `game.Prism()`. It returns a new `game.Style`, so change it and give it to the game:

```go
func visor() game.Style {
	s := game.Prism()
	s.Title, s.Corner = "Visor", 2
	s.Ink, s.Focus = glass.Hex(0xD8FBFF), glass.Hex(0xFFB000)
	s.Glass.Blur, s.Glass.Tint = 1.5, glass.Hex(0x00414D).Alpha(.5)
	return s
}

ui := game.New(game.Options{
	Style:  "visor",
	Styles: map[string]game.Style{"visor": visor()},
})
```

`game.GlassOf("Mine", material)` starts from a `glass.Material` of your own.

`Custom` is for what the fields cannot say. It gets the look that they made, and the colors as a `game.Skin`. Put one of the painters of this package into your own, and write only what is different:

```go
type visorButton struct{ game.ButtonPainter }

func (v visorButton) PaintButton(c widget.Canvas, s button.PaintState) {
	s.Text = strings.ToUpper(s.Text)
	v.ButtonPainter.PaintButton(c, s)
	if s.Focused {
		c.DrawRect(geometry.NewRect(s.Bounds.Min.X, s.Bounds.Min.Y, 5, s.Bounds.Height()), v.Ink)
	}
}

s.Custom = func(l *screen.Look, p game.Skin) {
	l.Button = visorButton{game.ButtonPainter{Skin: p}}

	plate := l.Box["plate"]
	plate.Paint = func(c widget.Canvas, b geometry.Rect) { /* draw over the glass */ }
	l.Box["plate"] = plate

	l.Box["alarm"] = screen.BoxStyle{Background: p.Low, Padding: 12} // style: alarm
}
```

| What | Change in `Custom` |
|---|---|
| Controls | `l.Button`, `.Checkbox`, `.Radio`, `.Slider`, `.Gauge`, `.TextField`, `.Dropdown`, `.Crosshair`, `.ProgressBar`, `.ScrollView` |
| Panels and plates | `l.Box["panel"]`, `["plate"]`, `["side"]`, `["card"]`, `["key"]`, `["scrim"]`, each with its own `Glass` and `Paint` |
| Texts and colors | `l.Text`, `l.Colors` |

While the game runs, `ui.StyleOf(name)` returns a style, and `ui.AddStyle(name, s)` adds or replaces one. If it is the chosen one, all screens change at once.

#### A style in a file

Players and mods can do the first part without code. A file `sunset.style` next to the screens has what is different from its `base`, which can be a style made in code:

```json
{
  "base": "prism",
  "title": "Sunset",
  "ink": "#fff1e6",
  "focus": "#ff8fb8",
  "corner": 12,
  "glass": { "blur": 2, "tint": "#7a1f4d73", "dispersion": 1 }
}
```

| Field | |
|---|---|
| `ground`, `raised` | Plates and panels, and what stands on them |
| `ink` | Texts, and what is full |
| `focus` | What has the focus |
| `low`, `good` | What runs out, and what went well |
| `plate` | How opaque small plates are without glass, from 0 to 1 |
| `corner` | Radius of the corners |
| `edge`, `edgeWidth` | Line around plates and panels. A width of 0 is no line |
| `font` | Family of the texts |
| `glass` | `blur`, `depth` of the curved edge, `thickness`, `refraction`, `dispersion`, `saturation`, `tint`, `darkest`, `lightest`, `shine`, `light` (where it comes from, in degrees), `shadow`. `null` is no glass |

With `Options.Watch`, a saved style shows at once. `ui.Err()` has the mistakes.

#### A menu for the player

`StyleMenu { id: style }` is a ready-made menu for the player: all styles, sliders for the glass, and solid panels for those who read better without anything behind a text. It is made of these:

| Name | |
|---|---|
| `styles`, `style` | Values: the titles of all styles, and the chosen one |
| `style.glass`, `style.sunset` as actions | Choose a style |
| `style.glass` as a value | Whether the style has glass |
| `glass.blur`, `.refraction`, `.dispersion`, `.tint` | Values from 0 to 2, which multiply those of the style |
| `glass.solid` | Value: no glass at all |
| `glass.reset` | Action: the glass as it was made |

Save `ui.Style()` and `ui.Glass()` with the other settings, and bring them back with `ui.SetStyle` and `ui.SetGlass`.

#### Draw the glass

Glass needs the frame of the game, so `ui.Image()` has plain plates instead. There are two ways to draw it:

```go
ui.DrawOver(frame) // a frame in memory, an opaque *image.RGBA

for _, layer := range ui.Layers() { // a frame on the graphics card
	// 1. Draw each of layer.Panes with glass.Shader and pane.Uniforms(width, height, layer.Plain).
	// 2. Draw layer.Image over it with layer.Opacity. Upload it only if layer.Changed.
}
```

`glass.Shader` is WGSL, and its documentation lists the bindings. It needs a copy of the frame, with mipmaps for a wide blur.

In a file, `style: panel` and `style: plate` are glass if the style is, and `GlassPane { preset: prism; blur: 1; radius: 20 }` is a container with a glass of its own. Glass shows the game and the screens below, but not other widgets of its own screen.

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

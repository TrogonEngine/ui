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

`Field { label: "Name"; value: user.name }` uses it. Widgets written in Go join through `Library.Register`.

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

It adds these forms, which a file of the game with the same name replaces: `Meter`, `Prompt`, `Subtitles`, `Slot`, `ItemGrid` and `PauseMenu`. Use `-game` to have them in `uiscreen`.

```qml
// hud.screen
SafeArea {
    Stack {
        Meter { label: "Health"; value: player.health; anchor: bottomLeft }
        Prompt { key: "E"; text: hud.prompt; anchor: bottom; visible: hud.near }
    }
}
```

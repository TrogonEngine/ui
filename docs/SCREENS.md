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

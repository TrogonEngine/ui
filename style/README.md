# Trogon UI styles

This module is usable on its own with the Go standard library. It combines controls' visual states and paints onto RGBA destinations. The host owns the widget tree, input, fonts and frame timing. The Studio palette lives in the optional [studio](studio) package. No desktop theme is selected by importing the runtime.

## Draw a focused control

```go
theme := studio.Default()
look := theme.Button(true, style.Hovered | style.Focused).Scale(1.5)
err := style.Draw(dst, buttonBounds, parentClip, look, nil)
```

Import `github.com/trogonengine/ui/style` and `github.com/trogonengine/ui/style/studio`. Pass physical pixel rectangles and a scale applied once to the style. Use the resolved Text and Padding with the host's font service. Clip text to the control. Parent clipping allows a shadow to extend outside the control without leaking out of its container.

## Customize a game

Styles are values. Copy a theme per game, then change its tokens. A brush blends vertically between two straight-alpha sRGB colors. Use Solid for a flat color. Rules match all requested flags in order. A nil field inherits, while a pointer to an empty shadow removes it. Disabled suppresses other flags.

```go
theme := studio.Default()
theme.Secondary.Radius = 2
theme.Secondary.Fill = style.Brush{
    Top: style.RGB(0x204855), Bottom: style.RGB(0x10242d),
    Material: "grid",
}
materials := style.Materials{
    "grid": {Texture: gridImage, Shade: func(p style.Sample) color.NRGBA {
        c := p.Color
        if p.U < progress { c.G = 240 }
        return c
    }},
}
look := theme.Button(false, 0)
err := style.Draw(dst, bounds, parentClip, look, materials)
```

Materials resolve by name. Textures use nearest sampling over the original bounds and multiply the brush. The optional CPU shader receives the resulting color and normalized coordinates. Only trusted host code registers shaders. Missing resources return an error before the control is painted. The CPU renderer does not compile GPU shaders or cache rendered surfaces.

## Verification

Run `go test ./...` and `go vet ./...` from this directory. This is an independent Go module inside the fork. Running tests from the desktop module skips nested modules.

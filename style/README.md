# Trogon UI styles

Draw controls on RGBA images with the Go standard library. The host handles input, layout and text.

Import `github.com/trogonengine/ui/style` and `github.com/trogonengine/ui/style/studio`. This example draws a focused primary button with the [Studio theme](studio/).

```go
theme := studio.Default()
look := theme.Button(true, style.Hovered|style.Focused).Scale(1.5)
err := style.Draw(dst, buttonBounds, parentClip, look, nil)
```

Use physical pixel rectangles and scale the style once. Clip shadows to the parent and text to the button. For textures or trusted CPU shaders, pass named [materials](paint.go) instead of `nil`.

Run `go test ./...` and `go vet ./...` here. The parent module skips these tests.

[MIT license](LICENSE) · Andrey Kolkov and GoGPU Contributors

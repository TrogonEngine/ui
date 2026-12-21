# Get started with Trogon UI


Desktop widgets, layout and GPU rendering in Go. Studio and the game screens of Waterworks are built with it.

[All modules](https://trogonengine.github.io/docs/modules/) · [Changelog](https://trogonengine.github.io/docs/changelogs/ui/)

## Install

**Requirements:** Go 1.27 or newer

Run this command inside your Go module.

```sh
go get github.com/trogonengine/ui@main
```

## Try it

Run the widget gallery from the repository root.

```sh
go run ./examples/gallery
```

The [gallery](examples/gallery/) compares the Material 3, DevTools, Fluent and Cupertino themes. Start your own program from the [hello example](examples/hello/) or the [docking demo](examples/ide/).

## Screen files

[Screen files](https://trogonengine.github.io/docs/ui/screens/) describe a layout in text. They reload on save, and `uiscreen edit` opens one in a visual editor:

```sh
go run ./cmd/uiscreen edit menu.screen
```

## Without a window

- [offscreen](offscreen/) renders widgets to a picture. Select a theme explicitly.
- The [style module](https://trogonengine.github.io/docs/ui/style/) draws Studio and game controls on an RGBA image. It has its own `go.mod` and does not need the rest of the toolkit.

## Documentation

- [Getting started](https://trogonengine.github.io/docs/ui/getting-started/)
- [Architecture](https://trogonengine.github.io/docs/ui/architecture/) and the [render pipeline](https://trogonengine.github.io/docs/ui/render-pipeline/)
- [Custom widgets and themes](https://trogonengine.github.io/docs/ui/extensions/)
- [Versioning](https://trogonengine.github.io/docs/ui/versioning/)

## Test

```sh
go test ./...
go -C style test ./...
```

## License

Fork of [gogpu/ui](https://github.com/gogpu/ui).

[MIT](LICENSE) · Andrey Kolkov and GoGPU contributors.

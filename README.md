# Trogon UI

Desktop widgets, layout and GPU rendering in Go. Studio and the game screens of Waterworks are built with it.

[Documentation](https://trogonengine.github.io/docs/ui/) · [All modules](https://trogonengine.github.io/docs/#modules) · Fork of [gogpu/ui](https://github.com/gogpu/ui)

## Install

**Requirements:** Go 1.27 or newer

```sh
go get github.com/trogonengine/ui@main
```

## Try it

```sh
go run ./examples/gallery
```

The [gallery](examples/gallery/) compares the Material 3, DevTools, Fluent and Cupertino themes. Start your own program from the [hello example](examples/hello/) or the [docking demo](examples/ide/).

## Screen files

[Screen files](docs/SCREENS.md) describe a layout in text. They reload on save, and `uiscreen edit` opens one in a visual editor:

```sh
go run ./cmd/uiscreen edit menu.screen
```

## Without a window

- [offscreen](offscreen/) renders widgets to a picture. Select a theme explicitly.
- The [style module](style/) draws Studio and game controls on an RGBA image. It has its own `go.mod` and does not need the rest of the toolkit.

## Documentation

- [Getting started](docs/GETTING_STARTED.md)
- [Architecture](docs/ARCHITECTURE.md) and the [render pipeline](docs/RENDER-PIPELINE.md)
- [Custom widgets and themes](docs/EXTENSIONS.md)
- [Versioning](docs/VERSIONING.md)

## Test

```sh
go test ./...
go -C style test ./...
```

## License

[MIT](LICENSE) · Andrey Kolkov and GoGPU contributors.

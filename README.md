# Trogon UI

TrogonEngine’s fork of [gogpu/ui](https://github.com/gogpu/ui) provides desktop widgets, layout and GPU rendering in Go. For Studio and game controls, use the standalone [style module](style/). It draws to RGBA images without a window.

## Run the gallery

From this checkout with Go 1.25 or later, run the [gallery](examples/gallery/) to compare Material 3, DevTools, Fluent and Cupertino themes.

```sh
go run ./examples/gallery
go test ./...
go -C style test ./...
```

## Use the fork

Keep desktop imports under `github.com/trogonengine/ui`. Copy the UI requirement and matching fork replacements from the [Trogon SDK](https://github.com/TrogonEngine/trogon/blob/main/go.mod) into your application’s `go.mod`. Go ignores replacements in dependencies.

- Start with the [hello example](examples/hello/) or the [docking demo](examples/ide/).
- Render without a window using [offscreen](offscreen/). Select a theme explicitly.
- Write layouts in [screen files](docs/SCREENS.md), with a visual editor and reload on save.
- See [architecture](docs/ARCHITECTURE.md) and [custom widgets and themes](docs/EXTENSIONS.md).

[MIT license](LICENSE) · Andrey Kolkov and GoGPU Contributors

# UI API snapshots

`apigolden` records exported Go signatures, fields and methods for each supported platform. It omits struct tags and cannot verify runtime behavior. The loader uses the Go standard library.

From the repository root, regenerate the [baselines](testdata/) and review the diff.

```sh
export GOWORK=off
go -C tools test ./apigolden -count=1
go -C tools run ./apigolden -out apigolden/testdata/api_windows.txt
go -C tools run ./apigolden -goos linux -out apigolden/testdata/api_linux.txt
go -C tools run ./apigolden -goos darwin -goarch arm64 -out apigolden/testdata/api_darwin.txt
git diff -- tools/apigolden/testdata
```

Windows and Linux default to amd64. The header records the Go version, so regenerate all three files after a toolchain upgrade. The [minimum counts](main.go) guard against incomplete loads. To override them, supply both `-min-packages` and `-min-identifiers`.

Adapted from wgpu’s `tools/apigolden` and the [GoGPU loader](https://github.com/gogpu/gogpu/pull/575).

module github.com/trogonengine/ui

go 1.27.0

require (
	github.com/coregx/signals v0.1.1
	github.com/gogpu/gpucontext v0.32.3
	github.com/gogpu/gputypes v0.9.3
	github.com/trogonengine/canvas v0.1.2-0.20261224125631-afc80b66bdf4
	github.com/trogonengine/gpu v0.2.0-native.1.0.20270102144253-8fea553e21ad
	github.com/trogonengine/platform v0.57.0-native.1
	golang.org/x/image v0.45.0
	golang.org/x/text v0.41.0
)

require (
	github.com/trogonengine/shader v0.22.9-0.20261224184219-0667a3184d7b // indirect
	golang.org/x/sys v0.47.0 // indirect
)

exclude github.com/go-webgpu/goffi v0.6.9

exclude github.com/trogonengine/goffi v0.6.9-0.20261215015804-0008ff855f52

[![Go Reference](https://pkg.go.dev/badge/github.com/Jille/channelz.svg)](https://pkg.go.dev/github.com/Jille/channelz)

# channelz

This go library renders a few webpages for inspecting the [gRPC channelz data](https://github.com/grpc/proposal/blob/master/A14-channelz.md).

Usage is simple:

```go
channelz.Handle(http.DefaultServeMux, "/channelz/", channelz.ThisProcess())
```

It is inspired by https://github.com/rantav/go-grpc-channelz. The main feature added was inspecting the current process even if it doesn't run a gRPC server.

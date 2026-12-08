# Web Server Documentation

## Overview

This service is a GO HTTP server providing a REST API and static file hosting for
frontend assets. It uses only the Go standard library and structured logging via slog.

## Implemented features

* Static file serving at /static/ (serves embedded or on-disk files).
* SPA-friendly fallback: requests to unknown paths under /static/ return index.html when
  present.
* API endpoint: GET /api/state (provided by api.HandleStatus).
* Embedding support: frontend files can be embedded using Go's embed package for a
  single-binary distribution. This is planned; the current implementation serves files
  from disk.
* Verbose request logging middleware using internal/http/verbose.go and slog.
* Implement a custom FileServer `GoDingFileServer` for securing against folder listings
  and delivery of restricted files.

## CLI options

Using the CLI options is available to start GoDing for development and testing. In
production the configuration will be provided by the configuration files and the web
sever will be started by default.

* `serve`        -- command to run the web server
* --port <port>  -- (default: 8080) — set listening port.
* --verbose      -- (default: false) — enable verbose request logging (slog level/info output).

### Examples

To run the web server only (no midi receiving) you can use the following commandline:

``` cmd
go run main.go serve --port 8088 --verbose
```

To shut down the web server remotely the URL `/api/shutdown/` can be fetched (only in
dev mode) or the `serve.Stop()` function is called internally.

### REST Endpoints

Devices in the HomeDing eco system expose the following HTTP endpoints (excerpt):

* `GET /env.json` : Retrieve the current JSON configuration of the device. This device configuration reports the name of the device only.

* `GET /config.json` : Retrieve the current JSON configuration of the running elements.

* `GET /api/state` : Retrieve the current state and current values for all running
  running elements of the device.

* `GET /api/state/<type>/<id>` : Retrieve the current state and current values of a
  specific element by type and ID.
* `GET /api/state/<type>/<id>?<prop>=<value>` : Change a element property or
  configuration value at runtime or trigger an action in the device.
* `GET /api/shutdown` : Shut down the web server (in dev mode only)

These REST services can be used in the GoDing implementation to exchange Windows specific values
and trigger actions on the windows machine for the defined elements.


### REST Midi Endpoints

Internal packages register MIDI-related HTTP handlers with `serve.Handle(pattern, handler)`.
The MIDI command registers these handlers when it starts and `global.HasServer` is true.
The current handlers are implemented in `internal/midi/midiServices.go`.

All REST services use the `/api` prefix. The web server starts before elements and other
commands are initialized, so the `/api` routes are available as soon as the listener is ready.

* `GET /api/midi/devices` - Returns the available Windows MIDI input devices as a JSON array.
  Each item contains the device `ID` and `Name`.

* `GET /api/midi/lastmessage` - Returns the latest supported MIDI message received by the
  listener. The response object uses `lastMessage` as a string:

  ```json
  { "lastMessage": "[12] CC 60" }
  ```

When no supported MIDI message has been received yet, `lastMessage` is an empty string.
MIDI message strings use the format `[channel] ON note`, `[channel] OFF note`,
`[channel] CC controller`, or `[channel] PC program`.

### REST Audio Endpoints

* `GET /api/sessions` - Returns the active audio sessions on the default output device as
a JSON array. Session entries include their endpoint, process, active state, and volume data
when supplied by the Windows audio subsystem.


## Implementation approach

The web server is implemented in the folder [/cmd/serve](/cmd/serve).


### Request Routing

Routing is the process of deciding which function (or handler) should run when a request
is sent to the http server with a specific URL. This is implemented by multiplexers
for http requests (short `mux`).

Since this application is implemented starting with go 1.26.4 the enhanced standard
routing module `http.NewServeMux` of go is used in this application.

With the help of this mux the function that implement the functionality of a specific request
like RESTful API calls are registered.

### Implement Serving Static Files

Static files should be selected according to the startup mode:

* Developer mode is initiated by passing the `serve` command, for example
  `goding serve --folder ./web`. Parsing `serve` sets `global.DevFlag = true`.
* Production mode starts from the configured application startup without the explicit
  `serve` command and uses the files embedded in the executable.

In developer mode, static files are read directly from the folder configured by
`--folder`, defaulting to `global.WebFolder` (`./web`). `GoDingFileServer` resolves the
folder to an absolute path, rejects unsafe paths, allows only `GET` and `HEAD`, and
prevents directory listings and restricted file delivery. Reading from disk is useful
during development because frontend changes are available without rebuilding GoDing.
For example:

```text
goding serve --folder C:\Projects\goding\web --port 8088 --verbose
```

In production mode, `serve.Run()` should register a handler created from the embedded
filesystem instead of `http.Dir(global.WebFolder)`. The two handler implementations can
be selected explicitly:

```go
var webHandler http.Handler

if global.DevFlag {
	webHandler = GoDingFileServer(global.WebFolder)
} else {
	webSub, err := fs.Sub(embeddedWeb, "web")
	if err != nil {
		slog.Error("failed to open embedded web files", "error", err)
		return err
	}
	webHandler = http.FileServer(http.FS(webSub))
}

mux.Handle("/", webHandler)
```

The embedded branch must not access `global.WebFolder`; a binary started in production
contains all required frontend files. The developer branch must use
`GoDingFileServer(global.WebFolder)` and therefore requires the folder on disk.

The web server is not returning file content in all cases for security reasons.

* The folder containing the static files is per default `/web`and can be changed by
  parameter in development mode.
* Folder listing and delivery of files with restricted characters is prohibited.
* Request with the following substrings are denied: `..`, `:`
* Request of files starting with `_` are denied.
* Requesting files outside the web folder are denied.

### Embedding Static Files

Embedding is intended to package the complete `/web` directory into the executable using
Go's `embed` package. The implementation would declare an embedded filesystem and expose
it as an `fs.FS`, for example:

```go
import "embed"

//go:embed web/*
var embeddedWeb embed.FS
```

The HTTP handler could then create a sub-filesystem and serve it with the standard
library:

```go
http.FileServer(http.FS(embeddedWeb))
```

The embedded filesystem should remain read-only and should be used instead of
`http.Dir(global.WebFolder)` for a single-binary release. Development mode can continue
to use the `--folder` option to serve files directly from disk, so frontend changes do
not require recompilation.

The SPA fallback should serve `index.htm` for unknown paths below `/static/` only when
the index file exists. The existing security checks for traversal, restricted names,
methods, and folder listings must also be applied to the embedded handler.


## Implement Restfull services

* registering of HandleFunc in serve.go
* all using /api as prefix
  * JSON encoding of maps and sets


## See Also

* [How To Make an HTTP Server in Go](https://www.digitalocean.com/community/tutorials/how-to-make-an-http-server-in-go)
* [Golang HTTP server: basics](https://medium.com/@bartosz.piekny/golang-http-server-basics-6936ddab7474)

* [net/http documentation](https://pkg.go.dev/net/http)
* [Better HTTP server routing in Go 1.22](https://eli.thegreenplace.net/2023/better-http-server-routing-in-go-122/)

* TODO: check [multiplexer](https://qbit-glitch.github.io/golang_notes/projects/RestAPI/multiplexer.html)


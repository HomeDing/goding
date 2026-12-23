# Copilot instructions for goding

This repository is a Go web application and REST service project.
The project is built with Go 1.27.4 and uses the standard library (`net/http`, `log/slog`, etc.) rather than external frameworks.


## Current structure

* `/main.go` - entrypoint to the application and command line parsing
* `/cmd/` - all command line startable commands are implemented in this folder
* `/cmd/serve/serve.go` - HTTP server entrypoint, runs a goroutine
* `/cmd/midi/midi.go` - MIDI entrypoint, runs a goroutine
* `/cmd/help/help.go` - Help entrypoint, runs once and terminates the app after run.
* `/web/` -  This folder is the root folder for all static web content.
* `/api/state.go` - REST status handler
* `/internal/http/verbose/verbose.go` - request logging middleware
* `/readme.md` - About this project and further info


## Source code and documentation rules


### File Header

Every file containing go sourcecode must have a common file header above the package
definition with a short one line file description and the copyright statement like:

``` txt
// midi.go - MIDI event handling and listener management
//
// This file is part of the OpenSource GoDing project <https://github.com/HomeDing/goding>.
// Copyright (c) 2026-2026 by Matthias Hertel, <http://www.mathertel.de>
// This work is licensed under a BSD style license.
// See <https://github.com/HomeDing/goding/blob/main/LICENSE> for details.
```

This must be placed before the package statement and separated by a blank line at the end.

A short package description will follow to document the package purpose as a comment to
the package statement.


### Comments at the end of long statements

All statements that are longer than 6 lines and wrappend by brackets should have a
closing comment after the closing bracket mentioning the statement like

* `} // for` or
* `} // if`.

Optional the closing comment can include the condition or var used in the statement.

For if statements the closing bracket will be the closing bracket of the `else` part of the statement.


### Implementation Style

* With `if` statements this project prefers not to have long if statements and short
  else statements.
  Instead the if clause should be reversed so the short statement comes first and the
  else statement can be read in sight if the if clause.

* Setting a `Config` key after an element has started is a lifecycle error and must emit
  an error-level log using `slog.Error`. If functionality needs a value to change at
  runtime, model and store it as a `Values` entry instead of mutating configuration.

* All sourcecode files must have a "End" comment like as the last non-empty line like:

  ``` go
  // End.
  ```


### TODO Tracking

* Use the root `_todo.md` as the checklist for unfinished work explicitly marked with `TODO:` in source code.
* When adding a source-code `TODO:`, add a matching unchecked item to `_todo.md` and include the source file path.
* When completing a TODO, remove its source marker and remove or check off the matching `_todo.md` item so the two stay synchronized.
* Do not add speculative tasks to `_todo.md`; checklist items should be grounded in source `TODO:` markers.


### Logging and Output

Use structured logging via `slog` for all logging and HTTP requests.

Any other output must be written using the `fmt` package.


## Project Goals

* Keep the existing REST API behavior from HomeDing library
* Support a static file web server for a frontend or assets
* Use `http.NewServeMux` to create a standard `ServeMux` and use standard library
  middleware patterns where possible.
* Add or improve command-line options for port selection and verbose logging
* Avoid unnecessary external dependencies


## Command and Concurrency Patterns

* Init() -- internal initialization of the command package
* Help() -- print a brief help message to output
* ParseArguments(args []string) -- parse the given arguments for configuration
* Run() -- run the command
  * When using no background Goroutine, ignore the WaitGroup parameter andjust do what
    needs to be done.
  * When using a background Goroutine, set the local state to "started", call Add() on
    the Waitgroup and then start the go Goroutine, stop when signalled to stop by the local control channel
    and call Done() on the Waitgroup
* Stop() -- signal a stop command to the local control channel.


## WebServer

The application includes a HTTP server providing a REST API and static file hosting for
frontend assets. It only uses the Go standard library.


### Implemented features

* Static file serving at /web (serves embedded or on-disk files).
* SPA-friendly fallback: requests to unknown paths under /web return index.html when present.
* API endpoints: e.g. GET /api/state (provided by api.HandleStatus).
* Optional Verbose request logging middleware using internal/http/verbose.go and slog.

WebServer CommandLine options:

* "--port"    -- port to listen on
* "--web"     -- folder to serve static files from
* "--verbose" -- enable verbose logging


## MIDI

The application includes a receiver for MIDI.

The relevant events can be configured and actions will be created to trigger changes in the elements.


## Startup Flow and Commands

The startup flow is centralized in `main.go`, which acts as the top-level dispatcher for
the application. Here the commandline parsing is implemented and the required commands are started.

* Use the flag package for commandline parsing.

* The program first initializes all command packages by calling `<command>.Init()`.
  These setup functions register the available flags for each command.

* It then inspects the command line arguments in os.Args:
  * If no subcommand is provided, it defaults to serve.
  * Otherwise, it uses the first argument as the selected command, such as help or serve.
* Before dispatching, it parses the command-specific arguments:
  * help.ParseArguments(...) handles help-related arguments.
  * serve.ParseArguments(...) handles flags for the server command.
* The application then applies logging configuration based on the global verbose flag,
  adjusting the log level before execution.
* Finally, it calls the appropriate command runner:
  * help.Run() for help output
  * serve.Run() for starting the web server

In short, main.go performs three main steps for command startup:

* Initialize command modules and flags
* Parse the selected command and its arguments
* Execute the matching command handler
* This structure keeps command handling simple and makes it easy to extend with
  additional commands later.


All command implementations in the `/cmd` folder are implementing the following entrypoints:

* Init() -- for initialization of anything the command needs before starting any activity. This may include verifications of the environment.
* ParseArguments(args) --  parse all given arguments.
* Help() -- send any helpful information about functionality and parameters to the log output.
* Run() -- run the command once or start a goroutine to run a service.
* Stop() -- run the command once or start a goroutine to run a service.

To handle running of multiple goroutines the Run function has a
sync.WaitGroup parameter that must be used to signal the running background process.

func Run(wg *sync.WaitGroup) error {


## Logging

The project uses Go's standard library logging via `slog` rather than third-party
logging packages. Logging is implemented in a lightweight, structured way across
startup, HTTP serving, and MIDI handling.

* The default logging level is set to `LevelWarn` so all serious warnings
  and the errors will be added to the logging output.

* Startup and command flow in `main.go` configure the logging level from the `--verbose`
  flag. In normal mode, the app logs at warning level and above; in verbose mode, it
  enables debug-level output.

* The commands expose the `--verbose` option to change the logging level to `LevelDebug`
  so info and debug messages will be created too.

* HTTP request logging is also enabled using the `serve --verbose` option.
  Logging is handled by the middleware in `internal/http/verbose/verbose.go`,
  which records the request method, path, content
  type, duration, and emits an `info` log entry for each request.

* MIDI-related events in `internal/midihandler/listener.go` use structured logs for
  lifecycle events such as starting/stopping the listener, registering handlers, and
  reporting errors or warnings.

* The project’s logging practice is to keep logs simple, structured, and
  dependency-light: use `slog` with key/value fields, choose appropriate levels
  (`Debug`, `Info`, `Warn`, `Error`), and avoid ad hoc plain-text logging where
  structured context is useful.

* All output MUST be created using the `slog` package.

* In the Help() function of the cmd modules the output MUST be written using
  `fmt.Println(...)`.


## Build and Test

* Run the complete suite with `go test ./...`.
* Run element tests with `go test ./internal/elements/...`.
* Run one test with `go test ./internal/elements -run TestName`.
* Run registry tests with `go test ./internal/elements/registry`.
* Run audio tests with `go test ./internal/audio/...`.
* Format changed Go files with `gofmt -w <files>`.
* Use Windows build constraints for native Win32, COM, MIDI, OSD, window, and audio code.
* Perform a live Windows server/action smoke check for native audio/window changes when
  the relevant hardware or desktop window is available.


## Element and Test Conventions

* Element implementations extend `Base` and register a lowercase factory in `init()`.
* Generic factory tests belong in `internal/elements/factory_test.go`.
* Registry implementation tests belong in `internal/elements/registry/registry_test.go`.
* Element-specific tests belong in the matching `*_test.go` file for that element.
* Normalize canonical matching configuration in `Set()`: trim and lowercase `name`
  values there, not while retrieving `e.Config["name"]`.
* Map aliases at the start of `Set()`:
  * `value` maps to `volume`.
  * Legacy `device` maps to `name` for Input and Output.
* Do not create separate runtime entries for aliases such as `Values["value"]` or
  configuration entries such as `Config["device"]`.
* Windows volume is fixed to `0...100`. Use the shared `parseVolume` and
  `clampVolume` helpers; do not add element-specific `min`/`max` keys.


## Windows Audio and Session Conventions

* Audio endpoint and session COM operations belong in `internal/audio`.
* Element code uses the shared `deviceControl`, `setDeviceVolume`,
  `setDeviceMute`, `setSessionVolume`, and `setSessionMute` helpers.
* Input and Output resolve friendly names as case-insensitive substrings.
* Input supports role names `con` and `com`; Output supports `con`, `com`, and `mul`.
* Session names are case-insensitive session/application substrings.
* A session with process ID `0` is the `System sounds` pseudo-session.
* Window audio lookup uses PID-first lookup and name-fallback lookup.
* At startup, read actual volume/mute when those values were not specified in
  configuration; apply explicitly configured values otherwise and avoid startup OSD.


## REST and Migration Conventions

* Audio REST routes are registered under `/api/audio/sessions`,
  `/api/audio/input`, and `/api/audio/output`.
* MIDI REST routes remain under `/api/midi/...`.
* HTML diagnostic pages must load the corresponding `/api/...` JSON endpoints.
* When replacing or renaming an element key/action, update implementation, tests,
  documentation, sample configuration, and existing action references together.


### Further development needed

TODO: Embedding support: frontend files can be embedded using Go's embed package for a single-binary distribution.


## What to do

* enable embedding the files from /web into the binary using the embed package


## Developer notes

* The server builds a standard `http.ServeMux`; route registration and verbose middleware are centralized in `cmd/serve/serve.go`.
* Update route registration to use valid `http.ServeMux` patterns and avoid placeholder pseudo-routes such as `/task/{id}/` unless a custom router is added.
* If adding static file support, prefer a clean root path such as `/static/` or a SPA-friendly fallback.

> Use these instructions as the primary guide for changes in this repository. Keep the changes simple, idiomatic, and aligned with the project's existing standard library approach.


// Package main provides the command line parsing and command execution for the GoDing application.
package main

import (
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"sync"

	"github.com/deploymenttheory/go-bindings-win32/bindings/win32/ui/shell"
	wm "github.com/deploymenttheory/go-bindings-win32/bindings/win32/ui/windowsandmessaging"

	"github.com/gogpu/systray"

	"github.com/HomeDing/goding/assets"
	"github.com/HomeDing/goding/cmd/help"
	"github.com/HomeDing/goding/cmd/list"
	"github.com/HomeDing/goding/cmd/midi"
	"github.com/HomeDing/goding/cmd/serve"
	"github.com/HomeDing/goding/internal/audio"
	"github.com/HomeDing/goding/internal/config"
	"github.com/HomeDing/goding/internal/elements"
	"github.com/HomeDing/goding/internal/elements/registry"
	"github.com/HomeDing/goding/internal/global"
	"github.com/HomeDing/goding/internal/osd"
	"github.com/HomeDing/goding/internal/win"
)

// TODO: move global variables into a config struct and use a config file for configuration

var activeCommands sync.WaitGroup

var quitChannel = make(chan os.Signal, 1)

var helpMode bool = false

// check if a string is a command.
// Commands are the first non-flag token in the command line arguments.
func isCommand(a string) bool {
	return ((a == "help") ||
		(a == "serve") ||
		(a == "midi") ||
		(a == "list"))
} // isCommand()

type requestedCommand struct {
	name string
	args []string
}

// parseCommandArguments parses command arguments without starting commands.
func parseCommandArguments(command string, args []string) {
	switch command {
	case "help":
		help.ParseArguments(args)
	case "serve":
		global.DevFlag = true
		serve.ParseArguments(args)
	case "list":
		list.ParseArguments(args)
	case "midi":
		global.DevFlag = true
		midi.ParseArguments(args)
	default:
		slog.Error("unknown command: " + command + ". Use 'goding help' for usage information.")
		os.Exit(-1)
	}
}

// parseCommands collects and parses commands without starting goroutines.
func parseCommands(args []string) []requestedCommand {
	var command string
	var firstParamIdx = 1
	var lastParamIdx = 0
	commands := make([]requestedCommand, 0)

	for argIdx := range args {
		if !(argIdx == len(args) || isCommand(args[argIdx])) {
			lastParamIdx = argIdx
			continue
		}

		if len(command) > 0 {
			commandArgs := args[firstParamIdx : lastParamIdx+1]
			parseCommandArguments(command, commandArgs)
			commands = append(commands, requestedCommand{name: command, args: commandArgs})
		}

		if argIdx < len(args) {
			command = args[argIdx]
			firstParamIdx = argIdx + 1
			lastParamIdx = argIdx
		}
	}

	if len(command) > 0 {
		commandArgs := args[firstParamIdx : lastParamIdx+1]
		parseCommandArguments(command, commandArgs)
		commands = append(commands, requestedCommand{name: command, args: commandArgs})
	}

	return commands
}

func openBrowser(page string) {
	cmd := "open"
	shell.ShellExecute(0, &cmd, serve.BaseURL+page, nil, nil, wm.SW_NORMAL)
}

func initTray() *systray.SystemTray {
	tray := systray.New()

	menu := systray.NewMenu()

	menu.Add("Open Board", func() {
		slog.Info("Board clicked!")
		openBrowser("board.htm")
	})

	menu.Add("Open Config", func() {
		slog.Info("Config clicked!")
		openBrowser("config.htm")
	})

	menu.Add("About GoDing...", func() {
		slog.Info("About clicked!")
		// tray.ShowNotification("Update Available", "Version 2.0 is ready to install.")
		openBrowser("about.htm")

	})

	menu.Add("Quit", func() {
		slog.Info("Quit clicked, removing tray...")
		quitChannel <- syscall.SIGTERM
	})

	tray.SetIcon(assets.GodingIcon).
		SetDarkModeIcon(assets.GodingIcon).
		SetTooltip("GoDing!").
		SetMenu(menu).
		OnClick(func() {
			openBrowser("goding-index.htm")
		})
	tray.Show()
	return tray
} // initTray()

// Main entry point for the GoDing application.
// It initializes the application, parses command-line arguments, and runs the specified commands.
func main() {
	global.HasTerminal = win.HasConsoleWindow()

	// Set the default log level to warning to reduce verbosity in normal operation.
	slog.SetLogLoggerLevel(slog.LevelInfo)
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})))

	// Enable the following lines to get debug output from the start
	// slog.SetLogLoggerLevel(slog.LevelDebug)
	// global.VerboseFlag = true

	args := os.Args

	slog.Info("GoDing starting...")

	// Start the tray registration and the main window event loop.
	tray := initTray()

	// Start the OnScreenDisplay.
	global.Display, _ = osd.New()
	global.Display.SetTimeout(2)

	if len(args) == 1 {
		slog.Info("main no parameters, defaulting to 'midi serve'")
		args = append(args, "midi", "serve")
	}

	config.Init()
	if _, err := config.Load(); err != nil {
		slog.Error("failed to load config", "err", err)
	}

	commands := parseCommands(args[1:])

	for _, command := range commands {
		if command.name == "help" {
			helpMode = true
			help.Run(&activeCommands)
			return
		}
	}

	if len(commands) == 1 && commands[0].name == "list" {
		if err := list.Run(&activeCommands); err != nil {
			slog.Error("failed to start list command", "error", err)
		}
		activeCommands.Wait()
		return
	}

	stopDeviceWatch := func() {}
	if stop, err := audio.StartDeviceWatch(); err != nil {
		slog.Warn("failed to register Core Audio endpoint notifications", "error", err)
	} else {
		stopDeviceWatch = stop
	}

	for _, command := range commands {
		if command.name == "serve" {
			if err := serve.Run(&activeCommands); err != nil {
				slog.Error("failed to start web server", "error", err)
				os.Exit(-1)
			}
			if global.HTTPHandler != nil {
				audio.RegisterHTTPHandlers(global.HTTPHandler)
			}
			break
		}
	}

	if global.VerboseFlag {
		slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
			Level: slog.LevelDebug,
		})))
		slog.SetLogLoggerLevel(slog.LevelDebug)
		slog.Info("using verbose logging...")
	}

	deviceElement, err := elements.NewElement("device", "0")
	if err == nil {
		registry.Register(deviceElement)
	}

	config.Storage.CreateElements()
	registry.StartElements()
	global.ConfigMode = false // configuration is now loaded and processed, stop changing Config values in elements

	for _, command := range commands {
		switch command.name {
		case "midi":
			if err := midi.Run(&activeCommands); err != nil {
				slog.Error("failed to start MIDI command", "error", err)
			}
		case "list":
			if err := list.Run(&activeCommands); err != nil {
				slog.Error("failed to start list command", "error", err)
			}
		}
	}

	signal.Notify(quitChannel, syscall.SIGINT, syscall.SIGTERM)

	// Run a goroutine to listen for signals that will terminate the application.
	// When a signal is received, it will stop all running commands / goroutines and clean up resources before exiting.
	go func() {
		slog.Debug("[Signal] waiting")
		sig := <-quitChannel // Wait for a signal
		slog.Debug("[Signal] Caught signal", slog.Any("sig", sig))

		// Stop all co-routines and clean up resources before exiting.
		help.Stop()
		serve.Stop()
		midi.Stop()
		stopDeviceWatch()
		// And then stop the main window event loop.
		tray.Remove()
		global.Display.Destroy(false)
	}()

	if err := tray.Run(); err != nil {
		slog.Error("Tray initialization", "err", err)
	}

	activeCommands.Wait() // Block until all workers finish

	if global.VerboseFlag {
		slog.Debug("main.end")
		time.Sleep(time.Second * 1) // Give some time for cleanup before exiting
	}
} // main ()

// End.

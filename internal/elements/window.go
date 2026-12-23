//go:build windows

// window.go - Windows window foreground element implementation
//
// This file is part of the OpenSource GoDing project <https://github.com/HomeDing/goding>.
// Copyright (c) 2026-2026 by Matthias Hertel, <http://www.mathertel.de>
// This work is licensed under a BSD style license.
// See <https://github.com/HomeDing/goding/blob/main/LICENSE> for details.

// Package elements contains implementations of UI/control elements used by GoDing.
package elements

import (
	"fmt"
	"log/slog"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"github.com/HomeDing/goding/internal/audio"
	"github.com/HomeDing/goding/internal/common"
	"github.com/deploymenttheory/go-bindings-win32/bindings/win32/foundation"
	"github.com/deploymenttheory/go-bindings-win32/bindings/win32/system/threading"
	ui "github.com/deploymenttheory/go-bindings-win32/bindings/win32/ui/windowsandmessaging"
)

// Window finds an open application window and brings it to the foreground.
type Window struct {
	Base
	volumeConfigured bool
	muteConfigured   bool
}

// init registers the Window element type with the element factory.
func init() {
	RegisterFactory("window", NewWindowFactory)
}

// NewWindowFactory creates a Window element with an empty name configuration.
func NewWindowFactory(elementID string) common.Element {
	e := &Window{
		Base: *NewBaseFactory("window", elementID),
	}
	e.Config["name"] = ""
	e.Config["osd"] = "1"
	e.Values["volume"] = "50"
	e.Values["mute"] = "0"
	return e
}

// nameMatches reports whether name occurs in a window title or application name.
func (e *Window) nameMatches(title, applicationName string) bool {
	name := e.Config["name"]
	if name == "" {
		return false
	}
	title = strings.ToLower(title)
	applicationName = strings.ToLower(applicationName)
	return strings.Contains(title, name) || strings.Contains(applicationName, name)
} // nameMatches()

// getWindowTitle returns the title text of a Windows window.
func getWindowTitle(hwnd foundation.HWND) string {
	length, err := ui.GetWindowTextLength(hwnd)
	if err != nil || length <= 0 {
		return ""
	}

	buffer := make([]uint16, length+1)
	copied, err := ui.GetWindowText(hwnd, foundation.PWSTR(&buffer[0]), length+1)
	if err != nil || copied <= 0 {
		return ""
	}
	return syscall.UTF16ToString(buffer[:copied])
}

// getApplicationName returns the executable name of the process that owns a window.
func getApplicationName(hwnd foundation.HWND) string {
	var processID uint32
	ui.GetWindowThreadProcessId(hwnd, &processID)
	if processID == 0 {
		return ""
	}

	process, err := threading.OpenProcess(threading.PROCESS_QUERY_LIMITED_INFORMATION, false, processID)
	if err != nil || process == 0 {
		return ""
	}
	defer foundation.CloseHANDLE(process)

	size := uint32(260)
	for {
		buffer := make([]uint16, size)
		if err := threading.QueryFullProcessImageName(
			process,
			0,
			foundation.PWSTR(&buffer[0]),
			&size,
		); err == nil {
			imageName := syscall.UTF16ToString(buffer[:size])
			return filepath.Base(imageName)
		}
		if size <= uint32(len(buffer)) {
			return ""
		}
	}
} // getApplicationName()

// getWindowProcessID returns the process ID that owns a window.
func getWindowProcessID(hwnd foundation.HWND) uint32 {
	var processID uint32
	ui.GetWindowThreadProcessId(hwnd, &processID)
	return processID
} // getWindowProcessID()

// findAudioSession resolves an application session by window process ID, then by name.
func (e *Window) findAudioSession(hwnd foundation.HWND) *audio.SessionInfo {
	session := audio.FindSessionByPID(getWindowProcessID(hwnd))
	if session != nil {
		return session
	}
	name := e.Config["name"]
	if name == "" {
		return nil
	}
	return audio.FindSession(name)
}

// findWindow searches visible top-level windows and returns the first name match.
func (e *Window) findWindow() (foundation.HWND, error) {
	name := e.Config["name"]
	if name == "" {
		return 0, fmt.Errorf("window name is empty")
	}

	found := foundation.HWND(0)
	callback := syscall.NewCallback(func(hwnd foundation.HWND, _ foundation.LPARAM) uintptr {
		if found != 0 || !ui.IsWindowVisible(hwnd) {
			return 1
		}

		title := getWindowTitle(hwnd)
		applicationName := getApplicationName(hwnd)
		if !e.nameMatches(title, applicationName) {
			return 1
		}

		found = hwnd
		return 1
	})

	if err := ui.EnumWindows(ui.WNDENUMPROC(callback), 0); err != nil {
		return 0, err
	}
	return found, nil
}

// foreground finds a window and brings it to the foreground.
func (e *Window) foreground() (bool, error) {
	hwnd, err := e.findWindow()
	if err != nil {
		return false, err
	}
	if hwnd == 0 {
		return false, nil
	}
	if ui.IsIconic(hwnd) {
		ui.ShowWindow(hwnd, ui.SW_RESTORE)
	}
	ui.SetForegroundWindow(hwnd)
	return true, nil
}

// minimize finds a window and minimizes it.
func (e *Window) minimize() (bool, error) {
	hwnd, err := e.findWindow()
	if err != nil {
		return false, err
	}
	if hwnd == 0 {
		return false, nil
	}
	ui.ShowWindow(hwnd, ui.SW_MINIMIZE)
	return true, nil
}

// volume sets the audio session volume for the process that owns the named window.
func (e *Window) volume(volume int) (bool, error) {
	hwnd, err := e.findWindow()
	if err != nil {
		return false, err
	}
	if hwnd == 0 {
		return false, nil
	}

	session := e.findAudioSession(hwnd)
	if session == nil {
		return false, nil
	}
	if err := setSessionVolume(session, volume, e.Config["osd"] == "1"); err != nil {
		return false, err
	}
	return true, nil
}

// mute changes the audio session mute state for the process that owns the named window.
func (e *Window) mute(muted bool) (bool, error) {
	hwnd, err := e.findWindow()
	if err != nil {
		return false, err
	}
	if hwnd == 0 {
		return false, nil
	}

	session := e.findAudioSession(hwnd)
	if session == nil {
		return false, nil
	}
	if err := setSessionMute(session, muted); err != nil {
		return false, err
	}
	return true, nil
}

// Set applies Window configuration and handles foreground actions.
func (e *Window) Set(key, value string) bool {
	slog.Debug("window.set", "element", e.GetKey(), "key", key, "value", value)
	if key == "value" {
		key = "volume"
	}

	switch key {
	case "name":
		normalized := strings.ToLower(strings.TrimSpace(value))
		if !e.Base.Set(key, normalized) {
			return false
		}
		if e.isActive {
			e.applyStartupState()
		}
		return true

	case "foreground":
		name := e.Config["name"]
		if name == "" {
			slog.Warn("window name is empty", "element", e.GetKey())
			return true
		}

		found, err := e.foreground()
		if err != nil {
			slog.Error("window foreground failed", "element", e.GetKey(), "name", name, "error", err)
			return true
		}
		if !found {
			slog.Warn("window not found", "element", e.GetKey(), "name", name)
		}
		return true

	case "minimize":
		name := e.Config["name"]
		if name == "" {
			slog.Warn("window name is empty", "element", e.GetKey())
			return true
		}

		found, err := e.minimize()
		if err != nil {
			slog.Error("window minimize failed", "element", e.GetKey(), "name", name, "error", err)
			return true
		}
		if !found {
			slog.Warn("window not found", "element", e.GetKey(), "name", name)
		}
		return true

	case "volume":
		volume, ok := parseVolume(strings.TrimSpace(value))
		if !ok {
			return false
		}
		e.volumeConfigured = true
		if !e.Base.Set("volume", strconv.Itoa(volume)) {
			return false
		}

		name := e.Config["name"]
		if name == "" {
			slog.Warn("window name is empty", "element", e.GetKey())
			return true
		}
		found, err := e.volume(volume)
		if err != nil {
			slog.Error("window volume failed", "element", e.GetKey(), "name", name, "volume", volume, "error", err)
			return true
		}
		if !found {
			slog.Warn("window audio session not found", "element", e.GetKey(), "name", name)
		}
		return true

	case "mute":
		e.muteConfigured = true
		muted := parseBool(value)
		if !e.Base.SetBool("mute", muted) {
			return false
		}

		name := e.Config["name"]
		if name == "" {
			slog.Warn("window name is empty", "element", e.GetKey())
			return true
		}
		found, err := e.mute(muted)
		if err != nil {
			slog.Error("window mute failed", "element", e.GetKey(), "name", name, "muted", muted, "error", err)
			return true
		}
		if !found {
			slog.Warn("window audio session not found", "element", e.GetKey(), "name", name)
		}
		return true

	default:
		return e.Base.Set(key, value)
	}
}

// Start activates the Window element.
func (e *Window) Start() {
	slog.Debug("window.start", "element", e.GetKey())
	e.Base.Start()
	e.applyStartupState()
}

// applyStartupState applies explicit state or reads the window session state.
func (e *Window) applyStartupState() {
	hwnd, err := e.findWindow()
	if err != nil || hwnd == 0 {
		return
	}
	session := e.findAudioSession(hwnd)
	if !e.volumeConfigured {
		if session != nil {
			if volume, err := session.GetVolume(); err == nil {
				e.Values["volume"] = strconv.Itoa(clampVolume(volume))
			}
		}
	} else if volume, ok := parseVolume(e.Values["volume"]); ok {
		if err := setSessionVolume(session, volume, false); err != nil {
			slog.Warn("failed to set window volume at startup", "element", e.GetKey(), "volume", volume, "error", err)
		}
	}
	if !e.muteConfigured {
		if session != nil {
			if muted, err := session.GetMute(); err == nil {
				e.Values["mute"] = "0"
				if muted {
					e.Values["mute"] = "1"
				}
			}
		}
	} else if err := setSessionMute(session, e.Values["mute"] == "1"); err != nil {
		slog.Warn("failed to set window mute at startup", "element", e.GetKey(), "error", err)
	}
}

// Stop deactivates the Window element.
func (e *Window) Stop() {
	slog.Debug("window.stop", "element", e.GetKey())
	e.Base.Stop()
}

// End.

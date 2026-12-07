# Windows device detection

## Detecting device changes

The application's Windows message loop dispatches messages to the OSD window. Its window
procedure handles `WM_DEVICECHANGE` and, for `DBT_DEVNODES_CHANGED`, calls
`devicechange.Notify()`. Windows broadcasts this message when a device node is added or
removed. The notification is system-wide; it does not identify a MIDI device, and the
application does not register a separate device-interface notification filter.

## Audio endpoint changes

The audio package also starts a Windows Core Audio watcher from `main`. It registers an
`IMMNotificationClient` with the `IMMDeviceEnumerator` and receives callbacks for default
endpoint changes, device additions/removals, state changes, and endpoint property changes.
Each callback calls `devicechange.Notify()` so interested code can refresh cached endpoint
references. These callbacks can reflect hardware events or software-initiated changes,
such as changing the default endpoint. The watcher runs on a COM-initialized,
OS-thread-locked goroutine and is unregistered during application shutdown.

## Notification contract

`internal/devicechange` deliberately sends only an empty, coalesced signal. It does not
identify which device changed, what changed, or whether the change was hardware- or
software-initiated. Treat it as a hint that cached assumptions may be stale; each
subscriber must re-enumerate or otherwise validate the state it cares about. Subscriptions
are buffered with capacity one, so bursts of changes may be coalesced into one rescan.

`Volume` and `Output` each subscribe when started. A small goroutine waits for device-change
hints and clears that element's cached `DeviceInfo`. On its next volume or mute operation,
the element resolves the device again. Role endpoints such as `out:con`, `out:com`, and
`out:mul` query the current Windows default for their respective role on each operation.

## MIDI device discovery

The MIDI listener subscribes to device changes before its initial scan. It enumerates
input devices with WinMM's `midiInGetNumDevs` and reads each device's name with
`midiInGetDevCaps`. The configured `--device` value matches a device name
case-insensitively as a substring; `--device "*"` matches all input devices.

After the initial scan, the listener waits for either a stop signal or a device-change
notification. On notification, it enumerates devices again:

1. If an opened device is no longer present (or its name at that ID has changed), the
   listener logs an INFO message and stops, resets, and closes its WinMM handle.
2. Any newly available matching device is opened with `midiInOpen`, using the MIDI
   callback for that specific handle, then started with `midiInStart`.
3. If opening a matching device fails, the listener logs a warning. It will try again on
   the next device-change notification.

Devices already connected at startup are found by the initial scan. There is no periodic
polling; unrelated Windows device changes can also cause a MIDI rescan.

## MIDI message callbacks

Device-change notifications and MIDI-message callbacks are separate mechanisms. WinMM
does not provide one callback for every MIDI input device: the listener registers a
callback separately when it opens each matching device. That callback decodes supported
MIDI messages and passes them to the configured handler.


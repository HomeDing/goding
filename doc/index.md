# GoDing Documentation

GoDing is a Windows service application that uses element instances to control devices,
audio, MIDI input, and structured output through local actions.

## Implemented Elements

| Element | Purpose | Documentation |
| --- | --- | --- |
| `device` | Writes structured log messages and can change the configured log level. | [Device Element](device-element.md) |
| `midi` | Maps a MIDI message to an action and supports `$v` value substitution. | [MIDI Element](midi-element.md) |
| `output` | Selects a Windows output device and can set it as default or mute it. | [Output Element](output-element.md) |
| `volume` | Controls volume for output/input devices or application audio sessions. | [Volume Element](volume-element.md) |

All elements share configuration and runtime storage, key-based `Set` behavior, and lifecycle methods described in the [Base Element API](elements.md).

## Architecture and Features

- [Project Structure](project.md)
- [Configuration Example](config.md)
- [Windows Audio Control](audiocontrol.md)
- [Windows Device Detection](devices.md)
- [MIDI Receiver](midi.md)
- [Web Server](webserver.md)
- [Build Instructions](build.md)

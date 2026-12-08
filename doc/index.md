# GoDing Documentation

GoDing is a Windows service application that uses element instances to control devices,
audio, MIDI input, and structured output through local actions.

## Implemented Elements

| Element    | Purpose                                                                 | Documentation                       |
| ---------- | ----------------------------------------------------------------------- | ----------------------------------- |
| `device`   | System actions, write log messages.                                     | [Device Element](device-element.md) |
| `midi`     | Configure incoming MIDI message to actions.                             | [MIDI Element](midi-element.md)     |
| `output`   | Control output devices like speakers, headphones.                       | [Output Element](output-element.md) |
| `input`    | Control output devices like microphones or line-in |
| `keyboard` | Simulate keyboard key sequences.                                       | [Keyboard Element](keyboard-element.md) |
| `volume`   | Controls volume for output/input devices or application audio sessions. | [Volume Element](volume-element.md) |

All elements share the same implementation pattern and lifecycle methods described in the [Elements Implementation](elements.md).

## Architecture and Features

* [Project Structure](project.md)
* [Configuration Example](config.md)
* [Windows Audio Control](audiocontrol.md)
* [Windows Device Detection](devices.md)
* [MIDI Receiver](midi.md)
* [Web Server](webserver.md)
* [Build Instructions](build.md)

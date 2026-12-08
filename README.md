# Remote Control of your Windows based Machine

This application enables using dedicated Hardware to control and adjust various
Windows settings.

The supported types of devices are:

* Use a MIDI Controller with knobs and pads using the MIDI protocol
* Use a Arduino board with buttons or rotary encoders
* Use a Browser to see and control the current settings and values.

What you can control:

* Volume of a input or output device.
* Volume of the sound from an application to a output device.
* Mute/Un-Mute the input or output device.
* Switch output to a specific output device using a MIDI Controller.
* more to come...

The configuration of the application is given by a configuration file.  A visual
configuration is in the plan.

The application can be integrated with any HomeDing based IoT device.


## Build with Events and Actions over network

This application can be reached over the network.  Devices that want to change any
values can also use the local network with a lightweight http protocol and a simple
action‑based messaging model to connect and control.

No cloud platforms involved.

This enables building a local eco system of multiple devices that can run independently
without the need on any central server.

There are multiple implementations available supporting the communication:

* Based on the Arduino programming environment for devices using the ESP8266 and ESP32
  microprocessors. This can be found in the [Github HomeDing project](https://github.com/HomeDing/HomeDing)
  and is documented in detail on <https://homeding.github.io/>.

* A web server based on nodeJS to implement a portal / dashboard for all local available
  devices that can be found in the project [Github HomeDing/WebFiles project](https://github.com/HomeDing/WebFiles).

* A Go language based implementation to enable a Windows based PC or Laptop to act as a device
  that can be found in the project [Github HomeDing/GoDing project](https://github.com/HomeDing/GoDing) (This project).


## Status and Plan

GoDing is still an experimental HomeDing device implementation.


## One application for multiple types services

* A Web Server to have access to settings and current values and control the through a
  web interface
* Midi Receiver to get any midi messages like fader changes, button pushes or playing
  notes via a midi device.
* A Serial Receiver for Arduino based devices sending fader changes, button pushes via a
  serial interface
* maybe some other too ?

These servers can run in parallel and handle / trigger actions like :

* Keyboard events
* Other Midi Events
* Change and Control System parameters like the output volume


## Architecture

The system consists of several independent services running concurrently using Go goroutines.

```mermaid
---
config:
  theme: base
---
flowchart TD
    Browser[Web Browser]
    WebServer[Web Server]
    Network[Network Devices]
    Midi[MIDI Devices]
    Serial[Serial Devices]
    Elements[Elements and Event Engine]
    Actions([Actions])
    Audio[Windows Audio]
    System[System Actions]
    Keyboard[Keyboard Actions]
    Other[...]

    Browser --> WebServer
    Network --> WebServer
    WebServer --> Elements
    Midi --> Elements
    Serial --> Elements
    Elements --> Actions
    Actions --> Audio
    Actions --> System
    Actions --> Keyboard
    Actions --> OtherA
```

Each subsystem communicates through events and actions, keeping components loosely coupled and easy to extend.


## Why a Go based application ?


Go's concurrency model aka `Goroutines` is one of the language's most compelling
features hardly to find in other programming languages and by far less complex than
using Threads from the Operation system. Therefore Go was chosen to implement the
HomeDing compatible server for Windows PCs.

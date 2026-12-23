# Volume Element

The `Volume` element controls the volume of an audio device or application audio
session.  It embeds the common Base behavior; see the [Base Element API](elements.md)
for inherited identity, configuration, state, and lifecycle methods.


## Attributes

All configuration and runtime values are represented as strings.

| Attribute  | Kind          | Default           | Description                                                                                |
| ---------- | ------------- | ----------------- | ------------------------------------------------------------------------------------------ |
| `min`      | Configuration | `0`               | Lowest volume accepted by the element.                                                     |
| `max`      | Configuration | `100`             | Highest volume accepted by the element.                                                    |
| `endpoint` | Configuration | `out:con`         | Audio device or application session to control. See [Endpoint formats](#endpoint-formats). |
| `osd`      | Configuration | `1`               | Boolean enabling or disabling volume OSD updates.                               |
| `value`    | Runtime       | `50` before start | Current volume as an integer percentage. Values are clamped to `min` and `max`.            |
| `volume`   | Runtime alias | `50` before start | Alias for `value`; both runtime entries are kept synchronized.                             |

When the element starts, it reads the selected endpoint's current volume and stores it
in both `value` and `volume`.  Setting either runtime key applies the clamped volume to
the selected endpoint and updates both entries.  If `min` is greater than `max`, startup
logs an error and does not activate the element.  If no matching endpoint is available,
no system volume change is made.

`value`, `min`, and `max` must be valid integers.  A value that cannot be parsed is
rejected.  Setting a known key returns true even if its value is unchanged or an
endpoint operation has no effect; see the
[Base Element API](elements.md#Set-Return-Value) for return semantics.


## Endpoint Formats

An endpoint is written as a type and name separated by a colon.  The parser also accepts
a dot or hyphen as the separator and matches type prefixes case-insensitively.

| Endpoint     | Target                                                                                                                   |
| ------------ | ------------------------------------------------------------------------------------------------------------------------ |
| `out:con`    | Current Console-role output device (games, system notification sounds, and voice commands).                              |
| `out:com`    | Current Communications-role output device (voice communications).                                                        |
| `out:mul`    | Current Multimedia-role output device (music, movies, narration, and recording).                                         |
| `in:con`     | Current default input device.                                                                                            |
| `out:<name>` | First output device whose name contains `<name>`, ignoring case.                                                         |
| `in:<name>`  | First input device whose name contains `<name>`, ignoring case.                                                          |
| `app:<name>` | First application audio session whose name contains `<name>`, ignoring case. `app` can also be written as `application`. |

The role names may be written in full: `console`, `communication`, and `multimedia`
normalize to `con`, `com`, and `mul`.  The endpoint type accepts prefixes such as
`out`/`output` and `in`/`input`.  `out:main` and `out:console` also select the Console
role.  Application session names are matched case-insensitively as substrings.

Role-based endpoints are resolved from Windows' current default device each time volume
is read or changed; they are not cached.  A named device selects the first matching name
and is cached until an endpoint configuration change or device-change notification
invalidates it.  Application sessions are looked up when changed.


## Example Configuration

```json
{
  "Volume": {
    "main": {
      "min": "0",
      "max": "100",
      "endpoint": "out:con",
      "value": "50"
    },
    "communications": {
      "endpoint": "out:com",
      "volume": "35"
    },
    "player": {
      "min": "10",
      "max": "80",
      "endpoint": "app:player",
      "value": "35"
    }
  }
}
```

The `main` element targets the Console-role output device, `communications` targets the
Communications-role output device, and `player` targets the first matching application
session.  If an action sets `player` to `volume=95`, the element clamps and stores `80`
in both `value` and `volume` before applying it.


## Action Examples

Sending `volume/main?value=75` sets the Console-role output device to 75 percent.

Sending `volume/communications?volume=50` sets the Communications-role output device to 50 percent.

Sending `volume/player?volume=90` attempts to set the application session to 90 percent,
but it is clamped to the configured maximum of 80 percent.

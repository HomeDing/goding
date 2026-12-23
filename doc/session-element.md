# Session Element

The `Session` element controls a Windows application audio session. It can target
application processes such as Microsoft Edge or the `System sounds` pseudo-session.


## Attributes

All configuration and runtime values are represented as strings.

| Attribute | Kind          | Default | Description                                                     |
| --------- | ------------- | ------- | --------------------------------------------------------------- |
| `name`    | Configuration | Empty   | Case-insensitive substring used to find an application session. |
| `osd`     | Configuration | `1`     | Boolean enabling or disabling volume OSD updates.               |
| `volume`  | Runtime       | `50`    | Session volume from `0` to `100`.                               |
| `mute`    | Runtime       | `0`     | Boolean mute state applied to the selected session.             |

`value` is supported as an action alias for `volume`. Internally, the element only
stores and uses `volume`; setting `value` is mapped to `volume`.

Invalid numbers for `volume` are rejected and values outside the range are clamped.


## Matching

The configured name is matched case-insensitively against audio session names. It can
identify an application session such as `Microsoft Edge` or the `System sounds`
session.

The session is resolved again for each active action because application sessions may
appear or disappear.


## Example Configuration

```json
{
  "Session": {
    "edge": {
      "name": "Microsoft Edge",
      "volume": "75",
      "mute": "0",
      "osd": "1"
    },
    "system": {
      "name": "System sounds",
      "volume": "80",
      "mute": "0"
    }
  }
}
```


## Action Examples

Sending `session/edge?volume=75` sets the Microsoft Edge session to 75 percent.

Sending `session/edge?value=75` is also accepted and maps to `volume=75`.

Sending `session/system?mute=1` mutes the System sounds session.

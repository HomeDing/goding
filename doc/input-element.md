# Input Element

The `Input` element controls a selected Windows audio input device. It uses the
project's audio subsystem to find active capture endpoints by friendly name and
control volume and mute state.


## Attributes

All configuration and runtime values are represented as strings.

| Attribute | Kind          | Default | Description                                                                                         |
| --------- | ------------- | ------- | --------------------------------------------------------------------------------------------------- |
| `name`    | Configuration | Empty   | Case-insensitive substring used to find the first active input device whose name contains it.       |
| `osd`     | Configuration | `1`     | Boolean enabling or disabling volume OSD updates.                                                   |
| `volume`  | Runtime       | `50`    | Input volume from `0` to `100`. Invalid numbers are rejected; values outside the range are clamped. |
| `mute`    | Runtime       | `0`     | Boolean mute state applied to the selected input device.                                            |

`value` is supported as an action alias for `volume`. Internally, the element only
stores and uses `volume`; setting `value` is mapped to `volume`.

`device` is supported as a configuration alias for `name`.

Boolean values are stored as `"0"` or `"1"`. The parser accepts positive numeric values
and `true`, `yes`, or `on` as true; zero, negative numbers, `false`, `no`, `off`, and
unrecognized values resolve to false.


## Audio Behavior

When the element starts or a state change is applied, it looks up the first active input
device whose friendly name contains `name`, ignoring case.  The match is cached until
the `name` configuration changes or a device-change notification invalidates it.

Setting `volume` updates the selected input endpoint through Windows Core Audio. The
startup volume is applied when the element starts. Setting `mute` updates the endpoint's
mute state immediately while the element is active.

If no device name is configured or no match is found, the element logs a warning and
cannot apply volume or mute changes.


## Example Configuration

```json
{
  "Input": {
    "microphone": {
      "name": "USB Microphone",
      "volume": "75",
      "mute": "0"
    }
  }
}
```


## Action Examples

Sending `input/microphone?volume=75` sets the matching input device to 75 percent.

Sending `input/microphone?mute=1` mutes the selected input device, while
`input/microphone?mute=0` unmutes it.

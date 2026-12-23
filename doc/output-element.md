# Output Element

The `Output` element controls a selected Windows audio output device.  It uses the
project's audio subsystem to find active devices by friendly name, set a device as the
Windows default, and control that device's mute state.  See the
[Base Element API](elements.md) for inherited identity, configuration, state, and
lifecycle methods.


## Attributes

All configuration and runtime values are represented as strings.

| Attribute | Kind          | Default | Description                                                                                                                           |
| --------- | ------------- | ------- | ------------------------------------------------------------------------------------------------------------------------------------- |
| `name`    | Configuration | Empty   | Case-insensitive substring used to find the first active output device whose name contains it.                                        |
| `volume`  | Runtime       | `50`    | Output volume from `0` to `100`.                                |
| `default` | Runtime       | `0`     | Boolean flag. When set to a true value, the selected device is made the Windows default output device, then the flag is reset to `0`. |
| `mute`    | Runtime       | `0`     | Boolean mute state applied to the selected device.                                                                                    |
`device` is supported as a configuration alias for `name`.

Boolean values are stored as `"0"` or `"1"`. The parser accepts positive numeric values and the words `true`, `yes`, or `on` as true; zero, negative numbers, `false`, `no`, `off`, and unrecognized values resolve to false. Unknown attribute names are rejected. A known attribute's `Set` call reports that the key is recognized even if the device could not be found or the Windows operation had no effect; see the [Base Element API](elements.md#Set-Return-Value).

Invalid numbers for `volume` are rejected and values outside the range are clamped.

## Audio behavior

When the element starts, it looks up the first active output device whose friendly name
contains `name`, ignoring case.  The match is cached until the `name` configuration
changes or a device-change notification invalidates it.  The next volume,
default-device, or mute operation then looks the device up again.  If no device name is
configured or no match is found, the element logs a warning and cannot apply default,
volume, or mute changes.

Setting `default` to true invokes the Windows audio policy interface to make the
selected device the default for the Console, Multimedia, and Communications roles.
After attempting that operation, the `default` value is reset to `"0"`, so it acts as a
trigger rather than a persistent status indicator.

Setting `volume` updates the selected output endpoint through Windows Core Audio.  At
startup, the configured runtime volume is applied.  Setting `mute` updates the selected
endpoint's mute state immediately while the element is active.

`value` is supported as an action alias for `volume`. Internally, the element only
stores and uses `volume`; setting `value` is mapped to `volume`.

The element has no recurring work and inherits the Base implementation of `Loop`, which
returns false.


## Example Configuration

```json
{
  "Output": {
    "speakers": {
      "name": "Realtek",
      "default": "1",
      "mute": "0"
    }
  }
}
```

This selects the first active output device with `Realtek` in its name and requests that
it become the default output device.  The device search and Windows audio operations are
implemented by the `internal/audio` package.


## Action Examples

Sending `output/speakers?default=1` selects the first active output device with `Realtek` in its name and requests that it become the default output device.

Sending `output/speakers?mute=1` mutes the selected output device, while `mute=0` unmutes it.


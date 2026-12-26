# Switch Element

The Switch element stores a boolean value and emits actions when the value changes.

## Configuration

* `value` - initial value. Only `0` is low; all other supported boolean values are high.
* `label` - optional label used by UI integrations.
* `onValue` - action emitted whenever the value changes.
* `onHigh` - action emitted when the value changes to high.
* `onLow` - action emitted when the value changes to low.

## Actions

* `value=<n>` - sets the value to `1` except when the value is `0`.
* `toggle=1` - toggles between `0` and `1`.
* `start` and `stop` - control inherited element lifecycle state.

Outbound actions receive `$v` or `$value` replaced by the current switch value:

```json
{
  "switch": {
    "light": {
      "value": 0,
      "onValue": "digitalout/led?value=$v"
    }
  }
}
```

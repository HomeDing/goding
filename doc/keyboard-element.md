# Keyboard Element

The `Keyboard` element simulates Windows keyboard input using `SendInput`. It is
registered as a Windows element factory.

## Attributes

All configuration and runtime values are represented as strings.

| Attribute | Kind | Default | Description |
| --------- | ---- | ------- | ----------- |
| `command` | Configuration | Empty | Keyboard sequence to simulate when `type` is received. |
| `active` | Runtime | `0` | Inherited Base state: `1` while started, otherwise `0`. |

## Key Sequences

Use plus-separated names for a key combination, and comma-separated values for sequences
that should be pressed in order:

```text
Ctrl+C
Alt+Tab
Win+H
Ctrl+C, Alt+Tab
```

Names are case-insensitive. Common modifier names are `Ctrl`, `Control`, `Alt`, `Shift`,
and `Win` or `Windows`. The element also supports letter and digit names, function keys
such as `F1`, and named keys such as `Tab`, `Enter`, `Escape`, `Space`, `Home`, `End`,
`Insert`, `Delete`, arrow keys, and page keys.

## Example

```json
{
  "Keyboard": {
    "0": {
      "command": "Ctrl+C, Alt+Tab"
    }
  }
}
```

Sending the action `keyboard/0?type=1` parses `command`, presses and releases each
combination in order, and releases modifiers after their associated regular keys.

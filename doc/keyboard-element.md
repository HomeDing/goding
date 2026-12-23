# Keyboard Element

The `Keyboard` element simulates Windows keyboard input using `SendInput`. It is
registered as a Windows element factory.


## Attributes

All configuration and runtime values are represented as strings.

| Attribute | Kind          | Default | Description                                             |
| --------- | ------------- | ------- | ------------------------------------------------------- |
| `command` | Configuration | Empty   | Keyboard sequence to simulate when `type` is received.  |
| `active`  | Runtime       | `0`     | Inherited Base state: `1` while started, otherwise `0`. |


## Key Sequences

Examples first:

* `Hello` -- press the keyboard to generate "Hello", using Shift for the 'H' character.
* `{Ctrl+C}` -- Simulates pressing Ctrl and C together.
* `{Alt+Tab}` -- Simulates pressing Alt and Tab together.
* `{Win+H}` -- Simulates pressing Win and H together.
* `{Ctrl+C}{Alt+Tab}` -- Simulates pressing Ctrl and C together, then Alt and Tab together.
* `{ENTER}` -- Simulates pressing the Enter key.


## Regular Text

Regular characters just can be used.  The Shift key is automatically applied when using
uppercase letters or symbols that require it.

* `Hello` -- press the keyboard to generate "Hello", using Shift for the 'H' character.
* `Über` -- press the keyboard to generate "Über", using Shift for the 'ü' character.

Use Backslash to escape special characters like `{`, `}`, `"`, and `'`.

* `\{Hello\}` -- write Hello in curly braces literally, without interpreting it as a key sequence.
* `\"` -- write a double quote literally.


## Key combinations, special keys

Use curly braces for special keys or key combinations.  Use plus signs for keys pressed
together.  The configuration supports key names in a case-insensitive manner, e.g.,
`Ctrl`, `ctrl`, and `CTRL` are all valid.

Modifier Keys:

* `Ctrl` -- Control key
* `Alt` -- Alt key
* `Shift` -- Shift key
* `Win` or `Windows` -- Windows key

Special keys:

* `{back}` -- press the Back key.
* `{tab}` -- press the Tab key.
* `{clear}` -- press the Clear key.
* `{enter}` -- press the Enter key.
* `{return}` -- press the Return key.
* `{shift}` -- press the Shift key.
* `{ctrl}` -- press the Control key.
* `{alt}` -- press the Alt key.
* `{escape}` -- press the Escape key.
* `{home}` -- press the Home key.
* `{print}` -- press the Print key.
* `{printscreen}` -- press the Print Screen key.
* `{snapshot}` -- press the Snapshot key.

and commas or space for sequences pressed in order.  Inside the curly braces
spaces and comma can be used to separate key names like `{Ctrl-K Ctrl-T}`.


## Configuration Example

```json
{
  "Keyboard": {
    "dict": {
      "command": "{Win+H}"
    }
  }
}
```

Sending the action `keyboard/0?type=1` parses `command`, presses and releases each
combination in order, and releases modifiers after their associated regular keys.

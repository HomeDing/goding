# Window Element

The `Window` element finds a visible Windows application window and can bring it to the
foreground or minimize it. It is registered only for Windows builds.


## Attributes

All configuration and runtime values are represented as strings.

| Attribute | Kind          | Default | Description                                                                       |
| --------- | ------------- | ------- | --------------------------------------------------------------------------------- |
| `name`    | Configuration | Empty   | Case-insensitive name or title substring to find.                                 |
| `osd`     | Configuration | `1`     | Boolean enabling or disabling volume OSD updates.                                 |
| `active`  | Runtime       | `0`     | Inherited Base state: `1` while started, otherwise `0`.                           |
| `volume`  | Runtime       | `50`    | Volume level for the found window's application audio session, from `0` to `100`. |
| `mute`    | Runtime       | `0`     | Mute state for the window's application audio session: `1` muted, `0` unmuted.    |


## Matching

The configured name is matched as a case-insensitive substring against:

* the visible top-level window title; and
* the owning application's executable name.

The first matching window is selected. If it is minimized, it is restored before it is
activated.


## Configuration Example

```json
{
  "Window": {
    "browser": {
      "name": "Edge"
    }
  }
}
```


## Action Examples

Sending `window/browser?foreground=1` searches for a visible window whose title or
application executable contains `Edge`, restores it when minimized, and brings it to
the foreground.

Sending `window/browser?minimize=1` searches for the same window and minimizes it.

Sending `window/browser?volume=75` searches for the same window and sets the owning
application audio session to 75 percent.

Sending `window/browser?mute=1` mutes that audio session; `mute=0` unmutes it.

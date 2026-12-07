# Device Element

The `Device` element writes the exact `log` action value to standard output.
It has the element key `device/<id>`. For inherited identity, configuration, state,
and lifecycle behavior, see the [Base Element API](elements.md).

## Attributes

All configuration and runtime values are represented as strings.

| Attribute | Kind | Default | Description |
| --- | --- | --- | --- |
| `log` | Special action | None | Prints its value to stdout and is not stored in Config or Values. |

`log` is not a normal element property. It is intercepted by `Device.Set` and has no
persisted state.

## Example

```json
{
  "device": {
    "0": {}
  }
}
```

The action `device/0?log=level:high` adds `level:high` to stdout.
`device/0?log=anything` similarly adds `anything` to stdout. Neither value is
stored in the element's Config or Values maps.

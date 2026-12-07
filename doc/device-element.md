# Device Element

The `Device` element writes the exact `log` action value to standard output.
It has the element key `device/<id>`. For inherited identity, configuration, state,
and lifecycle behavior, see the [Base Element API](elements.md).

## Attributes

All configuration and runtime values are represented as strings.

| Attribute | Kind | Default | Description |
| --- | --- | --- | --- |
| `log` | Runtime | Empty | Last message written by the `log` action and printed to stdout. |

## Example

```json
{
  "device": {
    "0": {}
  }
}
```

The action `device/0?log=level:high` stores `level:high` in `Values["log"]` and adds
`level:high` to stdout. `device/0?log=anything` similarly adds `anything` to stdout.

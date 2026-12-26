# Scene Element

The Scene element sends a sequence of actions as one named preset.


## Configuration

* `steps` - array of actions emitted by the scene.
* `delay` - duration between automatically queued steps. Default is `100ms`; `0` disables automatic stepping.

The duration uses Go duration syntax such as `250ms`, `2s`, or `1m30s`. A numeric
value is interpreted as seconds.

```json
{
  "scene": {
    "day": {
      "steps": [
        "light/ceiling?brightness=100",
        "light/wall?brightness=20"
      ],
      "delay": "1s"
    }
  }
}
```


## Actions

* `start` - starts at the first step and queues all remaining steps.


## End

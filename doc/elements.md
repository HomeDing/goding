# Elements Implementation

Elements are the building parts in this project that can be created and specified by configuration.

Elements can interact with each other by Actions

The power, flexibility and the extensibility of ths project comes from 2 main design decisions:

1. the unified and standardized implementation of the Elements and
2. the way Elements can interact locally and over the network by using messages.

These were influenced by the [W3C Web of Things] standardization, the well-known Actor
Interaction Model concepts and the REST full addressing.


## Actor Model

The implementation has borrowed some of the ideas and principles of the “Actor Model”
that is a complete distributed, concurrent computing model.

The “Actors” and “Messages” in this computation model is similar to the “Elements” and
“Actions” in the HomeDing Library implementation. However, the HomeDing Library
implementation need to respect the limited CPU and memory power of and the things and
the network in between. Some pragmatic design decisions of the implementations have been
necessary.

Like in the Actor Model the functionality is encapsulated inside the elements that
have a unified interface to the outer world but differ in the inner implementation.

All Elements share a common interface to support the life cycle:

* creating new elements is done by a factory function like `NewOutputFactory` to create
  a new Output element. The factory functions are registered in the central factory so
  elements can be created by naming the element: `elements.NewElement(name, id)`.
* Elements are configured by setting properties using the `Set()` method.
* startup elements - `Start()` method
* receiving actions - Set() method
* Elements that need recurring work can use a goroutine or implement element-specific lifecycle code
* Terminating / stopping elements - not implemented yet; `Stop()` is not part of the current common element interface

The functionality of configuring elements by setting properties and receiving actions share the same implementation in the set() method.

The standard interface of every Element is defined by the base Element class. Every other Element is derived from this class and adding the specific functionality.

Actions are dispatched using an internal queue by actionQueue.Add() or actionQueue.AddOnce().


## Events

An Event is what happens inside an element like a new sensor value is available or a
timing condition has occurred. On this Event one or multiple actions can be created.

Event configurations therefore typically start with a `on` prefix like the `onValue` event
that occurs when the value of the elements changes. Example:

`"onValue": "(actions here)"`


## Actions

An Action is the data (key and value) that is passed over to the target element
mentioned in the action notation.

The notation for Actions is taken from the URL syntax using

`[host:]<type>/<id>?<key>` or `[host:]<type>/<id>?<key>=<value>`


### Examples

What you can see in the configuration is to setup this interaction by specifying the
event on the origin element and the actions that will be sent.

The notation and syntax of Actions is using the well-known URL scheme with server side
parameters. It is used internally when Elements in the same device interact but also on
the network when devices interact with each other.

* `output/speaker?volume=$v` -- send a volume change to the output element with id "speaker"
* `output/speaker?mute` -- send a mute action to the output element. As value = 1 is by default  the mute function is activated.
* `output/speaker?mute=0` -- send a mute action to the output element. Value = 0 to unmute.
The action `device/0?log=level:high` -- add `level:high` to stdout using the [Device Element](device-element.md).

The [Switch Element](switch-element.md) stores a boolean value and supports `value`
and `toggle` actions with `onValue`, `onHigh`, and `onLow` events.

Multiple comma-separated actions can be passed to `Add()` and are queued as separate actions:

* `digitalout/led?value=$v,digitalout/relais?value=$v`

Special wait actions pause processing before the next queued action. Use Go duration
syntax with `time.ParseDuration`, such as `500ms`, `2s`, or `1m30s`:

* `wait:500ms`
* `w:2s`

`AddOnce()` accepts only one action and rejects comma-separated multiple actions.

Remote-device addressing is also documented, but not implemented yet:

* mypanel:displaytext/temp=$v

The [Scene Element](scene-element.md) queues configured `steps` as presets. It supports
`start` and optional waiting between automatically queued steps.


## Base Element API

Element implementations embed `elements.Base` to share common identity, configuration,
state, and lifecycle behavior.


## Stored Data

`Base.Config` stores string configuration values that can be configured by reading the config files during startup.
`Base.Values` stores string runtime values.
`Base.Config` takes precedence over `Values` when a key exists in both maps.
`active` is a runtime attribute in `Base.Values["active"]`. `Base.IsActive()` returns the matching
boolean state for convenient code checks. `active` is `"1"` after `Start` and `"0"` after `Stop`.

The constructor initializes `Config["key"]` to the element key and `Values["active"]` to
`"0"`. An element key has the form `<type>/<id>`.


## Public Functions

| Function                       | Description                                                                                 |
| ------------------------------ | ------------------------------------------------------------------------------------------- |
| `NewBaseFactory(elType, elId)` | Creates a `*Base` element for an element factory to embed.                                |
| `(*Base).GetKey()`             | Returns the element key in `<type>/<id>` form.                                              |
| `(*Base).IsActive()`           | Reports whether `Start` has activated the element.                                          |
| `(*Base).Get(key)`             | Returns the value from `Config` or from `Values`. Returns an empty string for unknown keys. |
| `(*Base).Set(key, value)`      | Handles `start` and `stop`; otherwise sets a known Config or Values entry. Keys are lowercase and case-sensitive. |
| `(*Base).SetBool(key, value)`  | Sets a known Config or Values entry to `"1"` for true or `"0"` for false.                   |
| `(*Base).Start()`              | Marks the element active and sets `Values["active"]` to `"1"`.                              |
| `(*Base).Stop()`               | Marks the element inactive and sets `Values["active"]` to `"0"`.                            |
| `(*Base).Loop()`               | Base has no recurring work; always returns false.                                           |
| `(*Base).State()`              | Returns the runtime `Values` map.                                                           |


### Set Return Value

`Set` and `SetBool` return true when the key exists, even if its value was already the
same. They return false for an unknown key. The return value reports whether the key is
recognized; it does not report whether an element-specific side effect succeeded.

For example, setting `mute` to true on an `Output` element returns true even if it was
already muted. Setting an unknown key such as `socks` returns false.

Setting a Config key after activation logs an error, but `Base.Set` still updates the
value. Setting a runtime `Values` key does not produce that log.

`State` returns the underlying `Values` map, not a copy. Changes made to that map also
change the element's runtime values.


## Element Factory

Every element type provides a factory function named `New<Type>Factory`, where `<Type>`
uses the element name in PascalCase. The factory receives the element ID and returns a
registered `common.Element` implementation.

Examples:

* `NewBaseFactory(elType, elId)` creates the shared Base implementation.
* `NewDeviceFactory(elementID)` creates a Device element.
* `NewMidiFactory(elementID)` creates a Midi element.
* `NewOutputFactory(elementID)` creates an Output element.

A factory initializes every known Config and Values key, embeds `NewBaseFactory`, and
registers itself during package initialization:

```go
func NewOutputFactory(elementID string) common.Element {
  return &Output{Base: *NewBaseFactory("output", elementID)}
}

func init() {
 RegisterFactory("output", NewOutputFactory)
}
```

The factory registry uses the lowercase element type name. `NewElement(typeName, id)` looks
up that name and invokes the matching factory.

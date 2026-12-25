---
applyTo: "web/elements.json"
---

# Element Definition File

Keep `web/elements.json` synchronized with the registered Go element implementations.
Every entry describes configuration properties, runtime actions, events, and inherited
element behavior.


## Classification Rules

* Add configuration attributes to `properties`.
* Add runtime-changeable attributes to `actions`.
* Add configuration attributes starting with `on` to `events`.
* Always include `active` in `properties`.
* Always include `start` and `stop` in `actions`.
* Do not add aliases to `properties` or `actions`.
* Do not repeat an attribute in `properties`, `actions`, or `events`.
* Do not repeat the same action or event within an array.


## Inherited Behavior

The `element` definition represents Base element behavior:

* `properties`: `"key"`, `"title"`, `"description"`, `"room"`, `"loglevel"`, `"startup"`,
  `"active"`.
* `actions`: `"start"` and `"stop"`.

Concrete elements inherit these entries. Add only element-specific configuration,
runtime actions, and events to their own definitions.


## Go Element Mapping

When a Go element is added or changed, inspect its factory and `Set()` method:

* `Config` keys that are set at configuration time belong in `properties`.
* `Values` keys that can be changed at runtime belong in `actions`.
* `Config` keys beginning with `on` belong in `events`.
* `Set()` actions that change runtime state belong in `actions`.
* Alias keys mapped inside `Set()` must not be listed.
* Startup and stop remain inherited `start` and `stop` actions.

Examples:

* Input: `name` and `osd` are properties; `volume` and `mute` are actions.
* Output: `name` and `osd` are properties; `volume`, `default`, and `mute` are actions.
* Session: `name` and `osd` are properties; `volume` and `mute` are actions.
* Window: `name` and `osd` are properties; `foreground`, `minimize`, `volume`, and
  `mute` are actions.
* MIDI: `message` is a property, `onmessage` is an event.
* Keyboard: `command` is a property; `type` is an action.
* Device: `hostname` is a property; `log` is an action.


## Validation

* Keep `web/elements.json` valid JSON.
* Keep arrays free of duplicates.
* Keep property/action/event names distinct within an element definition.
* Verify concrete entries include `active`, `start`, and `stop`.
* Verify no implementation alias is listed as a property or action.

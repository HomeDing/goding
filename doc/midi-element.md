# MIDI Element

A MIDI element maps one MIDI message to an action. Create one element for each
message-to-action mapping in the configuration.

For inherited identity, configuration, state, and lifecycle methods, see the [Base
Element API](elements.md).


## MIDI message

The listener formats each supported MIDI event as a text string. The `message` attribute
must match one of these formats:

| Event          | Message string            | Example      |
| -------------- | ------------------------- | ------------ |
| Note on        | `[channel] ON note`       | `[2] ON C4`  |
| Note off       | `[channel] OFF note`      | `[2] OFF C4` |
| Control change | `[channel] CC controller` | `[2] CC 74`  |
| Program change | `[channel] PC program`    | `[2] PC 12`  |

Channels are zero-based. Note names use flat spellings and MIDI octave numbering; note
60 is `C4`, and note 72 is `C5`. A note-on event with velocity zero is represented as
a note-off event.

For example, the following configuration message matches a control-change event on
channel 2 from controller 74:

```json
{
  "message": "[2] CC 74"
}
```

Matching ignores letter case and spaces. For example, `[2] ON C4`, `[2] on c4`, and
`[2]onc4` match the same event.

Control-change and other value-bearing messages can be filtered by an inclusive
value range after a comma:

| Filter syntax | Meaning |
| ------------- | ------- |
| `[2] CC 74` | Match all values; the default range is `0-127`. |
| `[2] CC 74,1-127` | Match values from 1 through 127. |
| `[2] CC 74,1-` | Match values from 1 through the default maximum 127. |
| `[2] CC 74,-127` | Match values from the default minimum 0 through 127. |
| `[2] CC 74,0-0` | Match only value 0. |

Minimum and maximum bounds default to `0` and `127` when omitted. Both bounds must
be between 0 and 127, and the minimum must not exceed the maximum.


## Configuration Attributes

| Attribute   | Required | Description                                                                           |
| ----------- | -------- | ------------------------------------------------------------------------------------- |
| `message`   | Yes      | MIDI message string to match; see the formats and examples above.                     |
| `onMessage` | No       | Action string to enqueue when the message matches. `$v` is replaced with the message. |

Configuration property names are case-insensitive.  The element stores `onMessage`
internally as `onmessage`.

The `$v` value depends on the message type:

| Message type   | `$v`             | Example |
| -------------- | ---------------- | ------- |
| Note on        | Note velocity    | `64`    |
| Note off       | `0`              | `0`     |
| Control change | Controller value | `47`    |
| Program change | Program number   | `12`    |

If `onMessage` is omitted or empty, a matching message does not enqueue an action. The
MIDI listener's input device is selected separately with the `midi --device`
command-line option; see [MIDI Receiver](midi.md) for device discovery and listener
behavior.


## Runtime Attributes

none for this element.


## Example Configuration

```json
{
  "midi": {
    "K5": {
      "message": "[14] CC 74",
      "onMessage": "session/sysSound?value=$v"
    },
    "K8": {
      "message": "[14] CC 77",
      "onMessage": "output/main?value=$v"
    }
  }
}
```

In this example, a control-change message on channel 14 with controller 74 queues an
action for `session/sysSound`. The incoming controller value replaces `$v`. Element IDs
such as `K5` and `K8` identify the mappings in configuration; the MIDI message itself
determines when each action matches.


## Notes

* The MIDI Element has no runtime attributes and actions.  It only configures reactions
  to incoming MIDI messages.

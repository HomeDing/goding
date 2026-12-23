# Config Example

The setup for this example is a midi controller (AKAI LPD8 or similar) to send MIDI messages to the windows device.

``` txt
[AKAI LPD8] -- midi --> GoDing --+--> System volume
                                 +--> Application volume
                                 +--> Output device volume
```

The configuration example acts on defined MIDI messages to control the volume of the
system sounds, an application output volume and the volume of the current output device.

Example:

``` JSON
{
  "Element": {
    "e1": {
      "key1": "value1",
      "key2": "value2"
    }
  },
  "Output": {
    "main": {
      "name": "con",
      "volume": "50"
    }
  },
  "Session": {
    "traydio": {
      "name": "trdo",
      "volume": "20"
    },
    "bee": {
      "name": "bee",
      "volume": "20"
    },
    "syssound": {
      "name": "System sounds",
      "volume": "80"
    }
  },
  "midi": {
    "K5": {
      "message": "[14] CC 74",
      "onMessage": "session/syssound?value=$v"
    },
    "K7": {
      "message": "[14] CC 76",
      "onMessage": "session/bee?value=$v"
    },
    "K8": {
      "message": "[14] CC 77",
      "onMessage": "output/main?value=$v"
    }
  }
}
```

# KY11-D programmer's console

This directory owns the Experiment 005 model of the actual DEC KY11-D
programmer's console.

Black-box surface:

- **inputs:** operator OFF/POWER/LOCK, ENABLE/HALT, Switch register, LOAD ADRS,
  EXAM, DEP, START, CONT; processor-driven display/indicator values;
- **outputs:** panel control signals, Switch-register value, momentary console
  actions;
- **state:** physical switch positions, Switch register, ADDRESS/DATA displays,
  and status indicators;
- **probes:** structured `ky11d.*` observation events.

R(ADRSC), EXAM/DEP sequencing, START/CONT interpretation, and DATI/DATO requests
are intentionally **not** owned here. Those are KD11-A console-control semantics.

`terminal.ai` is a host presentation attached outside the hardware model. It is
not a debugger and does not define machine semantics.

## State-machine realization

`state_machine.ai` owns the operator-control transition relation. Power,
ENABLE/HALT, Switch-register changes, and momentary controls are represented as
explicit events. `panel.ai` stores the returned state and owns only presentation
state such as processor-driven lamps and displays.

Momentary controls are intentionally state-preserving transitions when the
physical panel state itself does not change.

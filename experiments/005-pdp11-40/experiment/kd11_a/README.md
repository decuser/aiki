# KD11-A processor console-control surface

Cut 1 admits only the processor-owned control state needed to connect the KY11-D
truthfully. This is not the complete KD11-A processor implementation; that is Cut
4.

Black-box surface admitted here:

- **inputs:** KY11-D ENABLE/HALT and momentary console actions with the current
  Switch-register value; later processor execution observations;
- **outputs:** KY11-D display completions, INIT/run/resume/single-instruction
  requests, and future UNIBUS DATI/DATO requests;
- **state:** console/running/waiting observation, R(ADRSC), prior manual operation,
  ENABLE/HALT, and pending console request;
- **probes:** structured `kd11a.*` control/state/request/completion events.

No instruction execution, register file, trap machinery, or UNIBUS engine is
implemented in this directory by Cut 1.

## State-machine realization

`state_machine.ai` owns the DEC-derived console-control transition relation as a
mostly pure function:

```text
current control state + event -> next control state + result
```

`control.ai` is deliberately thin: it stores the current state, applies the
transition, stores the returned next state, and emits structured observation.
Transition semantics do not depend on the observer or on store layout.

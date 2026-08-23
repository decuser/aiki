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

`terminal.ai` and `monitor.ai` are host presentations attached outside the
hardware model. They are not debuggers and do not define machine semantics.
The monitor renders processor-driven ADDRESS/DATA and Switch-register values as
both canonical octal and rune lamps (`●` on, `○` off). Lamp groups follow octal:
18-bit addresses are six triplets; 16-bit words are bit 15 followed by five
triplets. Hidden workspace tabs remain dormant, so lamp rendering is paid only
for a foreground or detached KY11-D view. The viewer presents OFF/ON/LOCK as
a three-position lamp selector and HALT as an independent control lamp; RUN is
not forced to be the logical complement of HALT.

## State-machine realization

`state_machine.ai` owns the operator-control transition relation. Power,
ENABLE/HALT, Switch-register changes, and momentary controls are represented as
explicit events. `panel.ai` stores the returned state and owns only presentation
state such as processor-driven lamps and displays.

Momentary controls are intentionally state-preserving transitions when the
physical panel state itself does not change.

## Invariants

- KY11-D owns physical/operator panel state, not processor microstate.
- R(ADRSC), EXAM/DEP sequencing, and bus requests remain outside this component.
- LOAD ADRS changes the ADDRESS display through processor-owned R(ADRSC) but does not alter the DATA display; EXAM/DEP are the manual operations that drive transferred data into DATA.
- Momentary controls do not silently mutate unrelated panel state.
- Processor-driven display inputs do not authorize processor actions.
- Observation is downstream of transition semantics and cannot change results.
- Rune lamps are a presentation projection of current public panel state; they
  never feed execution or panel-control state.
- Lamp cells use one blank terminal cell between adjacent runes and a wider three-cell gap at octal digit boundaries, so the prettiest `●`/`○` glyphs remain readable across terminal fonts.
- A hidden, nondetached KY11-D tab performs no lamp formatting or redraw work.

Focused `ky11_d_test.ai` certification exercises these ownership and transition
boundaries. Machine-wide console ownership is also certified in
`console_integration_test.ai`.

## Interactive workspace contract

The KY11-D workspace is a fixed-panel operator surface, not a polling dashboard.
On a conventional 80x24 terminal, rows 1-19 are reserved for the fixed machine
panel and rows 20-24 form a bounded command/history viewport. Command history
never scrolls the panel off screen. Larger terminals may provide more history
rows, but the panel remains fixed.

The `KY11-D>` prompt exists only while the KD11-A processor is actually halted.
Selecting ENABLE does not remove the prompt; operating START does as soon as the
processor begins execution. While the processor runs or waits, ordinary KY11-D
command input is not accepted. When the processor returns to HALT, the workspace
redraws current state once and restores the prompt.

There is no periodic presentation refresh. A halted machine redraws after an
accepted operator command. A running machine redraws only after real machine
progress is published by the supervisor. Background tabs are not active view
subscriptions; changing tabs atomically moves the workspace subscription to the
new foreground device. Detached views own independent subscriptions.

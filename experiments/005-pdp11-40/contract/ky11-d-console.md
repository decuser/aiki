# Cut 1 contract: KY11-D programmer's console and KD11-A console control

Status: DEC-derived contract for Experiment 005 Cut 1.

Controlling implementation proposal:
`proposals/active/pdp11-40-ky11-d-console.md`.

This contract records the DEC behavior admitted before the semantic UNIBUS, core
memory, or complete KD11-A processor are implemented. Experiment 004 is not an
authority for any statement below.

## Authorities

Primary:

- DEC-11-H40SA-B-D, *PDP-11/40,-11/35 (21 inch chassis) System Manual*,
  Chapter 3, especially section 3.2, Tables 3-1 and 3-2, and section 3.5.2.

Cross-checks:

- DEC, *PDP-11/40 Processor Handbook* (1972), console operation;
- DEC, PDP-11 UNIBUS documentation for INIT and bus-visible control behavior.

## Hardware boundary

The KY11-D is the programmer's panel. DEC describes console operation as
interacting with the processor through processor microprogram control. Therefore
Cut 1 separates the actual components:

```text
operator -> KY11-D -> KD11-A console control -> future UNIBUS / CPU execution
```

KY11-D owns the physical panel state and presents processor-driven lamps and
displays. KD11-A owns processor console-control state including R(ADRSC), manual
address sequencing, START/CONT interpretation, and the future bus/CPU requests
produced by those actions.

KY11-D is not modeled as a UNIBUS device or bus master.

## KY11-D physical/operator state

The PDP-11/40 panel has:

- OFF / POWER / LOCK;
- an 18-bit Switch register, MSB at the left, up = 1 and down = 0;
- LOAD ADRS, EXAM, CONT, ENABLE/HALT, START, and DEP controls;
- 18-bit ADDRESS and 16-bit DATA displays;
- RUN, PROC, BUS, CONSOLE, USER, and VIRTUAL indicators.

LOCK disables console panel controls except the Switch register. The processor
may still address the Switch register at physical address 777570.

ADDRESS displays the processor Bus Address Register. DATA displays a
processor-selected source. The panel does not calculate processor state.

## Base-system console addressing

KT11-D is not admitted until Cut 9. In the base PDP-11/40, console physical
addressing projects 160000-177777 to 760000-777777 when the lower address bits
select the I/O page.

LOAD ADRS supplies the Switch-register address to processor console control,
which preserves it in R(ADRSC) and presents the transferred address on ADDRESS.
The associated Switch-register value is presented on DATA as documented.

R(ADRSC) belongs to KD11-A console control, not to KY11-D panel state, and is not
modified by ordinary program execution. START can therefore return to the last
selected console start address.

## EXAM and DEP

EXAM causes processor console control to request a word read at R(ADRSC). DEP
causes it to request a word write of the low 16 bits of the Switch register.
Those become real UNIBUS transactions only after the UNIBUS and processor
execution paths are admitted.

Manual operations are word oriented:

- ordinary odd addresses ignore bit 0 for the transfer;
- the first EXAM or DEP after LOAD ADRS/HALT does not increment;
- EXAM immediately after DEP, or DEP immediately after EXAM, does not increment;
- repeated EXAM increments before the next EXAM;
- repeated DEP increments before the next DEP;
- processor internal-register console addresses 777700-777707 are the documented
  exception and increment by 1 rather than by 2.

After successful EXAM, ADDRESS and DATA correlate with the examined word. After
successful DEP, ADDRESS and DATA correlate with the deposited word.

A nonexistent-address EXAM times out without a processor trap and displays the
Switch-register address 777570 in DATA. A nonexistent-address DEP times out
without a processor trap and has no console-visible error indication. The actual
timeout source belongs to the semantic UNIBUS in Cut 2.

## ENABLE / HALT

ENABLE permits ordinary program control.

Moving ENABLE/HALT to HALT requests that the processor relinquish program control
at the documented processor boundary and enter console control. The exact
instruction/trap/bus boundary is a complete KD11-A responsibility in Cut 4.

HALT also selects the mode used for manual console operations and
single-instruction operation.

## CONT and single instruction

CONT never initializes the system.

- if processor execution is already running, CONT has no effect;
- in ENABLE while stopped under console control, CONT requests resume at the
  existing PC;
- in HALT while under console control, CONT requests one instruction and return
  to console control.

There is no separate KY11-D STEP switch. Single-step is the documented
HALT + CONT operation.

## START and INIT

START is distinct from CONT.

- if processor execution is already running, START has no effect;
- in HALT, START requests system clear/initialization but does not start program
  execution;
- in ENABLE, START requests initialization and then processor start at the
  address preserved in R(ADRSC).

UNIBUS INIT is a processor/bus effect. Cut 1 emits the request but does not
initialize nonexistent devices.

The programmed RESET instruction may also cause INIT, but RESET is a CPU
instruction and is not a console START operation. Its processor-internal effects
belong to Cut 4 and device-specific INIT effects belong to their device cuts.

## Displays and indicators

Between documented stop states, ADDRESS presents the processor-selected BAR/PC
value. DATA selection includes:

- panel HALT / single instruction: Processor Status word;
- programmed HALT: R0;
- WAIT: instruction register;
- RESET instruction: R0.

Those values are processor observations; Cut 1 does not create shadow registers
to manufacture them.

RUN denotes the processor clock/microprogram activity, not merely instruction
execution. DEC specifies RUN as on while operating on an instruction or looping
in console operation and as off while the microprogram is not processing, such
as asynchronous bus wait or RESET intervals. PROC, BUS, CONSOLE, USER, and
VIRTUAL are likewise processor-driven status indications.

## State-machine realization

The KY11-D and admitted KD11-A console-control surfaces are implemented as
explicit transition relations. Their semantic core has the form:

```text
current state + input event -> next state + result
```

The transition relation is observer-free and mostly pure. Device wrappers own
mutable storage and observation: they read the current state, apply the
transition, store the returned next state, and emit a structured transition
probe. Storage layout and trace consumers therefore cannot define or alter the
hardware transition semantics.

KY11-D momentary controls may be state-preserving transitions that emit panel
signals. KD11-A console-control transitions expose pending CPU/UNIBUS requests in
the returned processor-control state rather than hiding them in wrapper logic.

## Cut 1 executable boundary

Cut 1 admits:

- a KY11-D panel state machine;
- a KD11-A console-control state machine;
- explicit direct signals between them;
- explicit future CPU/INIT/UNIBUS requests;
- a visible terminal presentation of KY11-D;
- neutral structured observation of KY11-D and KD11-A control transitions.

Cut 1 does **not** admit:

- instruction execution;
- a UNIBUS transfer engine;
- core memory;
- processor register-file implementation;
- peripheral registers or behavior;
- KT11-D translation;
- interrupt arbitration or servicing.

Requests requiring those later components stop with an explicit dependency. No
private substitute is permitted.

## Cut 1 validation

The gate requires executable DEC-derived tests demonstrating:

1. LOCK preserves Switch-register access while disabling KY11-D controls;
2. KY11-D actions remain physical signals and do not interpret CPU semantics;
3. KD11-A owns R(ADRSC), LOAD ADRS projection, START/CONT interpretation, and
   EXAM/DEP sequencing;
4. START/CONT no-effect behavior while running is preserved;
5. ordinary odd word alignment and the 777700-777707 increment exception are
   preserved;
6. missing UNIBUS and instruction execution remain explicit dependencies;
7. processor completions, when supplied, drive KY11-D ADDRESS/DATA rather than
   direct cross-module state mutation;
8. pure transition tests demonstrate unchanged input state and explicit returned
   next state/results for KY11-D and KD11-A console control;
9. `ky11d.transition` and `kd11a.transition` probes expose before/after state while
   a silent observer and recording observer yield identical semantic results;
10. the terminal frontend visibly exposes the KY11-D panel and operates the real
   KY11-D controls;
11. focused Aiki formatter/linter/tests and the repository validation gate run
    successfully before the parent cut is marked GATED.

# KW11-L line time clock handbook

Status: **Cut 8 ACTIVE / focused and repository-wide Aiki tests pass; user gate pending**.

This directory reconstructs the DEC KW11-L Line Time Clock (M787) as a
first-class PDP-11/40 UNIBUS device. DEC's *KW11-L Line Time Clock Manual*
(DEC-11-HKWLA-B-D, 1974 printing) is the controlling device authority. The
PDP-11/40 system manual and peripherals handbook are cross-checks for address,
vector, and priority assignments.

## Identity and role

The KW11-L derives repetitive processor timing indications from the line-
frequency signal supplied by the cabinet power system. Hardware was available
for 50 Hz or 60 Hz operation. Experiment 005 admits the 60 Hz PDP-11/40
configuration by default while the component state machine can also be
constructed for 50 Hz.

The reconstruction models the programmer-visible threshold crossing as a line
pulse. It does not model the analog power waveform or threshold-detector
electronics.

## Configuration and programmer interface

```text
hardware             KW11-L / M787 Line Time Clock
LKS register          777546
interrupt vector      000100
priority              BR6
bit 06                interrupt enable (IE)
bit 07                interrupt monitor (MON)
default line source   60 Hz
```

The address selector is wired without A00. D06 and D07 are the only defined
register bits.

The manual's summary material names DATI and DATO as the bus cycles, while its
own noninterrupt programming example uses `CLRB LKS` and `TSTB LKS`.
Experiment 005 therefore admits:

```text
DATI   LKS / LKS+1       read register word presented by the device
DATO   LKS / LKS+1       apply documented D06/D07 DATO logic
DATOB  LKS               low-byte write needed by DEC's CLRB LKS example
```

Odd-byte DATOB is not admitted: D06/D07 occupy the low byte and the source does
not specify a useful high-byte write behavior. This is an explicit
reconciliation of the manual's programming example with its bus-cycle summary,
not an invented general byte-register model.

## Black-box ports

Inputs:

```text
UNIBUS DATI / DATO / admitted low-byte DATOB
UNIBUS INIT
line_pulse
advance(elapsed virtual nanoseconds)
interrupt_ack
```

Outputs/effects:

```text
slave_response(register value or zero)
interrupt_request(BR6, vector 000100)
observer transition records
```

State:

```text
frequency_hz
interrupt_enable
monitor
request_pending
phase_numerator
pulse_count
interrupt_request_count
```

The mutable wrapper in `clock.ai` owns the current state and observation hook.
`state_machine.ai` owns the state transition relation. `invariants.ai` checks
component-local state truths after every admitted transition.

## State-machine behavior

```text
current KW11-L state + event -> next state + result + effects
```

INIT:

- clears D06 (interrupt enable);
- sets D07 (monitor);
- clears any pending interrupt request.

DATO:

- loads D06 from BUS D06;
- D07 is not an ordinary writable register bit;
- BUS D07 clear clears monitor;
- disabling D06 clears a pending request.

Line pulse:

- sets D07;
- if D06 is set and no request is already pending, emits one BR6/vector-000100
  request;
- another line pulse while that same request remains pending does not create a
  second simultaneous bus request.

Interrupt acknowledgement:

- clears the interrupt-request state;
- does **not** clear D07. Software clears monitor through the documented register
  operation.

## Virtual-time input

The clock consumes integer machine nanoseconds from the Cut-7 DEC timing
authority; it never uses host wall time to decide when the PDP-11 clock ticks.
To represent 60 Hz without rounding a 16.666... ms period, the state machine
stores an exact phase numerator over a fixed 1,000,000,000 denominator:

```text
phase += elapsed_ns * frequency_hz
while phase >= 1,000,000,000:
    phase -= 1,000,000,000
    line_pulse
```

Thus 50 Hz and 60 Hz share one integer relation with no invented rounded clock
period. `machine.advance_time(...)` is the admitted Cut-8 machine port that
applies the resulting line-pulse effects through actual UNIBUS BR6 arbitration
and into KD11-A's pending interrupt input.

This cut deliberately does not replace virtual time with a host timer. Automatic
pacing policy belongs to the machine execution scheduler; the hardware clock's
input is elapsed PDP time.

## UNIBUS and INIT integration

KW11-L is attached after core memory as a real UNIBUS device. The UNIBUS wrapper
now owns reusable INIT-delivery ports. Assertion of BUS INIT broadcasts to
attached device initialization handlers. This avoids a KW11-L-specific reset
shortcut and establishes the same boundary later devices can use.

A generated clock interrupt uses the existing UNIBUS priority path:

```text
request BR6 -> grant -> SACK -> bus-master acquire -> vector delivery -> SSYN/ack -> release
```

The KD11-A receives level 6/vector 000100 only after the clock wins arbitration.

## Invariants

Local invariants include:

- frequency is exactly 50 or 60 Hz;
- phase numerator is always `0 <= phase < 1000000000`;
- interrupt request cannot remain pending while IE is clear;
- pulse and interrupt counters are non-negative integral values;
- monitor/register projection contains only D06/D07.

Interface invariants include:

- LKS remains 777546 and vector remains 000100;
- interrupt priority is BR6;
- INIT is delivered through UNIBUS, not around it;
- clock progress is driven by virtual PDP elapsed time, never host presentation
  or polling time;
- interrupt acknowledgement and monitor clearing remain distinct operations.

## Observation

`monitor.ai` provides a read-only raw hardware instrument showing:

- LKS and vector in canonical octal;
- BR6 priority and configured line frequency;
- IE, MON, and request lamps;
- current register word;
- exact phase numerator;
- pulse and interrupt-request counters.

The view is presentation-only and cannot pace or mutate the clock.

## Non-goals

Cut 8 does not model:

- analog line voltage or threshold-detector circuitry;
- electrical propagation delays inside M787;
- a separate host-clock-driven device;
- KW11-P programmable clock behavior;
- later device-specific interrupt policies.

## Certification evidence

Focused Cut-8 tests cover:

- INIT semantics;
- D06/D07 DATO behavior;
- DEC `CLRB LKS`-compatible low-byte clearing;
- 50 Hz and exact-rational 60 Hz phase progression;
- monitor/request distinction across interrupt acknowledgement;
- UNIBUS register routing and INIT broadcast;
- BR6 arbitration and vector 000100 delivery into KD11-A;
- read-only monitor projection.

Local acceptance on 2026-08-22:

```text
KW11-L focused tests                44 / 44 PASS
instrument-view tests               22 / 22 PASS
core-memory/attachment regression   67 / 67 PASS
repository-wide Aiki tests        1949 / 1949 PASS
```

The user-side repository gate remains authoritative for moving Cut 8 from
ACTIVE to GATED.

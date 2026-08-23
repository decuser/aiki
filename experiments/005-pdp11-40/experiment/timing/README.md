# PDP-11/40 machine virtual time and event scheduling

Status: **GATE CANDIDATE — focused Aiki-side evidence passes; user repository gate pending**.

This component owns Experiment 005's architectural-time contract. DEC Appendix C
of *PDP-11/40 Processor Handbook* is authoritative for base KD11-A instruction
timing. Time is represented as integer nanoseconds; the published values are
typical physical-hardware timings, but the reconstruction uses them as the
nominal architectural timeline.

## Design background

The scheduling shape follows established simulator practice rather than a
per-device host timer. SIMH's PDP-11 executes CPU work against a central event
interval and processes scheduled device service when the next event is due.
QEMU's virtual-time machinery similarly bounds CPU execution by the next timer
horizon while keeping host pacing separate from guest time.

Experiment 005 adopts that separation while retaining its stronger DEC-derived
instruction timing model:

```text
KD11-A modeled execution time
            |
            v
    machine virtual time
            |
      event scheduler
       /    |     \
   KW11-L  KL11  later devices
            |
     next event horizon
            |
            v
      bounded CPU FAST
```

A timed device schedules its next architecturally observable transition. It is
not advanced from host wall time and its observer tab never owns a timer.

## CPU timing contract

STEP and FAST are required to agree on architectural state **and modeled guest
time**. Timing meaning remains in Aiki. The generic state-machine intrinsic
contains no PDP-11 timing knowledge; the admitted KD11-A program reports timing
class counts and Aiki converts those counts using the same DEC timing contract.

The machine gives FAST both an instruction quantum and a guest-time horizon. A
FAST run stops at the first relevant boundary:

```text
030000 instruction quantum
next scheduled device-event horizon
trap / fault / halt
external supervisor boundary
```

The current admitted intrinsic subset is conservatively bounded by its longest
supported instruction duration before a horizon-limited batch is admitted. If
less than one such instruction fits, one architectural instruction executes and
any event that became due during that instruction is processed before the next
instruction. This preserves observable instruction-boundary ordering without
introducing electrical or microcycle simulation.

## Device scheduling contract

KW11-L is the first scheduler client. At machine construction it schedules the
first 60-Hz line pulse at guest time 16,666,667 ns. Each pulse performs the real
KW11-L state transition and schedules the next pulse by absolute pulse ordinal,
preventing integer-nanosecond rounding drift.

Normal `machine.cpu_run()` therefore advances the machine timeline and fires
line-clock events. The permanent 60,002-instruction witness advances guest time
to 100,504,400 ns and produces six KW11-L line pulses without any explicit
clock diagnostic call.

KL11, RK11, TM11, and other timed components are expected to schedule their own
future observable transitions on this same timeline.

## Host execution and pacing

Guest time and host pacing are separate.

```text
native      run as fast as the host can sustain
N x         target N times historical guest speed if achievable
```

A requested multiplier is a target, never permission to distort guest time. If
the host cannot sustain the requested rate, execution continues at maximum
achievable speed. Native RUN has no deliberate pacing sleep. The supervisor still returns
between bounded FAST pumps and uses a zero-delay host yield while KD11-A is
running, so input and observer work can run without imposing a fixed
millisecond throttle.

KD11-A HALT is different from stopping the simulated machine. Autonomous
hardware continues to operate. While the processor is halted, the interactive
supervisor samples elapsed host idle time at a modest cadence and maps that
interval 1:1 into machine virtual time. This lets KW11-L and pending serial
operations remain alive without a zero-delay busy-spin. It is an operator-idle
bridge, not a device timing source: device deadlines remain expressed entirely
in guest virtual time. A future explicit multiplier/pacer can replace the 1x
idle mapping without changing device semantics.

An explicit multiplier/pacer may be added above this virtual-time mechanism; it
must not participate in device semantics.

## Performance gate

The permanent operational witness is:

```text
MOV #072460,R0      ; 30000 decimal iterations
loop: INC R1
      SOB R0,loop
      HALT
```

It executes 60,002 guest instructions and represents 100,504,400 ns of modeled
PDP-11/40 time. The 030000-instruction bounded FAST quantum remains the maximum
normal pump size.

On the user's authoritative host before this scheduler reconciliation, twenty
consecutive runs completed in 30–35 ms with 20/20 `HEADROOM PASS >=2x` (median
about 33 ms, roughly 3.05x historical CPU speed). The timing-scheduler gate must
preserve at least the existing `>=1x` requirement and preferred `>=2x` headroom.

## Gate

The timing architecture gates when all of the following hold:

1. DEC instruction-timing tests pass.
2. STEP and FAST produce equal architectural state and equal modeled guest time.
3. Scheduler ordering/deadline tests pass.
4. Ordinary machine CPU RUN advances virtual time and drives KW11-L line pulses.
5. A device event cannot be skipped by a FAST quantum.
6. The intrinsic realtime/headroom witness remains green.
7. Full repository validation passes on the user's authoritative toolchain.

# Intrinsic State-Machine Engine

Status: ACTIVE — neutral engine admitted; KD11-A production admission locally passed, repository gate pending

## Purpose

Add a generic Go-backed state-machine execution capability that preserves
Aiki-defined semantics while removing evaluator overhead from hot transition
loops. The PDP-11/40 reconstruction is a stress test and first prospective
consumer; it is not part of the intrinsic's semantic vocabulary.

## Boundary

```text
Aiki machine definition
    -> lib/state_machine
    -> HAL / provider boundary
    -> generic Go intrinsic engine
```

Aiki owns states, events, guards, transition meaning, observation boundaries,
and any domain-specific interpretation. Go knows only how to execute an admitted
compact state-machine program over fixed-width slots and typed stores.

No PDP-11, UNIBUS, instruction, register-name, trap, or device-specific helper may
appear in the Go engine.

## Required properties

1. **Differential parity is mandatory.** For the same admitted initial state and
   event stream, reference Aiki and intrinsic realizations must produce the same
   final state and outputs. When observed mode is requested, declared observable
   boundary order must also match.
2. **Fixed-width hot domain only.** The intrinsic transition loop uses fixed-width
   slots and typed-store access. General Aiki values may participate in building
   or inspecting a machine, not in the admitted hot transition loop.
3. **Bounded emission.** Intrinsic output/event publication is bounded and cannot
   grow an unbounded structure or block the transition loop. Overflow behavior is
   explicit and countable.
4. **No domain leakage.** Domain-specific behavior stays in Aiki declarations.
5. **Visible effects preserve order.** FAST fusion may collapse only work between
   declared observation/effect boundaries; it may not reorder visible effects.
6. **Immutable admitted program.** A machine definition is compiled/admitted once
   into a compact intrinsic program; the admitted transition program is immutable
   during execution.
7. **One machine, two realizations.** Reference/STEP execution remains available;
   intrinsic FAST execution is a realization of the same declared machine, not a
   second semantic implementation.

## Initial capability

The first prototype should be intentionally small and neutral: state/event
dispatch, guards sufficient for the prototype, fixed-width slots, typed slot
read/write/add operations, transition target, bounded emit, `step`, `run`, and
inspection of admitted state/slots.

Do not add language syntax in this cut. Prove the capability through `lib/` and
the existing HAL/provider architecture first.

## Gates

### Gate A — neutral correctness

A tiny non-PDP two-state machine has a reference Aiki realization and an
intrinsic realization. Differential tests cover final state, slot values,
outputs, step boundaries, and invalid-program rejection.

### Gate B — neutral speed

The intrinsic prototype must be at least **10x faster** than the equivalent
reference Aiki state-machine loop on the same workload. If it does not meet this
gate, stop; do not integrate KD11-A.

### Gate C — KD11-A admission

Only after Gates A and B pass may the KD11-A FAST path be expressed through the
intrinsic. STEP/observed mode remains the explicit existing Aiki state machine.
The permanent DEC witness remains unchanged and must be rerun.

### Gate D — realtime

Cut 7 remains BLOCKED until the permanent witness reaches:

```text
modeled_DEC_elapsed / host_elapsed >= 1.0
```

Preferred headroom remains >=2.0x.

## Non-goals

- no PDP-specific native emulator;
- no cycle-accurate Go CPU;
- no replacement of Aiki semantic definitions;
- no new syntax before the library/provider mechanism proves itself;
- no weakening of inspectability or differential parity to obtain speed.

## Prototype status — 2026-08-22

The neutral prototype is implemented but **not yet admitted**. Runtime changes now
provide an immutable admitted program and mutable instance through
`state_machine/ffi`, with a pure-Aiki `state_machine/native` reference twin.
The initial admitted hot domain is deliberately narrow: 16-bit numeric state and
event ids, 16-bit slots, equality guards, SET/ADD slot operations, transition
targets, and bounded `[code,value]` emission. The intrinsic loop contains no
general Aiki values after admission.

A permanent neutral gate lives at
`extra/profiling/state-machine-intrinsic-gate.ai`; `make intrinsicgate` rebuilds
Aiki and runs one million repeated events through both realizations, checks final
state/slot parity, and requires >=10x speedup. The ordinary differential test also
checks ordered observed outputs, bounded overflow accounting, guards, wrapping,
and invalid-program rejection.

This development container cannot execute Gate A/B against the new provider:
its installed Go is 1.23.2 while the repository requires Go 1.24, and its module
cache lacks existing external dependencies while network access is disabled.
The existing interpreter independently passes the pure-Aiki reference test.
Do not integrate KD11-A until the rebuilt Go 1.24 tree passes `make validate`
and `make intrinsicgate`.

## Gate A/B result — 2026-08-22

User gate on the rebuilt Go 1.24+ tree passed the permanent neutral witness:

```text
steps      1000000
reference  36486 ms
intrinsic  6 ms
PARITY PASS
speedup    6081x
SPEED PASS >=10x
```

The neutral intrinsic is therefore admitted. Gate C is ACTIVE.

## Gate C/D result — KD11-A production admission

The KD11-A FAST realization remains Aiki-defined and uses the generic intrinsic
only while execution is silent and the admitted subset applies. STEP/observed
execution remains the explicit Aiki state machine. Unsupported input commits
nothing and falls back to the reference Aiki FAST realization.

The short 514-instruction witness passes exact CPU/UNIBUS/core-memory parity.
Profiling also showed the intrinsic transition engine itself is no longer the
limiting cost; remaining overhead is predominantly Aiki wrapper/evaluator work.

The initial 1000-repeat realtime method was rejected because it timed host-side
reset/START/setup/check work while modeling only guest instruction time. The
corrected operational gate uses a single 60,002-instruction guest workload and
the real supervisor execution cadence (5 ms cooperative yield, 8192-instruction
FAST batch). Local analysis-host results are 52–60 ms for 100.5044 ms of modeled
DEC time, approximately 1.68–1.93x historical realtime.

Gate C parity and the local Gate D >=1.0x requirement therefore pass. Final Cut-7
admission remains pending the user's full `make validate` and
`make intrinsiccpugate` on the authoritative tree.

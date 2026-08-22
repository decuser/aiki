# PDP-11/40 Reconstruction — Experiment 005

## Status

ACTIVE — project branch `pdp11-reconstruction-005`; Cut 1 is ACTIVE.

Authoritative baseline:

```text
release: v0.4.0-alpha-39
commit:  bffff5cd80b02ba237a5d77e695a5a62ee1ad0c0
branch:  pdp11-reconstruction-005
path:    experiments/005-pdp11-40/
```

## Purpose

Reconstruct a PDP-11/40 cleanly from the documented hardware contract, then use
independent implementation evidence and UNIX V6 to validate the result.

This is Experiment 005. It is not a continuation of the Experiment 004
implementation.

## Evidence hierarchy

```text
DEC manuals define the machine.
SIMH corroborates.
UNIX V6 validates.
```

DEC documentation is the controlling authority for architectural behavior.
SIMH may be consulted only after a DEC-derived contract exists for the behavior
under examination. It may corroborate or expose a question, but it does not
supply or replace the contract. UNIX V6 is an acceptance workload, not a machine
specification.

## Experiment 004 boundary

Experiment 004 is frozen historical evidence at:

```text
path:   experiments/004-v6-emulator/
branch: archive/pdp11-v6-004
commit: c89bce313fa811b077ff10056e1ac308d5f12383
tag:    v0.4.0-alpha-39-pdp11-004-suspended
```

Hard admission rule for Experiment 005:

- do not import, copy, mechanically adapt, symlink, or share PDP-11-specific
  source from Experiment 004 merely because it already works;
- do not admit an Experiment 004 test merely because it previously passed;
- reading Experiment 004 to identify prior failures, observations, or candidate
  questions is permitted;
- every behavior and every regression test admitted into Experiment 005 must be
  re-derived from the controlling DEC documentation and implemented against the
  new Experiment 005 contract.

The completed proposal `proposals/completed/pdp11-40-v6-lions.md` is historical
Experiment 004 design material. It does not control Experiment 005.

## Governing method

- **Manual first. Component complete. Integration last.**
- **DEC defines. SIMH corroborates. UNIX validates.**
- No component receives a special bypass merely to advance the guest.
- The UNIBUS is modeled semantically rather than electrically: preserve
  programmer-visible architectural behavior; omit wire timing and propagation
  detail unless software can observe it.
- Architectural completeness comes from the hardware contract, not from what V6
  happens to exercise.
- Cuts are serial and evidence-gated. A cut is not `GATED` until its stated
  validation has actually run.
- Durable discoveries, corrections, limitations, and exact restart state belong
  in `docs/session-history.md`.
- Every reconstructed hardware module owns its own directory and is treated as a
  black box with declared **inputs, outputs, state, and probes**. Modules connect
  through named functional ports/signals and do not reach into one another's state.
- Hardware is named by its actual DEC identity in source and contracts (for
  example KY11-D and KD11-A); generic terms such as console and CPU remain useful
  role names, not replacements for component identity.
- Device control behavior is expressed as explicit state machinery where the
  hardware contract is stateful: **current state + input event -> next state +
  outputs/actions**. Transition relations should be mostly pure; mutable wrappers
  apply returned state and emit observation rather than hiding semantics in store
  operations or observer callbacks.
- Observation is orthogonal to functional wiring. Structured observer events and
  measurements may expose behavior but must never alter, authorize, suppress, or
  pace machine semantics.
- The emulator supervisor (`aiki-pdp`) is distinct from reconstructed hardware.
  Device views consume public observation streams through a localhost view broker;
  the KY11-D view may send only declared panel actions back through the supervisor.
  The machine remains single-authority.
- Device views default to a tabbed redraw-in-place workspace with KY11-D selected.
  Any admitted view may be launched alone, as a subset, or detached into its own
  terminal. Detach changes presentation only, never device ownership or semantics.
- Output-only monitors redraw stable instrument panels in place; scrolling trace/log
  output is a separate presentation mode. Slow views consume coalesced latest
  snapshots and may not pace machine execution.

## Planned cuts

```text
Cut 0  archive/suspend Experiment 004                 COMPLETE
Cut 1  machine skeleton + programmer's console       ACTIVE
Cut 2  semantic UNIBUS                               ACTIVE
Cut 3  core memory                                   PLANNED
Cut 4  complete KD11-A processor                     PLANNED
Cut 5  KW11-L                                        PLANNED
Cut 6  KL11                                          PLANNED
Cut 7  KT11-D                                        PLANNED
Cut 8  RK11-D / RK05                                 PLANNED
Cut 9  TM11 / TU10                                   PLANNED
Cut 10 remaining V6-relevant peripherals             PLANNED
Cut 11 UNIX V6 acceptance                            PLANNED
```

No later cut begins until the preceding cut is gated.

## Cut 1 — machine skeleton + programmer's console

### Purpose

Establish the PDP-11/40 machine shell and programmer's-console/operator contract
before implementing the computational machine beneath it.

### Primary authority

DEC, *PDP-11/40,-11/35 (21 inch chassis) System Manual*, especially the KY11-D
Programmer's Console material in Chapter 3.

Cross-check where console behavior touches processor or bus semantics with:

- DEC, *PDP-11/40 Processor Handbook* (1972);
- DEC, *PDP-11 Bus Handbook* (1979);
- DEC, *PDP-11 UNIBUS Design Description* (1979).

Peripheral manuals remain available for their own later cuts. Cut 1 does not
begin RK11, TM11, KL11, or other peripheral implementation.

### Controlling Cut 1 subproposal

The detailed console/control architecture is controlled by
`proposals/active/pdp11-40-ky11-d-console.md`. It corrects the initial flat
console candidate by placing panel state in KY11-D and processor console-control
semantics, including R(ADRSC), in KD11-A.

### Contract before implementation

Cut 1 first produces a written DEC-derived console contract for the permanent
operator surface, including documented semantics of:

```text
HALT / ENABLE-HALT
START
CONTINUE
single STEP
EXAMINE
DEPOSIT
processor/register display
PC and PSW observation
switch register / console switch state
RESET / INIT distinction where applicable
```

Debugger conveniences may later exist but must be visibly distinct from
emulated programmer-console semantics.

### Dependency rule

Cut 1 must not fake memory, UNIBUS, CPU, or device behavior merely to make
console commands appear functional. When a console operation depends on a
component admitted by a later cut, Cut 1 defines the required interface and
records the dependency. Temporary private implementations that will later be
replaced are forbidden.

The machine/control architecture must be clean enough for Cut 2 to place the
semantic UNIBUS beneath the KD11-A UNIBUS port without redesigning KY11-D. The
KY11-D is not modeled as a UNIBUS device or bus master; console EXAM/DEP reach the
bus through processor-owned console control.

### Cut 1 gate

The exact validation will be specified from the DEC-derived contract before
implementation is claimed complete. At minimum, the gate must demonstrate that:

1. the operator surface matches the documented KY11-D semantics admitted to the
   contract;
2. unavailable later-cut operations fail or report dependency honestly rather
   than using hidden substitute behavior;
3. programmer-console controls are distinguishable from emulator/debugger
   conveniences;
4. repository validation appropriate to the touched source has actually run.

Do not mark Cut 1 `GATED` before that evidence exists.

## Cut 2 — semantic UNIBUS

### Purpose and authority

Reconstruct UNIBUS as a first-class semantic machine component before memory or
peripheral implementation. The local black-box contract is
`experiments/005-pdp11-40/experiment/unibus/README.md`. DEC documentation is
authoritative, especially the UNIBUS Design Description / Bus Handbook family
and the 1972 PDP-11/40 Processor Handbook where CPU/bus boundaries matter.

The admitted architecture preserves 18-bit physical addressing, distinct
DATI/DATIP/DATO/DATOB operations, explicit interlocked MSYN/SSYN transitions,
ordered attachments, INIT broadcast, AC LO/DC LO signal state, and explicit
NPR/BR grant/SACK/BBSY arbitration. DATIP creates a same-master DATO/DATOB
follow-up obligation. CPU 16-to-18-bit projection, PSW interrupt eligibility,
core memory, and peripheral behavior remain outside this cut.

State machinery follows the permanent 005 rule:

```text
current state + event -> next state + result/effects
```

Mutable wrappers apply returned state and emit neutral observation only. UNIBUS
is an admitted device view in the shared tabbed/detached workspace.

### Current Cut 2 evidence

Focused synthetic certification is 79/79 PASS with the supplied
`v0.4.0-alpha-39-dirty` Aiki executable. Combined 005 tests are 139/139 PASS.
The experiment runner also passes the visible console acceptance. EXAM/DEP remain
blocked at the not-yet-admitted KD11-A UNIBUS integration boundary; the presence
of a Cut 2 bus does not bypass processor ownership.

Cut 2 is `ACTIVE`, not `GATED`, until repository-level validation and proposal /
history reconciliation are complete. No Cut 3 work is admitted.

## Restart state

The controlling Cut 1 architecture is
`proposals/active/pdp11-40-ky11-d-console.md`; the DEC evidence contract is
`experiments/005-pdp11-40/contract/ky11-d-console.md`.

The corrected Cut 1 implementation now has separate device-owned `ky11_d/` and
`kd11_a/` black boxes, a visible KY11-D frontend, neutral structured observation,
and an emulator-owned view broker. `aiki-pdp` is the supervisor/debugger surface;
a tabbed device workspace defaults to KY11-D and can select or detach device views.
R(ADRSC), manual sequencing, START/CONT semantics, and future bus requests are
processor-owned. No Experiment 004 PDP-specific source or tests were admitted.

Focused evidence with the supplied current `v0.4.0-alpha-39` binary is green:
KY11-D 16/16, KD11-A control 26/26, integration 18/18; Aiki formatter/linter,
treecheck, scripted terminal acceptance, and a live PTY supervisor/workspace smoke
pass. The smoke demonstrates KY11-D command round-trip through the single machine
authority, tab selection to KD11-A, detached KD11-A rendering, supervisor `status`,
`^T`, and command-history recall.

Cut 1 remains `ACTIVE`, not `GATED`, because the full repository gate cannot run
in the analysis environment: `go.mod` requires Go 1.24 while the available host
toolchain is Go 1.23.2. Exact next action is to run `make validate` with Go
1.24+, review the visible console behavior, and only then decide whether Cut 1
earns `GATED`. Cut 2 is now ACTIVE under explicit user direction; Cut 1 remains formally ACTIVE pending the full repository gate.

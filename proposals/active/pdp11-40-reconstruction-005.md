# PDP-11/40 Reconstruction — Experiment 005

## Status

ACTIVE — the reconstruction is now controlled by three architectural gates rather
than by an ever-growing global cut number. Earlier Cuts 1–13 remain useful
historical implementation evidence, but they no longer define current project
status.

```text
Gate 1  KD11-A completion          CLOSED
  Cut 9D documentation reconciliation  GATED
Gate 2  V6 preparation             ACTIVE — P3 profiling GATED; UNIBUS optimized-realization Cuts 0-6 GATED
Gate 3  V6 bring-up                PLANNED
```

The Gate-2 UNIBUS optimized-realization tranche is complete and GATED through
Cut 6; see `proposals/active/pdp11-unibus-optimized-realization.md`. CPU/core,
TM11 NPR, and RK11 NPR use the canonical registered fixed-width realization.
The current performance tranche first removes machine-specific host-native names
from the language/runtime boundary without slowing the accelerated realization,
then returns to measured optimization toward the approximately 10x end-to-end
target.

The current gated machine baseline includes the reconstructed semantic UNIBUS,
configurable core, KY11-D, power, KW11-L, KL11, KT11-D, RK11/RK05, TM11/TU10,
PC11, LP11, VT52, workspace/media endpoints, and the gated left-to-right semantic
audit. The real TUHS V6 tape has again been read through TM11/TU10 into low core
with the expected first words.

Gate 1 is CLOSED through gated Cut 9D. The DEC-derived semantic conformance pass
corrected and certified the earlier CMP operand-order question, processor-control/
exceptional sequencing, option ownership, the admitted compact managed execution
surfaces, and final operator/documentation reconciliation.

The operator/debugger surface remains observational/control tooling around the
same KD11-A authority; no V6-specific execution bypass is admitted.

Authoritative lineage at the start of the continuation:

```text
release: v0.4.0-alpha-39-6-g8a1b370
commit:  8a1b370
branch:  master -> pdp11-reconstruction-005-cont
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
- The canonical emulator supervisor (`emulator.ai`) is distinct from reconstructed hardware.
  Device views consume public observation streams through a localhost view broker;
  the KY11-D view may send only declared panel actions back through the supervisor.
  The machine remains single-authority.
- Device views default to a tabbed redraw-in-place workspace with KY11-D selected.
  Any admitted view may be launched alone, as a subset, or detached into its own
  terminal. Detach changes presentation only, never device ownership or semantics.
- Output-only monitors redraw stable instrument panels in place; scrolling trace/log
  output is a separate presentation mode. Slow views consume coalesced latest
  snapshots and may not pace machine execution.

## Controlling gate plan

The gate plan is the current project contract. Cuts inside a gate are bounded
implementation or analysis steps; they do not become new project-level milestone
numbers. A gate is complete only when its acceptance conditions are satisfied by
evidence and the authoritative repository gate has run.

### Gate 1 — KD11-A completion

**Purpose:** finish and certify the PDP-11/40 processor before using UNIX as a
CPU diagnostic.

Gate 1 acceptance requires:

- every admitted KD11-A instruction and addressing mode implemented and tested
  against the controlling DEC processor documentation;
- `CMP src,dst` and every other instruction verified for operand ordering, result
  formation, and NZVC behavior;
- addressing modes 0–7 verified wherever architecturally applicable, including
  byte/word and deferred/autoincrement/autodecrement/indexed behavior;
- branches, stack-limit behavior, traps, reserved instructions, WAIT/RESET,
  interrupt entry/return, trace, PSW effects, and power-related processor inputs
  verified to the admitted 11/40 contract;
- diagnostics that exercise every admitted instruction family and the relevant
  edge conditions rather than merely proving V6 can pass through them; and
- the authoritative current-tree `make validate` gate passes after the processor
  acceptance evidence is complete.

Gate criterion: **the KD11-A can be treated as a working processor with no known
instruction-semantic caveat.**

#### Gate 1 / Cut 0 — KD11-A architecture contract

Status: `GATED`.

Cut 0 is architecture discussion and contract reconciliation before changing CPU
semantics. It exists to prevent the conformance work from collapsing the boundary
between the reconstructed processor and debugger/tooling conveniences.

The permanent CPU architecture is:

```text
architectural inputs
    -> KD11-A state machine
       bits / bytes / words / addresses / registers / PSW / bus cycles
    -> architectural state + bus/trap/interrupt effects

observer/debugger tooling
    <- architectural words/state
    -> mnemonics, disassembly, traces, human-readable diagnostics
```

Rules established by Cut 0:

1. **The KD11-A state machine does not execute mnemonics.** Instruction semantics
   are defined by architectural bit patterns and fixed-width machine values.
   Mnemonic names are labels used by documentation, tests, and observers.
2. **Disassembly is observational.** `examine -m`, traces, and diagnostic renderers
   decode words for people but cannot become an execution authority or alter CPU,
   MMU, UNIBUS, memory, or device state.
3. **One execution authority.** Console START/CONTINUE, debugger step/run,
   diagnostics, and V6 all exercise the same KD11-A state machine and semantic
   UNIBUS path. There is no diagnostic CPU or mnemonic fast path.
4. **Architectural domains stay explicit.** Processor code operates on the
   PDP-11/40's bits, bytes, words, octal addresses, registers, PSW fields, vectors,
   and bus operations. Host-language representation is an implementation detail.
5. **DEC defines conformance.** Instruction tests are derived from DEC semantics.
   V6 and other software are acceptance workloads and may expose defects, but they
   do not define instruction behavior.
6. **Optional hardware remains a boundary.** KD11-A completion covers the admitted
   base processor. Processor options such as KE11-E are admitted only where the
   machine configuration includes them and are not silently folded into basic
   decode semantics.
7. **Diagnostics must be independent evidence.** Tests should assert architectural
   words/registers/PSW/bus effects directly. Human-readable mnemonic output may
   accompany them but is never the thing that makes an instruction correct.

Cut 0 exit: the processor ownership/boundary above is accepted in the working
proposal, the current KD11-A implementation is inventoried against it, and Gate 1
can proceed to bounded DEC-derived conformance cuts beginning with the known CMP
question.

### Gate 2 — V6 preparation

**Purpose:** prove that the gated CPU and surrounding machine can perform the full
mechanical preparation path required by V6 before calling any remaining failure a
UNIX bring-up problem.

Gate 2 acceptance requires at least:

- the real V6 tape attaches, reads, advances, and supplies executable code through
  TM11/TU10 -> NPR -> UNIBUS -> core correctly;
- tape-loaded code executes correctly on the Gate-1 processor;
- the preparation/install path writes the expected data to RK05 media and those
  writes can be independently inspected;
- TM11/TU10 admits units 0–7 with independent attachment, position, selection,
  invalid-unit behavior, and status;
- RK11/RK05 admits drives 0–7 with independent media, selection, attach/detach,
  invalid-drive behavior, and controller-visible state;
- the required KL11, KW11-L, KT11-D, memory, power, and console configuration is
  coherent for the V6 target machine; and
- operator/debugger tooling can observe the preparation path without becoming a
  second execution or I/O authority.

Gate criterion: **the reconstructed machine can reliably feed, execute, and
materialize the V6 preparation path, including writing the RK media needed for
boot.**

#### Gate 2 / original Cut 0 — preparation architecture and evidence inventory

Status: `SUPERSEDED` as the controlling sequence by Revised Gate-2 Cut 4. The inventory findings remain historical evidence. No machine behavior was changed by original Cut 0.

Cut 0 establishes the Gate-2 evidence order before installation work begins. The
controlling V6 preparation sequence is the real guest-visible controller/media path, not a guest-specific
shortcut:

```text
raw V6 distribution tape
  -> TU10 media/position
  -> TM11 command + NPR
  -> semantic UNIBUS
  -> core
  -> Gate-1 KD11-A executes standalone code
  -> standalone TM/RK program commands
  -> RK11 NPR
  -> RK05 host-backed pack bytes
  -> independent post-write inspection
```

Inventory findings:

1. The retained real-tape witness already proves one 512-byte record reaches low
   core through TM11/TU10 -> NPR -> UNIBUS and advances tape position by one. It
   does not prove the subsequent standalone `=` environment or RK installation.
2. TM11 allocates eight independent TU10 slots and RK11 allocates eight independent
   RK05 drive records, matching the DEC 0-7 topology. Existing retained tests are
   nevertheless overwhelmingly unit-0-only, so multi-unit independence is not yet
   Gate-2 evidence.
3. RK11 WRITE already transfers guest memory through the DMA callback and persists
   complete sectors to the attached RK05 image. Existing tests prove WRITE then READ
   through the controller, but Gate 2 still requires independent host/media inspection
   of guest-produced bytes and the real V6 preparation write sequence.
4. A concrete lifecycle defect exists at machine integration: detaching one RK or TM
   unit currently cancels controller-wide scheduled work; TM detach also cancels the
   controller requests globally. This can disturb an operation on another unit and can
   leave a selected/active controller without its completion event. Unit-local detach
   semantics must be corrected and certified before claiming 0-7 independence.
5. `config/v6.ini` already admits the required 32K PDP-11/40, KW11-L, KL11, KT11-D,
   RK11, TM11, PC11, LP11, and VT52 composition. Gate 2 will verify this composition
   as preparation infrastructure; it will not use V6-specific bypasses to make it work.

The original serial plan is superseded by the Revised Gate-2 sequence recorded in `experiments/005-pdp11-40/experiment/GATE2_ARCHITECTURE_RECONCILIATION.md`. The correction is architectural: DEC manuals define guest-visible semantics, but Experiment 005 does not need to reproduce historical TM/RK mechanical elapsed time or physical UNIBUS timing merely for realism.

The revised order is:

- **Cut 4 — architecture reconciliation (documentation only).** Record host-speed TM/RK/UNIBUS/memory, scheduler-as-ordering rather than historical physics, canonical `emulator.ai`, and obsolete timing/horizon machinery. User acceptance gates this cut; no `make validate`.
- **Cut 5 — obsolete execution-path cleanup.** **IMPLEMENTATION COMPLETE; USER GATE PENDING.** Removed Experiment-005 `aiki-pdp.ai` / `aiki-pdp.sh` after preserving their useful low-level `console`, `bus`, and `cpu` debugger wiring in canonical `emulator.ai`; one top-level command authority now drives minimum-unambiguous-prefix dispatch and Tab completion.
- **Cut 6 — host-speed TM11/TU10.** **IMPLEMENTATION COMPLETE; USER GATE/WITNESS PENDING.** Physical transfer/IRG/rewind/settle elapsed-time calculations are removed. TM command acceptance remains observable; completion, NPR/media work, rewind, and settle use zero-time scheduler ordering. Assistant real-V6 first-record evidence loads low core `000407 000654` without virtual-time delay. Standalone `=` and `tmrk` tape-record-100 -> RK-block-0 remain user acceptance witnesses.
- **Cut 7 — host-speed RK11/RK05.** **GATED.** Removed simulated seek/rotation/per-word transfer pacing. RK command acceptance remains inspectably ACTIVE; the existing completion boundary is due at current machine time and performs the same media/NPR/error/interrupt/topology semantics. User authoritative `make validate` passed.
- **Cut 8 — remove obsolete scheduler/poll compensation.** **GATED.** Removed poll-specific KD11-A/UNIBUS/TM11 acceleration and simplified CPU/scheduler coordination to one generic instruction/event boundary needed by genuinely future events such as KW11-L. CPU FAST recognizes no polling pattern or device; when a future event exists it stops only on modeled guest-time/instruction boundaries.
- **Cut 9 — host execution lifecycle / CPU-use investigation.** **GATED.** Source tracing and a live current-binary `/proc` probe show one PDP-11 execution path in the main emulator select loop; `run`/`continue` do not spawn CPU workers, `^E` suspends pumping, and repeated cycles do not accumulate execution workers. Multiple hot htop rows are Go runtime TIDs (plus separately launched view/terminal processes when present). Removed the unnecessary 1 ms running-host wait; bounded CPU pumps now use a zero-delay cooperative host yield.
- **Cut 10 — operator regression restoration.** **IMPLEMENTATION COMPLETE; USER GATE PENDING.** Restored Left/Right workspace navigation alongside Tab/Shift-Tab, generalized in-place monitor patch rendering to remove full-screen flicker from fast-changing non-KY11 views, restored read-only `examine -m` static disassembly and concise running `^T`, and removed the autoview-client dependency from init/prompt startup. Existing minimum-unambiguous-prefix resolution and Tab completion remain authoritative and unchanged.

### Gate 3 — V6 bring-up

**Purpose:** boot and operate Research UNIX V6 on the reconstructed machine.

Gate 3 acceptance requires:

- the V6 tape boot proceeds through its expected stages on the gated hardware;
- expected console interaction appears through KL11/VT52;
- the prepared RK media is usable and V6 boots from RK;
- clock/interrupt behavior is sufficient for the live system;
- basic UNIX command/program execution works; and
- observed UNIX device behavior remains consistent with the reconstructed hardware
  contracts rather than being enabled by guest-specific bypasses.

Gate criterion: **Research UNIX V6 is genuinely running on the reconstructed
PDP-11/40.**

## Historical reconstruction cuts

The following cut record explains how the current machine was assembled. It is
retained as engineering history and component evidence, but the three gates above
now control current status and next action.

```text
Cut 0  archive/suspend Experiment 004                 COMPLETE
Cut 1  machine skeleton + programmer's console       GATED
Cut 2  semantic UNIBUS                               GATED
Cut 3  core memory                                   GATED
Cut 4  initial KD11-A processor reconstruction       GATED
Cut 5  power system + foreground-view activity       GATED
Cut 6  device-instrument UI cleanup                  GATED
Cut 7  PDP-11/40 virtual-time foundation             GATED
Cut 8  KW11-L                                        GATED
Cut 9  KL11                                          GATED
Cut 10 KT11-D                                        GATED
UX      workspace navigation / ownership             GATED
Cut 11 RK11-D / RK05                                 GATED
Cut 12 TM11 / TU10                                   GATED
Cut 13 PC11 + LP11                                   GATED
```

The old planned `Cut 14 KE11-E EIS` and `Cut 15 UNIX V6 acceptance` labels are
superseded by the gate plan. Any KE11-E work required by the admitted machine is
handled explicitly within the appropriate Gate-1 processor-option scope; V6 work
is split between Gate 2 preparation and Gate 3 bring-up.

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
`proposals/completed/pdp11-40-ky11-d-console.md`. It corrects the initial flat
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

Focused synthetic certification is 87/87 PASS with the supplied
`v0.4.0-alpha-39-dirty` Aiki executable, including executable transaction/fabric/arbitration invariants. Combined 005 evidence is reconciled again during Cut 3.
The experiment runner also passes the visible console acceptance. EXAM/DEP remain
blocked at the not-yet-admitted KD11-A UNIBUS integration boundary; the presence
of a Cut 2 bus does not bypass processor ownership.

Cut 2 remains `ACTIVE`, not `GATED`, because the full repository gate is still blocked by the host Go toolchain. Under explicit user direction, Cut 3 is admitted after Cut 2 focused/Aiki-side evidence completed.

## Cut 3 — core memory

### Purpose and authority

Add the first real UNIBUS slave as a state-driven black box: a contiguous
32K-word PDP-11/40 magnetic-core memory subsystem. DEC system/processor/peripheral
manuals define the contract; the local handbook is
`experiments/005-pdp11-40/experiment/core_memory/README.md`.

The configured capacity is a deliberate 8K-word multiple rather than a SIMH-style
maximum-memory default:

```text
32K words = 65,536 bytes = physical 000000-177777 octal
```

KT11-D translation/protection remains Cut 10. Core memory receives physical
addresses only.

### Architecture

The large backing store remains wrapper-owned, while all semantic mutation is
decided by a pure transition relation:

```text
control state + bus event + addressed current word
    -> next control state + slave response + explicit storage effects
```

The wrapper applies returned `@write_word` effects, stores returned control state,
and emits structured observation. DATI/DATIP/DATO/DATOB semantics, DATIP pause,
byte-lane behavior, configuration bounds, and observer neutrality are explicit
invariants.

Cut 3 also extends UNIBUS with wrapper-owned functional attachment ports while
leaving pure fabric metadata/order/decode authoritative. The first port is
`:core_memory` at `000000-177777`. A selected port produces a slave response; an
unmatched address remains `waiting_ssyn` until the initiating master supplies a
timeout.

Memory is admitted as a `[memory]` tab/detached monitor. A modern supervisor
`bus` diagnostic command may exercise admitted UNIBUS/memory behavior before Cut
4; it is explicitly not KD11-A execution and does not wire KY11-D EXAM/DEP
through a bypass.

### Handbook and invariant policy

Cut 3 establishes `experiment/HANDBOOK.md` as the experiment-wide handbook and
invariant policy. Every hardware directory's `README.md` is its local handbook,
and executable `invariants.ai` is required where a useful local predicate can be
expressed. Handbooks are written/updated as part of the component cut, not after
the implementation.

### Cut 3 evidence

Focused core-memory certification passes 66/66. Existing suites remain green:
KY11-D 16/16, KD11-A control 26/26, console integration 18/18, and UNIBUS
87/87. The focused Cut 1-3 runner therefore covers 213 assertions and its visible
KY11-D acceptance passes. Repository-wide `aiki test ./...` passes 1497/1497;
`aiki fmt -n ./...`, `aiki lint ./...`, `aiki treecheck`, `git diff --check`, and
`make historycheck` pass.

A live PTY supervisor smoke proves the diagnostic bus path with DATO -> DATI ->
DATOB -> DATI and DATIP -> DATO against the attached memory. The workspace
exposes both `[unibus]` and `[memory]`; UNIBUS reports one attachment and memory
reports its 32K-word physical range and moving cycle counters.

`GOTOOLCHAIN=local make validate` still stops at the build step because this host
has Go 1.23.2 while `go.mod` requires Go 1.24. Cut 3 is therefore `ACTIVE`, not
`GATED`, pending the user's full repository gate.

## Cut 4 — complete KD11-A processor

### Cut 4 evidence

Cut 4 integrates the Cut-1 processor console-control state with a real executing
KD11-A. The processor owns R0-R7, IR, PSW, fetch/decode/execute, the basic
instruction set, fixed 000400 stack-limit behavior, processor traps, vectored
BR4-BR7 interrupt acceptance, trace/WAIT/RTI/RTT behavior, RESET/INIT, and the
processor-side power-fail/restart input at vector 000024. Instruction, operand,
trap-stack, and vector traffic crosses the semantic UNIBUS; live START execution
and debugger state/instruction stepping use the same state machine.

The opcode audit keeps absent KE11-E/KE11-F/KT11-D-dependent instruction spaces
explicitly optional and reserved in the basic CPU. Register-mode JMP/JSR are
certified as illegal/reserved-instruction traps through vector 000010. Local
`kd11_a/invariants.ai` checks processor state and opcode-ownership boundaries.

Focused Cut 4 Aiki suites are green, as are the pre-existing KD11-A console
control and console-integration suites. The fixed 514-instruction performance
witness improved from roughly 4.1 s profiled to roughly 1.2 s profiled without
bypassing CPU or UNIBUS state transitions. Full repository gating still requires
the repository's Go 1.24+ toolchain; this host provides Go 1.23.2, so Cut 4
remains ACTIVE rather than GATED.

## Cut 5 — power system + foreground-view activity

Cut 5 admits the PDP-11/40 cabinet power path as a first-class black box and
removes hidden-tab presentation work from the normal machine hot path. The power
component represents the 861 Power Controller / H742 Power Supply semantics that
are architecturally visible to the reconstructed system. DEC specifies that AC
LO is asserted before DC LO on power-down, while DC LO clears before AC LO on
power-up. AC LO initiates the KD11-A power-fail/power-up sequence; DC LO also
participates in INIT and memory/peripheral power behavior. Analog regulator/RC
timing is not simulated. The visible ordering is an explicit steppable state
machine.

The front-panel POWER switch remains `OFF / POWER / LOCK`. POWER and LOCK both
provide electrical power; LOCK disables the programmer-console control switches
while preserving the Switch Register. The machine wiring is now:

```text
KY11-D POWER switch -> 861/H742 -> UNIBUS AC LO/DC LO/INIT -> KD11-A power input
```

The admitted `[power]` view exposes switch position, semantic power phase, logic
power, AC LO, DC LO, and transition count. A `power-step` console diagnostic
advances one visible H742 sequencing transition without inventing a host-time
clock.

Cut 5 also makes view activity explicit. A tabbed workspace may subscribe to
many device names but declares exactly one foreground view; only that view is
rendered/published. Detached monitors are independent one-view active clients.
Background tabs therefore perform no polling, formatting, redraw, or independent
renderer work. Snapshot views inspect current public state directly, so the
normal supervisor starts with raw observer-event recording disabled; explicit
dtrace capture can enable it later.

Focused Cut 5 evidence is green: power state-machine 27/27, machine power
integration 27/27, and foreground-view activity 9/9. Repository-wide Aiki tests
pass 1782/1782; `aiki fmt -n ./...`, `aiki lint ./...`, `aiki treecheck`,
`git diff --check`, and `make historycheck` pass. Full `make validate` remains
environment-blocked because `go.mod` requires Go 1.24 while this host has Go
1.23.2. Cut 5 therefore remains ACTIVE pending the user's full repository gate.

## Gate reconciliation through Cut 5

The user subsequently ran the full repository gate with the required toolchain and
reported it passing. Cuts 1 through 5 are therefore GATED. Earlier notes below
that record this host's Go 1.23.2 gate limitation are historical evidence of the
development environment, not the current cut status.

## Cut 6 — device-instrument UI cleanup

Cut 6 changes presentation only. It does not change KD11-A, UNIBUS, core-memory,
or power-system semantics. The view contract is physical-role driven:

- KY11-D remains the only current hardware view with an operator prompt.
- KD11-A is a raw-octal processor instrument: registers, PSW lamps, pending BR,
  trap/power state, and compact console-control status. It does not disassemble
  instructions in the normal view.
- UNIBUS presents the actual 18-bit address and 16-bit data fields as octal-grouped
  lamps, plus real MSYN/SSYN, INIT, AC LO, DC LO, transaction, and arbitration state.
- Core memory remains a quiet status instrument: physical range, DATIP pause, last
  cycle/address/data, and octal counters.
- 861/H742 power presents OFF/ON/LOCK as the same three-position selector vocabulary
  as KY11-D, plus real logic-power, AC LO, and DC LO lamps.

All views fit the fixed 80x24 workspace budget. Non-KY11-D views remain observation
only and acquire no fictional device command language. Foreground/detached activity
rules from Cut 5 are unchanged.

## Restart state

The controlling Cut 1 architecture is
`proposals/completed/pdp11-40-ky11-d-console.md`; the DEC evidence contract is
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


## Cut 7 — PDP-11/40 virtual-time foundation

### Purpose and authority

Establish one DEC-derived machine-time model before admitting the KW11-L line
clock. DEC, *PDP-11/40 Processor Handbook* Appendix C controls base KD11-A
instruction timing. The model uses integer nanoseconds and retains published
memory-cycle counts so later hardware timing effects can compose without
changing instruction semantics.

Execution policy is deliberately separate from machine time:

```text
FAST      run as quickly as the Aiki realization permits while virtual time advances
REALTIME  use the same virtual time and throttle only when guest time gets ahead
STEP      explicit architectural/state/bus stepping; no autonomous run
```

No per-clock-tick CPU implementation is admitted. Existing architectural
transition and UNIBUS boundaries remain the only stepping semantics.

### Realtime performance gate

A representative workload must sustain at least historical PDP-11/40 speed:

```text
realtime_factor = modeled_DEC_elapsed / host_elapsed
required >= 1.0
preferred >= 2.0
```

The original 514-instruction witness remains the semantic parity anchor:

```text
MOV #000400,R0
loop: INC R1
      SOB R0,loop
      HALT
```

Appendix C yields 862,000 ns nominal PDP-11/40 time for those exact branch
outcomes. Early Cut-7 measurements correctly exposed severe interpreter
composition cost, but the first intrinsic CPU gate then made a measurement
mistake: it repeated the short guest program 1000 times and charged Aiki-side
register reset, START, candidate setup/binding, and result-check overhead inside
the timed region while modeling only guest instruction time. That result is
retained as evidence of wrapper cost, not as PDP sustained-throughput evidence.

The corrected operational witness lengthens the guest program itself:

```text
MOV #072460,R0      ; 30000 decimal iterations
loop: INC R1
      SOB R0,loop
      HALT
```

It executes 60,002 guest instructions and represents 100,504,400 ns of nominal
DEC 11/40 time. Setup/deposit/START occur before timing. Production
`processor.run()` is exercised at the actual cooperative supervisor cadence. The admitted bounded batch is 030000 instructions (12288 decimal). The earlier
5 ms inter-batch sleep was later removed during the machine-time reconciliation:
native mode now yields cooperatively without imposing a pacing delay, while
explicit pacing remains a separate runtime policy.

On the user's authoritative host the 60,002-instruction witness completed in
30–35 ms across twenty consecutive runs, with 20/20 `HEADROOM PASS >=2x`, while
FAST equivalence remained 20/20 and DEC timing 21/21. Median host time was about
33 ms for 100.5044 ms modeled PDP time (~3.05x realtime). The generic
state-machine intrinsic remains the silent FAST realization with exact fallback
to the reference Aiki path for unsupported input. Cut 7 is GATED.

The detailed local timing contract and executable witness live under
`experiments/005-pdp11-40/experiment/timing/`.
## Timing architecture reconciliation before Cut 9

KW11-L exposed a missing machine boundary after its Cut-8 repository gate: a
correct line-clock register model and instrument view are insufficient unless
ordinary CPU execution drives the clock. Experiment 005 therefore adopts a
machine-owned virtual timeline and scheduled-event horizon before KL11 timing is
admitted. The architecture follows the established SIMH/QEMU separation: device
events are scheduled in guest time; CPU FAST is bounded by both its instruction
quantum and the next event horizon; host pacing is separate.

KD11-A remains the timing authority. STEP and FAST must agree on modeled guest
time as well as architectural state. The generic state-machine intrinsic remains
domain-neutral; PDP-11 instruction timing remains Aiki-declared. KW11-L is the
first scheduler client. Focused local evidence now shows ordinary machine RUN
advancing the 60,002-instruction witness to 100,504,400 ns and firing six 60-Hz
line pulses, while the existing intrinsic gate remains above 2x on the analysis
host. The user subsequently ran `make validate`; the reconciliation is GATED. Normal
CPU RUN now drives scheduled devices on machine virtual time, and native
supervisor execution has no fixed 5 ms pacing sleep.


## Cut 9 — KL11

Cut 9 reconstructs the DEC KL11 console Teletype control as a first-class timed
UNIBUS device. The controlling authority is DEC-11-HR4C-D. Standard registers
are TKS 777560, TKB 777562, TPS 777564, and TPB 777566; receiver/transmitter
vectors are 000060/000064 at BR4, with receiver precedence for simultaneous
requests.

KL11 uses the machine virtual-time scheduler established by the preceding timing
gate. Host receive schedules the receiver DONE point in guest time; TPB load
clears READY and schedules the transmitter READY/completion point. No host sleep
implements peripheral latency. INIT is delivered through UNIBUS. The device owns
an instrument tab and a diagnostic host-injection surface; observation does not
pace or mutate hardware.

The permanent guest witness deposits DEC's polling shape (TSTB TKS/BPL, MOVB
TKB, TSTB TPS/BPL, MOVB to TPB) and demonstrates the byte traversing real KD11-A
execution, I/O-page projection, UNIBUS, KL11, scheduled completion, and host
output. Live integration exposed and fixed an Aiki left-to-right grouping defect
in KL11 byte-lane selection; the CPU/UNIBUS regression now guards it. Cut 9 implementation/operator evidence is complete in the carried-forward tree; the current integrated repository gate will reconcile its status with Cuts 10–11.


## Cut 10 — KT11-D

Cut 10 admits DEC KT11-D as a processor-internal memory-management option, not
as a UNIBUS peripheral. KD11-A virtual references cross a managed processor bus
port which either preserves the bare 11/40 projection or applies Kernel/User
PAR/PDR relocation and protection before physical UNIBUS access. DMA remains
physical and bypasses KT11-D.

The cut includes SR0/SR1/SR2, Kernel/User APR banks, separate KSP/USP, abort
vector 000250, page-length/access protection, PDR W behavior, SR0/SR2 freeze,
MFPI/MFPD/MTPI/MTPD, relevant User privilege restrictions, and the documented
KT11-D memory-reference timing surcharge. SR0 maintenance/destination mode is
explicit: with normal enable clear, only the final destination memory reference
is relocated/protected; source, fetch, extension, and deferred-pointer references
bypass management.

The `kt11-d` instrument exposes SR0/SR2, fault lamps, last VA->PA, stacks, and
all Kernel/User PAR/PDR pairs. `demo kt-map` proves guest programming and page-7
I/O relocation through KL11; `demo kt-fault` proves a nonresident abort and
frozen recovery evidence. Cut 10 implementation/operator evidence is complete in the carried-forward tree; the current integrated repository gate will reconcile its status with Cuts 9–11.


## Workspace UX reconciliation before Cut 11

Before admitting additional device tabs, the observer shell is compacted and its
ownership semantics are made explicit. The redundant workspace title is removed;
tabs render as compact `[name]` labels and wrap into a second row as needed;
display-only instruments receive all remaining terminal rows rather than a fixed
19-line body. Tab and Shift-Tab traverse forward/backward. Detach is a move: a
view is presented either in the workspace or one detached viewer, never both.
Detached `^O` reattaches the view; closing a detached viewer also reattaches so
no admitted device becomes presentation-orphaned. Instrument cursors remain
hidden except where an input prompt genuinely owns one.

## Cut 11 — RK11-D / RK05

Cut 11 reconstructs the RK11-D/RK05 mass-storage path as a timed UNIBUS device.
The DEC register block is RKDS 777400, RKER 777402, RKCS 777404, RKWC 777406,
RKBA 777410, RKDA 777412, RKMR 777414, and RKDB 777416; completion interrupts
use BR5/vector 000220 and data transfer uses NPR. The controller forms 18-bit
physical UNIBUS DMA addresses directly from RKBA+MEX and therefore bypasses
KT11-D. Installed core remains a machine configuration, independent of DMA
address capability. DEC specifies RKBA/MEX rollover, two's-complement RKWC,
INH, the normal transfer/check functions, and controller-visible NXM/WLO/OVR/
NXD/NXC/NXS/WCE error state.

The admitted implementation provides real READ/WRITE NPR transfer, WRITE CHECK
memory-vs-disk comparison, READ CHECK traversal, SEEK/DRIVE RESET/WRITE LOCK
state effects, event-scheduled mechanical/transfer latency, BR5 completion, and
18-bit MEX behavior across configurable memory fixtures. DMA above installed
core produces guest-visible NXM rather than changing the machine configuration.
The raw logical-sector image does not separately encode magnetic headers/checksum
fields, so full FORMAT header behavior, independent injected CSE state, RKMR
diagnostic transitions, and overlapping multi-drive hardware-poll seeks remain
explicitly deferred rather than silently approximated.

The operator witness loads a real PDP-11 program that writes RKWC/RKBA/RKDA/RKCS
and HALTs. RK05 completion continues on machine virtual time, RK11 wins NPR, and
sector data lands in physical core while KD11-A remains halted. The `[rk11]`
instrument exposes registers, operation/error lamps, selected geometry, media
state, and cumulative transfer counts. Cut 11 is GATED. Its focused/operator evidence was subsequently covered by later authoritative full-repository `make validate` passes on the integrated tree.


## Cut 12 — TM11 / TU10

Cut 12 reconstructs the TM11 DECmagtape controller and TU10 transport as a
timed UNIBUS mass-storage subsystem. The local DEC-derived component contract is
`experiments/005-pdp11-40/experiment/tm11/README.md`.

The controller occupies MTS 772520, MTC 772522, MTBRC 772524, MTCMA 772526,
MTD 772530, and MTRD 772532; completion interrupts use BR5/vector 000224 and
data transfer uses NPR. MTC supplies two extended bus-address bits, so DMA is an
18-bit physical UNIBUS operation and bypasses KT11-D exactly as RK11 DMA does.

TM11 and TU10 remain distinct black boxes. TM11 owns controller registers,
command sequencing, NPR/BR requests, byte-count/address progression, and
controller-visible error state. Each TU10 owns attachment/media, unit selection,
write lock, BOT/EOT position, motion direction, rewind/settle state, and record
position. The machine scheduler owns all guest-time motion/completion events; no
host sleeping or guest-specific shortcut is admitted.

The first implementation tranche is constrained to the documented 9-track path
needed by the V6 distribution while retaining the documented register/function
surface. READ, WRITE, WRITE EOF, SPACE FORWARD, SPACE REVERSE, REWIND, and
WRITE-WITH-EXTENDED-IRG require real state transitions. OFF-LINE is represented
where it is architecturally observable. Seven-channel/core-dump semantics and
physical signal-level parity/CRC fault injection are not to be invented merely
to satisfy tests; any behavior not reconstructable from the admitted media model
must be an explicit deferral.

Cut 12 is GATED. The admitted implementation has canonical ordered record/tape-mark media plus TU10; the pure six-register TM11 controller; controller/TU10 composition; and machine integration through the existing semantic UNIBUS, physical NPR path, BR5/vector 000224 arbitration, and Cut-7 virtual-time scheduler. Host attachment uses the TUHS raw fixed-record representation directly: the V6 artifact is 12,100 consecutive 512-byte records, with its known terminal tape mark synthesized by the media adapter. OpenSIMH `.tap`/`enblock` framing is explicitly outside the Experiment-005 media contract. Timing is grounded in DEC 9-track transport specifications (36,000 chars/s, 0.50-inch IRG at 45 in/s, three-minute typical rewind), with unobservable electrical detail collapsed. The permanent `[tm11]` instrument and supervisor path are present. Operator acceptance used the actual TUHS raw `v6.tape`: the documented six-word guest bootstrap at 100000 reached 100012, read one 512-byte record through scheduler -> NPR -> UNIBUS -> core, advanced MTCMA to 001000 and tape position to 000001, and completed with no TM11 error. The user then reported the authoritative current-tree `make validate` PASS.

## Cut 13 — PC11 / LP11

Cut 13 is the last ordinary-peripheral reconstruction cut required by the Lions/V6 laboratory configuration. The V6 rebuild procedure configures `rk`, `tm`, `pc`, and `lp`; KL11 is included automatically. RK11, TM11, and KL11 are already admitted, leaving exactly PC11 and LP11 before the processor-option and UNIX acceptance cuts.

Cut 13 is intentionally split into two serial subcuts rather than implemented as one broad peripheral tranche:

```text
Cut 13A  PC11 paper-tape reader/punch    ACTIVE
Cut 13B  LP11 line printer               PLANNED
```

### Cut 13A — PC11

Primary authority is the 1973 DEC PC11/PR11 programming material and the 1973 *PDP-11 Peripherals Handbook*. V6 `pc.c` is acceptance evidence, not the hardware specification. The admitted controller interface is:

```text
PRS  777550   reader status
PRB  777552   reader buffer
PPS  777554   punch status
PPB  777556   punch buffer
reader vector 000070
punch vector  000074
priority BR4; reader precedes punch
```

Reader and punch are independent timed halves of one PC11. Reader Enable clears DONE, sets BUSY, clears PRB, and starts one-character input; completion clears BUSY, loads the 8-bit character, sets DONE, and requests BR4 when enabled. Any processor reference to PRB clears reader DONE. Punch-buffer load accepts an 8-bit character, clears READY, begins punching, and completion restores READY and requests BR4 when enabled. INIT clears the documented interrupt-enable/busy/done state and leaves punch READY set as DEC specifies. Error remains device/operator state (missing/offline/no-power media), not an Aiki exception.

The admitted physical rates are DEC's 300 characters/second reader and 50 characters/second punch, scheduled on the one machine virtual-time authority. Emulator pacing is selectable only as `FULL` or `HISTORICAL` for each half; `HISTORICAL` means those fixed DEC rates and there is no arbitrary CPS knob. `FULL` collapses waits without changing device semantics. Host files represent paper-tape input/output media; host wall time does not pace device semantics. PC11 uses programmed character transfers only—no NPR/DMA path is invented.

Cut 13A requires a `pc11/` handbook, explicit state machine, semantic UNIBUS attachment, BR4 000070/000074 arbitration with reader precedence, scheduled completion while KD11-A is halted, a read-only `[pc11]` monitor tab, a separate detachable paper-tape I/O window, and guest-programmed reader and punch witnesses against disposable host files. The monitor owns no execution semantics; the I/O window observes the same media authority used by the device.

### Cut 13B — LP11

Primary authority is DEC's 1973 LP11 programming material and the 1973 *PDP-11 Peripherals Handbook*. V6 `lp.c`/Lions are acceptance evidence. The common programmer-visible controller interface is:

```text
LPS  777514   line-printer status
LPB  777516   line-printer data buffer
vector 000200
priority BR4
```

LPS exposes ERROR, DONE, and interrupt enable. LPB accepts 7-bit ASCII. Loading data advances the physical printer state and DONE is controlled by printer readiness; INIT clears interrupt enable. The V6 driver is compiled for an 80-column, 64-character printer (`MAXCOL 80`, `CAP` set), so the admitted device is specifically LP11-F: 80 columns, 64 characters, 350 LPM full-line rate, rather than a generic selectable family. CR, LF, and FF retain their DEC-defined printer effects. Host output is a file/sink representing printed forms; controller timing remains scheduled guest time, never host sleeps.

Cut 13B requires an `lp11/` handbook, explicit state machine, semantic UNIBUS attachment, BR4/vector 000200, timed DONE behavior, operator/error state, a read-only `[lp11]` monitor tab, a separate detachable accumulated-paper output window, and a guest-programmed print witness whose host sink proves the same characters the controller accepted. Pacing is selectable only as `FULL` or `HISTORICAL`; the latter derives from the admitted LP11-F specification (including 350 LPM full-line behavior and documented print/line/paper-motion timings), with no arbitrary rate knob. Unsupported mechanical/maintenance detail remains explicit rather than guessed.

Cut 13 gates only after both subcuts and the authoritative current-tree `make validate` pass. Cut 13A pure state-machine/timing-policy and wrapper/raw-media composition are complete under focused supplied-binary evidence. The exact next bounded tranche is machine integration through the existing semantic UNIBUS, BR4 reader/punch arbitration, and one scheduler; no alternate timing, interrupt, or media authority is admitted.


#### Gate 1 continuation cut plan — 2026-08-25

Status: `CUT 9D IMPLEMENTATION COMPLETE; FINAL GATE-1 USER GATE PENDING`.

This plan supersedes ad-hoc family ordering inside Gate 1. It does not replace the
three architectural gates above. Each cut is serial. Before beginning a cut,
re-read `ai/README.md`, the current session-history restart state, and this
controlling proposal. At every completed cut, emit an overlay containing the cut delta against the
previously delivered/gated working state; use a cumulative recovery overlay only
when explicitly requested or when continuity is otherwise at risk. A cut is not `GATED`
until its stated evidence has run; user `make validate` remains the authoritative
repository gate when required.

1. **Cut 1 — reconstruct and freeze the semantic high-water mark.** **IMPLEMENTATION COMPLETE; USER GATE PENDING.** Reapply and
   retest the DEC-derived semantic fixes that were proven in the earlier execution
   workspace but were not all preserved in the recovered source tree: KE11-E
   admission and EIS semantics/timing; JMP/JSR register-mode illegal-address trap;
   SPL privilege; processor-internal PS access at physical 777776 after MMU
   translation; trap-entry ordering and Previous Mode; trace/yellow stack-warning
   priority; the 11/40 rule that explicit PS references cannot load T; and their focused witnesses. Exit when the
   recoverable tree again embodies the proven semantic high-water mark.
2. **Cut 2 — close the DEC conformance inventory.** **IMPLEMENTATION COMPLETE; USER GATE PENDING.** `kd11_a/GATE1_CONFORMANCE.md` is now an evidence-backed certification matrix for every admitted family, legal addressing construction, byte/word distinction, NZVC rule, trap/fault boundary, option boundary, and representative timing. Ordinary instruction semantics are certified or explicitly assigned to the bounded Cut-3 exceptional-sequencing remainder; there are no unlabeled inventory gaps.
3. **Cut 3 — processor control completion.** **IMPLEMENTATION COMPLETE; USER GATE PENDING.** Interrupt arbitration/recognition, nested/failing trap behavior, red/yellow and fixed-000400 stack behavior, RTI/RTT, WAIT/RESET/HALT, PS/mode/priority transitions, MFPI/MTPI previous-space exceptional behavior, processor-internal register ownership, and admitted power/restart-visible KD11-A behavior are now explicitly certified. Cut 3 corrected two architectural defects: KT11-D User mode no longer receives KD11-A stack-limit violations, and mapped explicit User PS access may modify priority while T/mode fields remain protected. Trap-generated yellow warnings are also explicitly deferred until the current trap entry completes.
4. **Cut 4 — generic intrinsic infrastructure gate.** **GATED.** The neutral state-machine additions preserve ordinary 16-bit word slots, add a separate 18-bit address-scratch bank capable of high physical-store indexing, and add generic slot-to-slot 16-bit ALU plus carry/borrow/overflow predicates. `state_machine/ops` now owns the Aiki operation-number contract; native admission validates the new operand domains before execution, matching provider admission policy. Independent Aiki reference tests and all supplied-binary CPU/MMU regressions are green. Provider source/tests mirror the arithmetic/address and operation-number contracts, but this host has Go 1.23.2 while the module requires Go 1.24, so compiled provider parity remains the user's build/gate evidence. PDP semantics remain declared in Aiki; Go contains only generic machine realization.
5. **Cut 5 — managed intrinsic fetch.** **GATED.** Admit conservative KT11-D-aware instruction
   fetch inside the compact state machine using a batch snapshot of active mapping
   state, full 18-bit physical addresses, and clean fallback for unsupported PDR,
   protection, I/O-page, or external-effect cases. Profile against the managed
   reference fallback. The user supplied a rebuilt Go-1.24 Aiki after Cut 4
   passed authoritative `make validate`; the managed provider path is now enabled
   conservatively for batched INC R0 fetch/execute only. Unsupported mappings or
   opcodes commit nothing and yield to the certified reference path. Cut 6 owns
   further register-only opcode admission.
6. **Cut 6 — register-only intrinsic ALU families.** **GATED.** The managed compact path now admits register-to-register word CMP, BIT, BIC, BIS, ADD, and SUB in addition to the Cut-5 INC witness. Byte and memory-operand forms remain on the certified reference path. The implementation is declared in Aiki using the generic Cut-4 16-bit ALU operations; Go contains no PDP opcode semantics. Differential parity and equal-completion profiling are retained in `gate1_cut6_register_alu_test.ai` and the Cut-6 profile pair.
7. **Cut 7 — compact architectural memory access.** **GATED.** The generic state-machine now has a transactional bound-core write journal with word/byte staging, read-after-write, explicit commit/discard, and no mutation before commit. A reusable Aiki KT11-D managed-core fragment performs conservative full-page translation/protection with 18-bit physical addresses and I/O-page escape; a KD11-A reference candidate composes it across modes 0-7 while keeping register/address side effects local until admission. Generalized KT11-D and UNIBUS compact-transaction summaries preserve translation/PDR-W/SR2 observation and DATI/DATIP/DATO/DATOB accounting at the batch boundary. No production memory opcode is admitted in this cut; that is deliberately deferred until this transaction substrate is provider-gated.
8. **Cut 8 — compact CPU profile/certification.** **GATED.** The managed compact path now consumes the gated Cut-7 transaction substrate for representative word-memory `MOV <memory>,Rn`, `MOV Rn,<memory>`, and `INC <memory>` modes 1-7. One private batch journal preserves cross-instruction read-after-write and commits provider/core/UNIBUS/KT11-D/register state once at the admitted boundary; fallback discards the whole compact attempt. Exact DEC+KT11-D timing is accumulated by bounded instruction-class counts. The 999-instruction equal-completion memory profile reduces calls from 5,073,705 to 11,385 and runtime crossings from 1,856,202 to 3,464; branch, stack/call, and EIS remain deliberately expensive reference surfaces quantified by retained profile harnesses. Focused Cut-5/6/7/8 evidence is 818/818 PASS. The user authoritative `make validate` passed; Cut 8 is GATED.
9. **Cut 9 — Gate 1 reconciliation and authoritative gate.** **9D IMPLEMENTATION COMPLETE; USER GATE PENDING.**
   Cut 9 is intentionally split into bounded reliability subcuts. **9A is GATED**
   and makes canonical processor-option configuration explicit. **9B is GATED**
   and found no remaining CPU semantic/configuration defect without changing CPU
   behavior. **9C is GATED** and adds the bounded operator-facing CPU witness
   through the existing KY11-D and debugger control surfaces. **9D** is
   documentation reconciliation only: bring the KD11-A handbook, machine handbook,
   conformance ledger, proposal, and session record into agreement with the gated
   implementation; change no CPU or CLI semantics; then run the final authoritative
   `make validate` and only then mark Gate 1 `GATED`. The previously discussed
   Go-style subtree target work is moved intact to the separate post-Gate-1 Cut 10
   tooling proposal. See `proposals/active/aiki-cli-recursive-targets.md`.

Canonical option boundary for this plan: KT11-D admitted; KE11-E admitted; KJ11-A
absent unless explicitly selected later (base KD11-A fixed stack protection remains
part of the processor); FIS absent. DEC PDP-11/40 documentation is architectural
authority; SIMH is pragmatic corroboration; Experiment 004 is prior-art evidence
only and is never a source transplant.

## Gate 2 restart state — Revised Cut 6 host-speed TM11/TU10

Gate 1 is CLOSED and must not be reopened absent a real architectural failure. Revised Cut 4 is GATED by user acceptance and establishes the corrected goal: run V6 on a monitorable PDP-11/40 surface with guest-visible semantics preserved and TM/RK/UNIBUS/memory operating at host speed. The scheduler remains only where asynchronous ordering is useful; historical TM/RK physical timing, universal future-device horizons, and CPU polling compensation are cleanup targets.

Revised Cut 5 implementation is complete but remains pending the user's later `make validate`; the user explicitly directed Cut 6 to proceed on that working state. The obsolete `aiki-pdp.ai` / `aiki-pdp.sh` path is removed after preserving its useful low-level debugger wiring in canonical `emulator.ai`.

Revised Cut 6 implementation is complete. TM11/TU10 no longer computes or waits for transfer-rate, IRG, rewind-distance, or settle elapsed time. GO acceptance remains a distinct inspectable controller-active state; completion is queued at current machine time and normal CPU execution services NPR/media completion before the next guest instruction. Rewind and settle retain state-machine ordering through zero-time events. Focused TM suites pass with the supplied matching binary, and the actual V6 tape first record loads low core `000407 000654` through the historical six-word bootstrap without advancing virtual time for tape mechanics.

Cut 6 is not GATED until the user's later authoritative gate/witness. Standalone `=` and `tmrk` record-100 -> RK-block-0 comparison remain pending user evidence. Cut 7 must not begin by assuming RK timing structure; inspect actual RK11 code first.

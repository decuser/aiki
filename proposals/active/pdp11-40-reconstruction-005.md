# PDP-11/40 Reconstruction — Experiment 005

## Status

ACTIVE — project branch `pdp11-reconstruction-005`; Cuts 1–8 and the Cut-7/8 timing/event reconciliation are GATED after the user's repository gates. Cuts 9–10 have complete implementation/operator evidence in the carried-forward tree. The workspace UX reconciliation and Cut 11 RK11-D/RK05 are ACTIVE pending the current user `make validate` repository gate.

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
Cut 1  machine skeleton + programmer's console       GATED
Cut 2  semantic UNIBUS                               GATED
Cut 3  core memory                                   GATED
Cut 4  complete KD11-A processor                     GATED
Cut 5  power system + foreground-view activity       GATED
Cut 6  device-instrument UI cleanup                  GATED
Cut 7  PDP-11/40 virtual-time foundation             GATED
Cut 8  KW11-L                                        GATED
Cut 9  KL11                                          CLOSEOUT
Cut 10 KT11-D                                        CLOSEOUT
UX      workspace navigation / ownership             ACTIVE
Cut 11 RK11-D / RK05                                 ACTIVE
Cut 12 TM11 / TU10                                   PLANNED
Cut 13 remaining V6-relevant peripherals             PLANNED
Cut 14 KE11-E EIS                                    PLANNED
Cut 15 UNIX V6 acceptance                            PLANNED
```

Cuts remain serial. When the full repository gate is blocked solely by the unavailable Go 1.24+ toolchain, the user may explicitly authorize the next cut after the preceding cut has complete focused/Aiki-side evidence; the earlier cut remains `ACTIVE`, not `GATED`, until its full gate actually runs.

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
state, and cumulative transfer counts. Cut 11 is ACTIVE pending the user's
authoritative `make validate` gate.

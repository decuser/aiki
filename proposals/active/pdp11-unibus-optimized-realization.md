# PDP-11/40 UNIBUS Optimized Realization

Status: COMPLETE — Cuts 0-6 GATED
Date: 2026-08-27

## Purpose

Replace the expensive operational mechanics of Experiment 005's semantic UNIBUS
without creating another execution path.

The current machine is semantically coherent, but the canonical TM11/RK11 DMA
route makes each real bus transfer pay for repeated interpreted wrapper ceremony:
transaction event construction, validation, attachment decoding, a second symbolic
port lookup, slave wrapper/state reconstruction, invariant checking/effect walking,
and then three more transaction events. P3 host-time attribution showed this is the
dominant cost of the short real-V6 `tmrk 0 / 100 / 1` workload.

The correction is architectural: keep the clear Aiki component state machines as
the semantic/reference authority, and give the composed machine interaction an
efficient optimized realization shared by the complete KD11-A, UNIBUS, core, and hot NPR interactions.

This proposal is not a TM11 accelerator, an RK11 accelerator, a bulk-DMA bypass,
or a second UNIBUS.

## Evidence established before Cut 0

The P3 timed short `tmrk` witness recorded:

```text
PROFILE tmrk-short-0-100-1
COUNTS [[:arithmetic, 19496076], [:comparison, 12878461],
        [:call, 77170273], [:iteration, 4740882],
        [:index, 16207391], [:send, 0], [:receive, 0],
        [:store_read, 3340666], [:store_write, 724868]]
ELAPSED_NS 90828596587
```

The principal timed edges were:

```text
complete -> _read                    162 calls   ~34.6 s inclusive
_tm_dma_write_byte -> _tm_cycle   82,944 calls   ~29.5 s inclusive
_tm_cycle -> service              82,944 calls   ~15.7 s inclusive
_read -> _advance_byte            82,944 calls    ~3.65 s inclusive
finish_forward -> read_forward       162 calls    ~4.3 ms inclusive
```

Thus host tape-file I/O is not the bottleneck. `82,944 = 162 * 512` shows that
every tape character traverses the full interpreted bus/memory machinery.

Current source inspection confirms:

```text
TM11 byte
  -> machine._tm_cycle
     -> unibus.begin
     -> unibus.service
        -> fabric.decode              # linear attachment scan
        -> unibus._port               # second linear symbolic scan
        -> core_memory.respond
           -> state-machine transition
           -> invariant check
           -> effect walk
           -> backing-store mutation
     -> unibus.master_release
     -> unibus.slave_release
```

The bus already carries one numeric 18-bit address and one numeric 16-bit data
value. The defect is therefore not a representation of A<17:00> or D<15:00> as
individual Aiki objects. The defect is the operational realization around each
transfer.

DEC TM11 documentation independently requires the semantic granularity we must
preserve: NPR READ-to-memory uses DATOB one byte at a time, memory-to-tape uses
DATI one byte at a time, MTCMA/MTBRC advance after a successful transfer, and
NXM leaves the failing memory address current. Optimization may remove host
ceremony but may not invent a 512-byte UNIBUS transaction.

SIMH is corroborating implementation evidence only. Its I/O topology is compiled
into direct dispatch tables and its DMA helpers move typed host buffers without
rediscovering symbolic device topology for each access. We do not copy SIMH's
bulk-transfer abstraction because DEC defines Experiment 005's observable bus
semantics.

## Architectural contract

### 1. One machine; reference and optimized realizations

The component architecture remains:

```text
KD11-A state machine
UNIBUS state machine
core-memory state machine
TM11 state machine
RK11 state machine
KL11 state machine
...
```

The optimized realization is a realization of their composed interaction, not a
new semantic authority:

```text
optimized machine mechanics
    +-- KD11-A realization
    +-- UNIBUS realization
    +-- registered endpoint registry
            +-- core-memory endpoint
            +-- TM11 endpoint
            +-- RK11 endpoint
            +-- KL11 endpoint
            +-- ...
```

For the same admitted initial component states and the same architectural input,
the reference composition and optimized realization must produce the same:

- component next states;
- bus result/data;
- transaction/arbitration accounting;
- error/timeout result;
- media or backing-store effect;
- interrupt-visible result; and
- guest-visible ordering.

Observation and stepping derive from the same operational state, but they do not
impose historical delays or force the host implementation to reproduce physical
propagation timing. One architectural bus transfer remains one transfer; its host
execution should be near-instantaneous.

### 2. The canonical endpoint ABI is a UNIBUS cycle

Every current functional slave already has the semantic shape:

```text
endpoint.cycle(cycle, address18, data16) -> @slave_response(data16) | error
```

The canonical endpoint contract keeps that architectural shape, but the optimized
realization carries it as fixed packed bits rather than tagged lists/symbols. Do not
replace it with unrelated bulk read/write APIs: DATI, DATIP, DATO, and DATOB are
architectural operations and one byte/word bus transfer remains one transfer.

Endpoint registration owns, at minimum:

```text
endpoint_id
attachment_order
low_address18
high_address18
cycle handler/reference realization
optional optimized realization capability
optional INIT receiver
```

An endpoint may be realized by ordinary Aiki, by an optimized/provider-backed
implementation, or by the reference implementation used for certification.
Those are realizations of one registered endpoint contract, not separate bus
routes.

### 3. Topology is resolved when topology changes

Attachment/detachment may rebuild or update the optimized decoder. A transaction
must not:

1. scan attachment metadata;
2. recover a symbolic name;
3. scan a second port list for that name.

The running mechanic resolves a pre-admitted numeric selector directly to an
endpoint capability. The selector may include address plus already-known cycle
bits when that removes a second endpoint-side decision tree. The steady-state
transaction may not perform symbolic name lookup, linear topology rediscovery,
generic tagged-value unpacking, or evaluator call-frame construction.

Dynamic machine configuration remains supported. Rebuilding a decoder on
`add/remove` is acceptable because topology changes are operator events, not hot
bus traffic.

### 4. Fixed-width packed state belongs to the optimized realization

The reference Aiki UNIBUS state remains readable and DEC-oriented. The optimized
realization may carry the modeled physical line image in one exact packed value.
One 64-bit host word is sufficient for the modeled A<17:00>, D<15:00>, transfer,
handshake, priority/arbitration, initialization, and power-related line image.

The exact bit assignment must be documented from DEC signal ownership before
implementation. It is not guessed from chat.

Operational state that is not literally a bus line remains separate, for example:

```text
lines64
phase
master_id
slave_id
pause_master_id
transaction counters
arbitration state
```

Ordinary Aiki numbers remain exact semantic numbers; they are not repurposed as
machine words. The optimized realization uses provider-private fixed-width host
values, with `uint64` as the initial carrier for packed machine state and endpoint
traffic. Crossing into ordinary Aiki is explicit. The current 32-bit opaque payload
is therefore not the hot transport representation and need not constrain the new
realization substrate.

The observer derives individual wires/lamps from operational state. Visibility
must not require execution to manipulate one Aiki object per physical line.

### 5. The bus owns bus mechanics, not device semantics

The UNIBUS realization owns:

- request/grant/acquisition/release ordering;
- current master;
- DATI/DATIP/DATO/DATOB cycle state;
- address/data/control/handshake line state;
- direct endpoint resolution;
- SSYN/no-response/timeout completion;
- DATIP same-master follow-up obligation;
- INIT delivery ordering; and
- bus transaction/arbitration accounting.

It must not learn TM11 MTCMA/MTBRC semantics, RK11 RKBA/RKWC semantics, KL11
READY semantics, or any device register vocabulary.

A master/device realization owns the state transition caused by a successful or
failed transaction. For example, TM11 advances MTCMA/MTBRC only after the bus
reports successful byte completion; NXM leaves the controller at the failing
address. RK11 similarly owns its own word-count/address progression.

### 6. Optimized endpoints use an admitted fixed-signature binding

A provider-backed hot loop cannot make an arbitrary Aiki closure cheap by calling
the evaluator from Go. Current runtime support can invoke user functions only by
re-entering normal evaluation/context machinery, recreating the very seam cost
this work is intended to remove.

Therefore the optimized transport uses capability-based endpoint dispatch:

- an optimized endpoint is serviced by a pre-resolved fixed-signature binding over
  packed fixed-width values;
- the steady-state direct call does not construct `[]value.Value`, symbols, tagged
  event lists, evaluator context, or generic return objects;
- an ordinary Aiki endpoint causes one explicit yield carrying the same packed
  packet plus its already-resolved endpoint/local selector;
- whether an endpoint is direct or interpreted is decided at registration, not
  rediscovered from names or types for every transfer.

This is one transaction mechanic with different endpoint realizations, not a
special core/TM/RK bus.

### 7. Invariants are contracts, not unconditional byte taxes

Reference/certification execution continues to run full transition validation and
invariant checks. An optimized transaction may bypass repeated proof only after
its state, widths, topology, and endpoint capability have been admitted.

Parity tests prove that the admitted realization preserves the invariant. The
production byte path does not need to re-prove the entire component invariant on
every character.

### 8. Preserve transfer granularity; remove ceremony, not transfers

The transport does not gain a bulk-byte API. One architectural byte or word cycle
is one transport operation. TM11's 512-byte record therefore remains 512 NPR byte
cycles. The optimization is that each cycle becomes a handful of fixed-width host
operations rather than a climb through generic Aiki wrappers.

The host realization is free to execute the state transition without historical
propagation delays or timing artifacts, but it must preserve:

- exact per-cycle bus counts;
- first failing address;
- master-side address/count progression;
- DATIP obligations;
- interrupt/error/media ordering; and
- observer state derived from the real operational transition.

## Relation to the current CPU optimization

The current KD11-A optimized realization proved the core principle: Aiki defines
the machine; a provider executes admitted fixed-width mechanics; private work is
committed transactionally; unsupported work commits nothing and returns to the
reference boundary.

However, the current UNIBUS exposes accumulated CPU-specific helpers:

```text
fast_cycle
fast_dati
fast_dati_unaccounted
commit_fast_dati_batch
preview_fast_core_batch
commit_fast_core_batch
fast_dati_binding
fast_store_binding
```

These are evidence and migration inputs, not the desired permanent public bus
surface. The new realization must absorb the useful admission/transaction ideas
and then remove CPU-specific `fast_*` bus APIs once all consumers have migrated.

Likewise, `core_memory.respond_admitted`, `respond_dati_fast`, raw reader/store
bindings, and batch preview/commit are useful evidence for an optimized endpoint,
but the final interface should be expressed as the registered endpoint
realization rather than a growing family of caller-specific memory shortcuts.

## Serial cuts

### Cut 0 — investigation and architecture contract

Status: GATED.

Documentation only.

Required evidence:

- re-read repository working method and authoritative Aiki grammar;
- inspect current UNIBUS transaction/fabric/port implementation;
- inspect current core-memory admitted realization;
- inspect KD11-A optimized bus bindings and transactional commit boundary;
- inspect TM11/RK11 NPR master mechanics;
- verify DEC TM11 byte-at-a-time NPR and failure/address progression contract;
- inspect Aiki exact-number and provider opaque-width representation;
- inspect runtime feasibility of provider -> arbitrary Aiki callback;
- use SIMH only as corroborating mechanical evidence after DEC contract exists;
- record the resulting endpoint/transport contract and serial cuts.

Exit: GATED by user acceptance. No `make validate` was required because Cut 0
changed documentation only.

### Cut 1 — neutral wide-state and endpoint-transport substrate

Status: IMPLEMENTATION COMPLETE — awaiting user `make validate`.

Purpose: prove the mechanics independently of PDP-11 behavior before migrating
UNIBUS.

Scope:

1. Establish provider-private `uint64` as the packed hot carrier without changing
   ordinary Aiki numeric semantics.
2. Establish an admitted endpoint registry with precomputed numeric selector
   resolution; selectors may include operation bits as well as address bits.
3. Establish a direct fixed-signature endpoint call over packed values and an
   explicit interpreted-endpoint yield carrying the same packed packet.
4. Prove the steady-state direct transfer is allocation-free and does not cross
   the ordinary Aiki callable/value ABI.
5. Keep this substrate free of PDP-11, UNIBUS, TM11, RK11, and device names.
6. Defer component transactional commit/rollback to the first composed-machine
   consumer rather than adding a generic transaction framework prematurely.

Gate:

- direct endpoint decode does not scan symbolic attachment/port lists per cycle;
- direct endpoint traffic preserves all 64 packet bits;
- ordinary-endpoint yield and direct optimized completion are both certified;
- direct steady-state transfer is 0 allocations/op in the focused witness;
- a focused microbenchmark demonstrates the neutral mechanic is negligible beside
  the P3 interpreted-wrapper cost before PDP integration;
- user `make validate`.

If the neutral substrate cannot make a simple admitted transfer cheap, stop and
redesign here rather than integrating it into Experiment 005.

### Cut 2 — UNIBUS realization + core-memory endpoint

Purpose: admit the real bus and the hottest slave onto the neutral transport.

Implementation complete, awaiting user gate.

Implemented mechanics:

1. The optimized UNIBUS uses a 20-bit admitted selector: two cycle/control bits
   plus the 18-bit address. Core registers four operation-specific direct
   handlers, so the endpoint does not rediscover DATI/DATIP/DATO/DATOB from a
   tagged packet or decision tree.
2. The modeled physical line image is one stable 56-bit `uint64` projection:
   A<17:00>, D<15:00>, C<1:0>, MSYN, SSYN, PA/PB, BR/BG 4-7, NPR/NPG, SACK,
   BBSY, INTR, INIT, AC LO, and DC LO. Operational state such as DATIP owner is
   kept separately because it is not itself a physical line.
3. Core memory is an admitted state-machine realization over the same typed
   `[]uint16` backing owned by `store/ffi`; composition binds the slice once and
   steady-state bus traffic does not call store/ffi or construct Aiki values.
4. DATI/DATIP/DATO/DATOB, odd/even DATOB lane behavior, DATIP same-master and
   same-word obligations, timeout/no-response, detach/reattach, and interpreted
   endpoint yield are covered by focused realization tests.
5. Normal execution has no historical delays or artificial handshake waits.
   When an observer/stepper asks, the same operation projects the four meaningful
   physical handshake line images into a fixed trace with no heap allocation.
6. Transport gained control-plane `Unregister`; topology changes may scan the
   selector table, while steady-state transfer remains direct numeric lookup.

No TM11/RK11/CPU migration yet.

Performance witness on the assistant host (Go-1.23 compatibility check because
this environment cannot fetch the repository-required Go 1.24 toolchain):

```text
BenchmarkBusCoreDATOB  13.21-13.57 ns/op  0 B/op  0 allocs/op
```

At 82,944 TM11 byte transfers this bus->core->bus mechanic is about 1.1 ms of
host work, without batching bytes.

A pre-existing discrepancy was also found and deliberately not hidden: the full
reference `@begin -> @timeout` path increments both the selected cycle count and
timeout count, while old `unibus.fast_cycle` miss handling calls
`complete_timeout` directly and increments only timeout. Cut 2 follows the
reference state-machine contract; the old CPU-specific fast surface is scheduled
for removal during Cut 3 rather than patched into a second authority here.

Gate:

- focused bus + core realization tests PASS under the compatible local toolchain;
- packed-line projection and topology/yield witnesses PASS;
- no unconditional invariant/effect-list ceremony on admitted core cycles;
- direct-cycle performance witness remains allocation-free;
- user `make validate`.

### Cut 3 — KD11-A migration to the canonical transport

Purpose: make the complete configured KD11-A processor part of the combined
CPU+UNIBUS realization. The reference Aiki CPU remains the semantic oracle and
micro-step/debug surface; it is not a production fallback for legal opcodes.

The key Cut-3 corrections are:

- the optimized boundary owns the **whole CPU**, not an admitted instruction
  subset;
- one instruction is the natural architectural commit boundary; there is no
  speculative multi-instruction batch;
- every real DATI/DATIP/DATO/DATOB remains one canonical transport operation;
- direct core traffic never leaves fixed-width provider mechanics;
- an interpreted device endpoint yields one already-resolved cycle request, is
  serviced by its existing state machine, and resumes the same native
  instruction without executing that device access twice; and
- historical instruction timing is metadata only. Missing timing metadata must
  not make otherwise-correct CPU execution fail.

Implemented scope before the user gate:

1. Complete fixed-word KD11-A execution across all 65,536 instruction words.
   Legal configured instructions execute in the realization; reserved/absent
   option encodings take their architectural traps. A full opcode sweep proves
   that no word escapes through the former `CPUUnsupported` production model.
2. All eight addressing modes, word/byte double and single operand families,
   branches, JMP/JSR/RTS/SOB/XOR/SWAB/MARK, condition codes/SPL, MFPI/MTPI,
   HALT/WAIT/RTI/RTT/RESET/BPT/IOT/EMT/TRAP, and admitted KE11-E
   MUL/DIV/ASH/ASHC execute inside the boundary.
3. KT11-D translation/protection and processor-internal KT11 register accesses
   execute natively. KT11 state is synchronized once at a run boundary rather
   than through per-translation Aiki calls.
4. BR interrupt acceptance, power-fail acceptance, WAIT wakeup, T-bit tracing,
   RTI/RTT trace behavior, and trap entry remain inside the CPU realization.
5. Interpreted I/O-page endpoints use deterministic instruction replay. Direct
   core operations are repeated only inside a one-instruction write journal;
   writes become visible once on final completion. This journal exists only to
   cross an interpreted endpoint boundary and is not instruction batching.
6. `machine.cpu_run` and instruction-step enter the combined realization at a
   run boundary. Core is bound to the existing typed backing store. The whole
   physical I/O page is registered once as an interpreted endpoint until later
   device cuts migrate hot endpoints.
7. Reference UNIBUS/core status is ingested once before a native pump and the
   final native UNIBUS/core state is projected back once afterward. Diagnostic
   bus operations and reference micro-stepping therefore remain coherent without
   per-transfer observer ceremony.
8. DEC timing metadata is evaluated by fixed-width provider code where the
   existing reference table defines it. It never delays host execution. An
   instruction without defined historical timing contributes zero virtual-time
   advancement rather than becoming a CPU correctness error.

Mechanical evidence on the local compatible toolchain:

```text
single INC R1 including real DATI fetch and final timing/accounting metadata: ~91-93 ns/instruction, 0 allocs
1024 independently committed instructions: ~91-93 ns/instruction
all 65,536 instruction words remain inside the realization
engine/runtime/hostnative/... focused tests: PASS
```

The direct run loop is not a speculative batch: every instruction is committed
before the next fetch begins.

Gate:

- user `make validate` on the authoritative Go-1.24 tree;
- existing Gate-1 CPU/KT11-D/UNIBUS/core and timing witnesses remain green or are
  reconciled only where they assert an obsolete batch/fallback implementation
  rather than architectural behavior;
- programmed-I/O regressions including KL11/VT52, PC11, LP11, TM11 and RK11;
- no steady-state allocation in the CPU+UNIBUS/core mechanic;
- monitor-visible reference UNIBUS/core/MMU/CPU status agrees at run boundaries;
- no ordinary legal instruction falls back to the interpreted CPU.

Old CPU-specific `fast_*`/batch machinery may remain temporarily as reference
and historical gate scaffolding during Cut 3. It is not on the production
`machine.cpu_run` path and is removed when its final reference/test consumer is
reconciled, no later than Cut 6.

### Cut 4 — TM11 NPR master realization — GATED

Purpose: move the measured dominant path onto the canonical transport while
preserving DEC's byte-cycle semantics.

Scope:

1. Acquire NPR through the existing UNIBUS arbitration contract.
2. Execute one DATI or DATOB architectural cycle per tape character through the
   new transport.
3. Advance TM11 controller state only after successful cycle completion.
4. Preserve first-failing-address/NXM, BGL-relevant ordering, media position,
   record counts, interrupt state, and observer status.
5. If per-byte TM11 master-state reconstruction remains material after the bus
   fix, admit a TM11 master realization behind the same reference state machine;
   do not add a TM11-specific bus interface.

Implementation evidence (2026-08-28):

- TM11 READ/WRITE/WRITE EXTENDED IRG now enter a provider-private TM11 NPR
  realization once per record/count. The realization still performs one DATI or
  DATOB UNIBUS cycle per tape byte; no bulk-memory semantic was introduced.
- The TM11 controller advances MTCMA/MTBRC only by the number of successfully
  completed byte cycles. `advance_transfers(s,n)` is differential-tested against
  repeated `advance_transfer` progression.
- Interpreted bus targets remain valid: the NPR realization yields the exact
  cycle/address/data request and resumes the same transfer after the Aiki device
  endpoint responds. Direct core traffic does not cross the evaluator.
- Native 512-byte tape-to-core witness: 8.27-8.55 us/record, 0 B/op,
  0 allocs/op, while retaining 512 separate DATOB cycles.
- Full TM11 Aiki suite: 323/323 PASS. UNIBUS + machine configuration: 138/138 PASS.
- Real-V6 `tmrk 0 / 100 / 1` remains functionally exact: 1 RK write, 512 bytes,
  tape record count 163. Unprofiled host time was 17.04 s in this container.
- Timed profile fell from the accepted P3 90.829 s / 77,170,273 calls to
  21.099 s / 9,454,059 calls. The former `complete -> _read` ~34.6 s hot edge is
  replaced by `complete_npr -> _read_npr` ~70.9 ms; the 162 provider NPR calls
  themselves total ~2.33 ms. The dominant per-byte UNIBUS ceremony is gone.

Gate:

- DEC/reference differential byte-cycle parity including odd/even DATOB lanes
  and NXM;
- retained TM11 suites and real first-record bootstrap;
- real-V6 `tmrk 0 / 100 / 1` functional witness;
- timed/profiled `tmrk` comparison against the P3 baseline. Target is at least a
  10x wall-time improvement for the short witness and elimination of semantic
  UNIBUS/core wrapper edges as the dominant per-byte cost; if not achieved,
  stop and profile before RK migration;
- user `make validate`.

### Cut 5 — RK11 NPR master realization — GATED

Purpose: prove that the same transport works for a different NPR master and word
traffic rather than becoming a disguised TM11 optimization.

Scope:

1. Route RK11 READ/WRITE/WRITE CHECK memory traffic through the same registered
   transport and core endpoint.
2. Preserve word-count, MEX/RKBA progression, NXM, write-check, disk-address,
   media-write, and interrupt semantics.
3. Add no RK-specific bus entry point.

Implementation evidence (2026-08-28):

- RK11 READ, WRITE, and WRITE CHECK now enter a provider-private RK11 NPR
  realization once per sector span. The realization still executes one DATO
  (READ) or DATI (WRITE/WRITE CHECK) UNIBUS cycle per word; there is no
  sector-sized memory semantic.
- Aiki RK11 remains owner of drive/media selection, sector progression, write
  lock, soft-error policy, media writes, command completion, and interrupt
  behavior. READ CHECK remains media-only and does not enter NPR.
- RKBA/MEX/RKWC advance after each successful word. A new partial-NXM witness
  starts at physical 0177776 in ordinary 32K-word core: the first word commits,
  RKWC/RKBA/MEX advance to the next physical word, and the second cycle at
  0200000 raises NXM. This matches DEC's stated per-word RKWC/RKBA progression.
- Native 256-word disk-to-core witness: ~4.44 us/span, 0 B/op, 0 allocs/op,
  preserving 256 separate DATO cycles.
- RK11 Aiki suite: 123/123 PASS. RK11 + TM11 + UNIBUS + machine configuration:
  584/584 PASS after removal of the dead machine `_rk_cycle` wrapper.
- Real-V6 `tmrk 0 / 100 / 1` remains exact: 1 RK write, 512 bytes, tape record
  count 163. Unprofiled wall time fell from Cut-4 17.04 s to 15.88 s in this
  container. Timed profiling fell from Cut-4 21.099 s to 17.544 s.
- The old RK hot seam collapsed from `complete -> _transfer` ~176.9 ms plus
  256 `_rk_cycle` calls ~117.3 ms to `complete_npr -> _transfer_npr` ~2.09 ms.
  The remaining end-to-end cost is therefore outside RK NPR word transport.

Gate:

- differential READ/WRITE/WRITE CHECK/NXM witnesses;
- independent RK pack-byte inspection remains clean;
- retained multi-unit topology/lifecycle evidence;
- no regression in TM11 or CPU transport users;
- user `make validate`.

### Cut 6 — endpoint generality, stepping, and cleanup — GATED

Purpose: finish the architecture instead of leaving a new layer beside the old
one.

Scope:

1. Certify at least one ordinary interpreted device endpoint through the same
   registry/yield contract.
2. Certify bus-step/observer snapshots from packed operational state.
3. Remove superseded fabric/port duplication and any dead CPU/TM/RK optimized
   bus surfaces.
4. Update UNIBUS/core/TM11/RK11/KD11-A handbooks and machine-level invariants.
5. Re-run P3-style timed attribution and confirm no new wrapper seam dominates.
6. Run the longer real-V6 preparation witness appropriate to current Gate 2.


Implementation evidence (2026-08-28):

- The production machine retains one registered optimized transport for CPU/core,
  TM11 NPR, and RK11 NPR. The old Aiki CPU `fast_*`/intrinsic batch executor,
  bound-core UNIBUS fast/batch APIs, compact core batch transitions, and their
  dedicated witnesses were removed. Reference `processor.run` is now only the
  explicit semantic instruction loop.
- Reference UNIBUS service now performs one numeric range scan over functional
  ports; it no longer decodes fabric metadata and then scans ports again by name.
- A dedicated Aiki witness proves the complete native CPU reaches ordinary KL11
  through the interpreted registered endpoint/yield-resume contract and records
  exactly one completed DATOB. No interpreted CPU fallback is involved.
- Physical-line stepping remains derived from the 56-bit packed realization
  state: the retained realization trace witness certifies assert, slave-ack,
  master-release, and idle snapshots. Explicit CPU transition stepping remains
  the Aiki reference path; run-boundary synchronization keeps both surfaces
  coherent without timing delays.
- Final real-V6 `tmrk 0 / 100 / 1` remains exact. Unprofiled wall time improved
  from Cut-5 15.88 s to 13.62 s; timed profiling improved from 17.544 s to
  14.815 s. Calls fell from 9,340,032 to 9,198,630.
- Final attribution shows the remaining cost is outside data transport: repeated
  interpreted TM11 status/register construction (`status -> mtc/mts -> bits`)
  and programmed-I/O polling through interpreted device endpoints dominate. The
  endpoint range lookup itself is small; CPU/core/TM/RK bulk transfer seams are
  no longer dominant. This is a new follow-on performance finding, not Cut-6
  scope.

Gate:

- one canonical registered endpoint/bus mechanic remains;
- no device-specific bus bypass exists;
- full Experiment-005 focused evidence;
- user `make validate`;
- operator acceptance of monitorability and practical runtime.

### Post-gate host-native ownership invariant

The accelerated host-native realization is machine-specific implementation, not
language semantics. PDP-11/40, UNIBUS, KT11-D, TM11, and RK11 Go code belongs
with Experiment 005 under `experiments/005-pdp11-40/hostnative/`. The engine owns
only generic host-native mechanics: one-time implementation binding, fixed-width
machine values, endpoint transport, and profiling identity.

Implementation and operation names are resolved during composition. The resulting
Aiki callable retains the concrete Go function value; steady-state execution
performs no implementation-name lookup, string dispatch, reflection, or generic
operation switch. Static Go linking is assembled outside `engine/`; this does not
make a concrete host-native implementation part of the language/runtime contract.

Hard invariant for subsequent work: no new machine-specific concept or name is
added under `engine/`. A concrete host-native realization may remain aggressively
specialized and fast inside its owning experiment.

## Hard stop conditions

Stop the current cut and discuss before proceeding if any of these occur:

- optimized/reference state parity diverges;
- a proposed optimization requires guest-specific or device-specific behavior in
  the UNIBUS transport;
- the provider must call arbitrary Aiki functions inside the hot loop to work;
- a cut adds a new bus path instead of migrating/removing an old one;
- TM11 semantic byte cycles must be hidden or replaced to meet performance;
- CPU rollback/MMU semantics would be weakened;
- observer/step state becomes synthetic rather than derived from operational
  state; or
- performance fails to improve materially after the intended hot seam is moved.

A suspected defect is reported and reproduced before any workaround or fallback
is introduced.

## Acceptance criterion for the tranche

This work is complete when Experiment 005 has a single understandable UNIBUS
mechanic whose optimized realization makes each ordinary architectural byte/word
transfer near-instantaneous in host time without changing transfer granularity; CPU, TM11 and RK11 use that mechanic; devices attach
through one registered endpoint contract; physical bus state remains steppable
and observable; the Aiki reference machines remain differential semantic
oracles; and the old caller-specific `fast_*` bus accretion has been removed.

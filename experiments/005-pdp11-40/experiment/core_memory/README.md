# Core memory handbook — Experiment 005 Cut 3

Status: ACTIVE

## Identity

Experiment 005 models a configurable contiguous PDP-11/40 magnetic-core memory
subsystem. Capacity is selected in the PDP-11/40's ordinary 8K-word memory
granularity; the ordinary machine constructor currently defaults to 32K words,
but memory size is a machine configuration rather than an architectural constant. Physical cabinet/backplane packaging is not simulated; the
UNIBUS-visible memory contract is.

## Authority

Primary DEC authorities:

- `PDP-11/40,-11/35 (21 inch chassis) System Manual`, especially 1.3.4 and
  1.3.5.1.1;
- `1973 PDP-11 Peripherals Handbook`, Core Memory and UNIBUS data-transfer
  sections;
- `1972 PDP-11/40 Processor Handbook`, memory organization and UNIBUS system
  architecture.

DEC establishes that MM11-L memory is 8K 16-bit words, word and byte
addressable; low bytes occupy even byte addresses and high bytes odd addresses;
memory is always a UNIBUS slave; DATI reads/restores, DATIP performs the
read/pause half of an in-modify-out cycle, DATO writes a 16-bit word, and DATOB
writes one addressed byte.

## Configuration

The ordinary Experiment 005 constructor currently selects:

```text
32K words = 65,536 bytes
physical range 000000-177777 octal
```

The memory component itself accepts legal 8K-word configurations that fit in the
physical memory region below the 18-bit I/O page. KT11-D translates CPU virtual
addresses into the 18-bit physical/UNIBUS space;
core memory itself never translates. NPR masters such as RK11 address that
physical UNIBUS space directly and therefore bypass KT11-D. Installed core,
CPU/MMU addressability, and DMA address capability are deliberately separate.

## Black-box contract

**Inputs:** UNIBUS slave cycles `DATI`, `DATIP`, `DATO`, `DATOB`, already
resolved to an 18-bit physical byte address and accompanied by the full 16-bit
UNIBUS data value where applicable.

**Outputs:** slave response data and explicit storage effects.

**State:** configured capacity, DATIP pause state, last transaction/counters,
and the addressed 16-bit core words.

**Probes:** structured `core_memory.transition` and `core_memory.rejected`
observer events containing input, before/after semantic state, result, and
storage effects.

## State-machine realization

The semantic relation is pure:

```text
control state + bus event + addressed current word
    -> next control state + slave response + storage effects
```

The mutable `memory.ai` wrapper alone reads the backing word, applies the pure
transition, applies returned `@write_word` effects, stores returned control
state, and emits observation. The transition relation never receives an
observer or mutable store.

## Architectural behavior

- DATI returns the selected full word and leaves contents unchanged.
- DATIP returns the selected full word and enters a pause associated with that
  accessed word.
- A paused destructive-read cycle admits only DATO or DATOB to that word.
- DATO writes the full 16-bit word. A00 does not select a byte for DATO.
- DATOB uses A00 to select low/even versus high/odd byte. For an odd address the
  byte is taken from UNIBUS D<15:08>; for an even address from D<07:00>.
- Memory never requests or arbitrates for the UNIBUS; it is always a slave.
- Host nanosecond timing is not simulated. SSYN remains a UNIBUS handshake
  state; the memory port responds when its semantic cycle is complete.
- Construction initializes the host backing store deterministically to zero.
  This is emulator realization policy, not a claim about physical power-up core
  contents; no test may rely on historical power-up data being zero.

## Invariants

Executable invariants live in `invariants.ai` and are certified by tests.

1. Configured size is an 8K-word multiple and fits entirely below the 18-bit I/O page.
2. Memory consumes physical addresses only and never performs translation.
3. DATI/DATIP never write the backing word.
4. DATO changes only the selected word.
5. DATOB changes only the selected byte of the selected word.
6. A DATIP pause can only be discharged by DATO/DATOB to the accessed word.
7. `:idle` cannot retain a pause address; `:paused` must have an aligned word
   address.
8. Observation cannot affect transition results or storage effects.

## Observation and monitor

`monitor.ai` is a read-only projection used by the `[memory]` tab/detached
workspace view. It shows configuration, current pause state, last cycle/address/
data, and read/write counters. It does not inspect backing storage directly or
participate in control.

## Non-goals

The core-memory component does not implement KT11-D translation, protection, KD11-A execution, console EXAM/DEP bus microcode, memory parity options, cabinet/power timing, or physical core-plane electrical behavior. Those admitted elsewhere remain separate from the memory black box.

## Certification

`core_memory_test.ai` certifies the pure transition relation, executable
invariants, byte/word behavior, DATIP pause, observation neutrality, UNIBUS
attachment/dispatch, and workspace admission.

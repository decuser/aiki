# KT11-D memory management option handbook

Status: **Cut 10 ACTIVE / focused evidence passes; user `make validate` gate pending**.

This directory reconstructs the DEC KT11-D Memory Management Option for the
PDP-11/40. The controlling authority is DEC's *KT11-D Memory Management Option
User's Manual* (EK-KT11D-OP-001, 1976). The PDP-11/40 processor handbook,
PDP-11/40 system manual, and Lions/V6 source are cross-checks where processor
mode, timing, and UNIX usage meet the option.

KT11-D is a processor option, not a UNIBUS peripheral. Its address/page/status
registers are processor-internal. The component sits between KD11-A virtual
addresses and the 18-bit physical UNIBUS address drivers; DMA devices continue
to present physical UNIBUS addresses and do not pass through KT11-D.

## Identity and role

KT11-D provides:

- 16-bit virtual to 18-bit physical address relocation;
- eight 4K-word pages in Kernel mode and eight in User mode;
- page-length and access-control protection;
- separate Kernel/User stack pointers across mode changes;
- memory-management abort evidence in SR0/SR2;
- MFPI/MFPD and MTPI/MTPD previous-space access required by V6.

Installed core memory is a machine configuration, in legal 8K-word module increments.
KT11-D does not imply any particular installed-memory size: it expands CPU address
formation into the 18-bit physical UNIBUS space, whose top 4K words are the I/O page.
DMA devices present physical UNIBUS addresses directly and do not pass through KT11-D.

## Processor-internal register surface

Canonical addresses are 18-bit physical octal:

```text
Kernel PDR0..7     772300..772316
Kernel PAR0..7     772340..772356
SR0                777572
SR1                777574   reads zero
SR2                777576   read-only monitor state
User PDR0..7       777600..777616
User PAR0..7       777640..777656
abort vector       000250   Kernel virtual space
```

These registers are decoded inside the KD11-A/KT11-D processor boundary and are
not attached as a UNIBUS device.

## Black-box ports

Inputs:

```text
processor virtual memory reference:
    VA, access(fetch/read/modify/write), processor mode,
    reference role(ordinary/final destination)
processor-internal DATI/DATIP/DATO
INIT
Kernel/User stack read/write
```

Outputs/effects:

```text
18-bit physical address
processor-internal register value/write effect
memory-management abort -> vector 000250
PDR W-bit update
SR0/SR2 fault context
observer transition record
```

State:

```text
8 Kernel PARs / 8 Kernel PDRs
8 User PARs / 8 User PDRs
SR0 / SR2 / frozen monitor state
Kernel SP / User SP
last VA -> PA / access / mode
translation and abort counters
```

`state_machine.ai` owns the transition relation. `kt11_d.ai` owns mutable state
and observer emission. `invariants.ai` checks local state shape/count truths.

## Relocation

A 16-bit virtual byte address is divided into:

```text
page        VA bits 15:13
block       VA bits 12:06       64-byte blocks
byte offset VA bits 05:00
```

The selected PAR contributes the relocation base in 64-byte blocks. The
resulting physical byte address is:

```text
(PAR + block) * 64 + byte_offset
```

Kernel/User mode selects independent PAR/PDR arrays. With normal management
disabled, the bare PDP-11/40 mapping remains unchanged: virtual `160000-177777`
projects onto physical `760000-777777` and lower addresses remain identity.

V6's critical Kernel page-7 mapping is therefore expressible directly:

```text
KPAR7 007600
virtual 177560 -> physical 777560   KL11 TKS
```

## PDR protection

The implemented PDR contract includes:

- access-control keys used by KT11-D (`NR`, `RO`, `RW`, illegal/nonresident);
- upward/downward expansion;
- page-length-field checking in 64-byte blocks;
- W bit set on successful write/modify references;
- simultaneous abort causes where a single reference violates multiple rules.

A failed access generates a KT11-D abort before a physical memory/UNIBUS cycle.
The processor vectors through Kernel virtual `000250`.

## SR0 / SR2 and freeze

SR0 contains the three abort flags plus maintenance mode, page/mode context, and
the enable bit. On the first abort, hardware monitor context freezes. SR2 holds
the instruction-fetch virtual address used to recover the faulting instruction
context. Subsequent activity does not overwrite frozen SR0 context/SR2 until
software clears the abort condition by writing SR0.

Program writes to the abort bits are monitor values only; they do not themselves
cause an abort.

## Maintenance / destination mode

SR0 bit 8 is implemented as DEC's maintenance/destination mode.

When ordinary management is disabled (`SR0 bit 0 = 0`) but maintenance mode is
set, KT11-D relocation/protection applies **only to the final memory reference of
a destination calculation**. Instruction fetches, source references, extension
words, and deferred-pointer reads bypass KT11-D.

The KD11-A bus port therefore carries one explicit semantic fact:

```text
:ordinary       ordinary fetch/source/address-calculation reference
:destination    final destination memory reference
```

This is not a new Go/substrate primitive. The distinction remains entirely in
the Aiki CPU/addressing semantics. Read-modify-write destination cycles and the
final MTPI/MTPD destination write use the destination role; intermediate address
calculation references do not.

Maintenance mode also disables intrinsic FAST admission because a destination
reference may still require KT11-D even though normal enable is clear.

## Processor modes and stacks

KT11-D admits Kernel and User modes and retains separate KSP/USP values. Trap
entry switches to the Kernel stack before the processor pushes the old PSW/PC.
Return to User restores the User stack.

User-mode privileged behavior follows the processor/KT boundary:

- HALT traps as reserved rather than halting the machine;
- RESET is a no-op in User mode;
- User RTI/RTT may restore condition codes/T but may not alter protected mode,
  previous-mode, or priority fields.

MFPI/MFPD and MTPI/MTPD use current-space addressing calculation but perform the
final operand access in previous space. Register-mode SP accesses select the
saved stack pointer for the previous mode, matching the mechanism used by V6
`m40.s`.

## Architectural timing

The PDP-11/40 timing authority remains `timing/dec_timing.ai`. With KT11-D
installed, the documented 150 ns surcharge is added for each processor memory
reference. MFPI/MFPD and MTPI/MTPD use their documented fixed instruction
figures (3.74 us and 3.68 us respectively, including two memory cycles) rather
than being treated as unknown optional opcodes.

STEP and FAST remain required to agree on guest architectural time for the
instruction subset admitted to FAST. When KT11-D is active (normal enable or
maintenance/destination mode), the current intrinsic CPU path falls back to the
explicit Aiki execution path rather than bypassing translation/protection.

## Observation

The `kt11-d` instrument tab is read-only and shows:

- SR0 and SR2 in canonical octal;
- ENABLE/FROZEN and NR/PL/RO/MAINT lamps;
- last virtual-to-physical translation, access, and mode;
- KSP/USP;
- translation/abort counters;
- all eight Kernel and User PAR/PDR pairs, including access, expansion
  direction, PLF, and W state.

The view never participates in translation, fault handling, or execution.

## Operator demonstrations

Two guest-driven demonstrations are admitted through the normal supervisor.

`demo kt-map`:

1. guest code programs KPAR/KPDR registers through processor-internal addresses;
2. maps Kernel page 7 to the physical I/O page;
3. enables KT11-D;
4. sends octal `101 'A'` through virtual KL11 TPB;
5. HALTs with the resulting PAR/PDR/W state visible on the `kt11-d` tab.

`demo kt-fault`:

1. guest enables a resident Kernel page 0 and leaves page 1 nonresident;
2. references virtual `020000`;
3. KT11-D aborts before a physical access;
4. KD11-A vectors through `000250` to a HALT handler;
5. the tab exposes frozen SR0/SR2 and NR fault evidence.

These demos use guest instructions and the CPU/MMU/UNIBUS path; they are not
monitor-side translations.

## Invariants

- KT11-D is processor-internal; UNIBUS DMA bypasses translation.
- disabled KT11-D preserves bare PDP-11/40 high-page projection.
- normal enable relocates/protects every processor memory reference.
- maintenance mode with normal enable clear relocates only final destination
  references.
- address-calculation/source references remain ordinary in maintenance mode.
- aborting references produce no underlying physical memory cycle.
- frozen SR0/SR2 remain stable until software clears the abort condition.
- Kernel/User APR banks and stack pointers remain distinct.
- internal-register writes do not spuriously set the translated page W bit.
- machine-facing addresses/registers/vectors are presented canonically in octal.

## Non-goals

Cut 10 does not model:

- electrical gate-level KT11-D circuitry;
- console physical-address override behavior beyond the existing diagnostic
  physical bus path;
- UNIBUS-map hardware from later PDP-11 models;
- 11/45 split I/D spaces;
- cycle-accurate microinstruction timing.

## Certification evidence

Focused Cut-10 coverage includes:

- disabled identity/high-page projection;
- processor-internal APR/SR decode and access semantics;
- Kernel/User relocation and page-7 I/O mapping;
- upward/downward PLF behavior;
- read-only/nonresident/illegal-mode faults;
- W-bit behavior and SR0/SR2 freeze/clear;
- guest programming of KT11-D registers;
- trap entry and separate Kernel/User stacks;
- MFPI/MFPD/MTPI/MTPD including previous-mode SP;
- User privileged-instruction restrictions;
- KT11-D timing surcharge;
- maintenance/destination mode at both component and guest-CPU level;
- live mapping and abort demonstrations.

Local focused evidence at handoff:

```text
KT11-D suites     93 / 93 PASS
KD11 intrinsic    PARITY PASS
host witness      30 ms
realtime          PASS >=1x
headroom          PASS >=2x
lint/fmt/tree     clean
```

The full repository `make validate` remains the user's authoritative gate.

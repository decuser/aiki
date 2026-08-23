# KD11-A processor

Cut 4 admits the complete basic PDP-11/40 KD11-A processor required beneath the
Experiment 005 console and UNIBUS. Earlier Cut 1 admitted only the
processor-owned console-control surface; that surface is now integrated with the
executing processor rather than replaced by a parallel implementation.

Primary authority is DEC's *PDP-11/40 Processor Handbook* and the
*PDP-11/40,-11/35 System Manual*, cross-checked against the UNIBUS handbook at
processor/bus boundaries. Optional KE11-E/KE11-F arithmetic, KJ11-A programmable
stack limit, KT11-D memory management, and peripheral devices remain separate
hardware cuts.

## Admitted black-box surface

- **inputs:** console START/CONT/HALT and console DATI/DATO requests; attached
  semantic UNIBUS; BR4-BR7 vectored interrupt requests; processor-side power
  fail/restart event;
- **outputs:** real UNIBUS instruction/operand cycles, trap stacking/vector
  cycles, INIT during START/RESET, execution and structured observation;
- **state:** R0-R7 including SP/PC, IR, PSW, execution mode, architectural phase,
  trap state, pending winning interrupt, pending power event, instruction and
  transition counters, plus the Cut-1 R(ADRSC) console-control state;
- **probes:** structured KD11-A execution/control events and a raw-octal read-only
  monitor.

The CPU state machine exposes fetch, decode, execute, trap entry, RESET assertion
and release, HALT, WAIT, and fatal states. Instruction and debugger stepping use
that same state machine. The live supervisor pumps the same processor path; there
is no debugger-only execution engine.

## Addressing and bus boundary

Processor virtual/direct addresses are 16-bit words. Without KT11-D, KD11-A
projects the high 8K-byte I/O page into the corresponding 18-bit UNIBUS physical
page. Console EXAM/DEP remain distinct: R(ADRSC) is a full physical console/bus
address and console operations issue physical bus cycles directly.

All instruction fetches, extension-word fetches, memory operands, trap stack
writes, and vector reads cross the semantic UNIBUS. No private memory shortcut
exists in the processor.

## Basic instruction ownership

Cut 4 owns the basic KD11-A instruction set, including word/byte double-operand
and single-operand instructions, branches, JMP/JSR/RTS, SOB, XOR, SWAB, MARK,
SPL, condition-code operations, HALT, WAIT, RESET, BPT, IOT, RTI, RTT, EMT, and
TRAP.

Opcodes belonging to absent processor options remain classified explicitly as
`:K_OPTION` but trap as reserved instructions. This includes KE11-E EIS,
KE11-F FIS, and the previous-space MFPI/MTPI/MFPD/MTPD instructions until the
hardware that gives them meaning is admitted. Register-mode JMP and JSR are
illegal forms and trap through the illegal/reserved instruction vector 000010.

## Traps, interrupts, trace, and stack limit

The basic processor implements the fixed 000400 stack boundary of an 11/40
without KJ11-A. The yellow zone is 000340-000377: the operation completes and a
trap follows. The red zone is 000000-000337: the operation aborts and trap
stacking restarts on the emergency stack, saving old PC/PS at 000000/000002 and
taking vector 000004. Nonaltering stack DATI references are not treated as stack
limit violations.

Hardware BR requests are accepted only at an instruction boundary or while in
WAIT, and only when BR level exceeds processor priority. A higher eligible BR may
preempt immediately after a vector's new PC/PS have been loaded. Trace is latched
at instruction fetch; traced WAIT traps immediately, HALT remains halted, RTI
permits the restored T bit to trap immediately, and RTT delays that trace through
the following instruction.

Power fail/restart enters through processor vector 000024. The external H742
power system and front-panel POWER OFF/ON/LOCK control are deliberately not owned
here; a later power-system integration supplies AC LO/DC LO and the physical
operator control. RESET exposes INIT assertion and release as separate
architectural states rather than hiding them in one execute call.

## Invariants

`invariants.ai` checks local processor phase/mode relationships, legal pending
BR state, power-event state, and instruction-space ownership boundaries. Further
machine invariants are certified by integration tests:

- one processor state machine serves live run, instruction step, and state step;
- instruction and trap memory traffic uses the attached semantic UNIBUS;
- console EXAM/DEP use processor-owned R(ADRSC) and complete through that bus;
- completed console requests do not remain pending;
- observer/monitor presence does not control processor semantics;
- absent processor-option opcodes do not silently acquire basic-CPU behavior.

## Observation and performance

`monitor.ai` renders raw octal PC, IR, PSW, SP, R0-R7, execution phase/mode,
instruction/transition counts, trap vector, pending BR/vector, pending power
event, and console-control state. Mnemonic translation is intentionally outside
the hot processor state.

The Cut 4 performance witness is `cut4_perf_loop.ai`, a 514-instruction
register/branch workload. Two semantics-preserving optimizations were admitted:
octal constants are parsed once at module load, and disabled observers do not
construct observation payloads. The same CPU/UNIBUS state transitions remain
visible.

## Focused certification

Cut 4 focused suites cover foundation/register/PSW behavior, addressing, ALU,
instruction execution, processor state/traps, interrupts and trace, fixed stack
limit, machine integration, invariants, and the performance witness. Earlier
KD11-A console-control and machine console-integration suites remain part of the
regression gate.

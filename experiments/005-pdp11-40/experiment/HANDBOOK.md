# Experiment 005 hardware handbooks and invariants

Every admitted PDP-11/40 hardware component owns a directory under `experiment/`.
Its `README.md` is the durable local **handbook** for that reconstructed black
box. The handbook is not a substitute for DEC documentation; it records the
DEC-derived contract implemented by Experiment 005.

Each component handbook must identify:

1. hardware identity and role;
2. controlling DEC authority;
3. configuration admitted by the experiment;
4. black-box inputs, outputs, state, and probes;
5. state-machine realization and named functional ports;
6. architecturally visible behavior;
7. explicit invariants;
8. observation/monitor surface;
9. non-goals and deferred ownership;
10. focused certification evidence.

The current handbooks are:

```text
ky11_d/README.md       KY11-D programmer's console
kd11_a/README.md       KD11-A processor control/execution surface by admitted cut
unibus/README.md       semantic UNIBUS
core_memory/README.md  PDP-11/40 core-memory subsystem
power_system/README.md  861 / H742 cabinet power system
kw11_l/README.md       KW11-L line time clock
kl11/README.md         KL11 teletype control
kt11_d/README.md        KT11-D memory management option
rk11/README.md          RK11-D controller / RK05 DECpack drive
timing/README.md        DEC-derived virtual-time contract (non-hardware machine service)
```

Later hardware cuts add their handbook before implementation is admitted.

## Invariant policy

Invariants are part of the component contract, not comments added after the
implementation. They are classified as:

```text
local       internal state relationships of one black box
interface   truths at a named component boundary
machine     truths that must hold across the reconstructed machine
```

Where practical, invariants are executable in a component `invariants.ai` and
are exercised by focused certification. Some machine-wide ownership invariants
remain integration tests when no useful component-local predicate exists.

Examples already controlling the machine include:

- KY11-D does not own R(ADRSC), processor sequencing, or UNIBUS transactions;
- KD11-A, not KY11-D, owns future console-generated DATI/DATO requests;
- UNIBUS transaction phases determine legal MSYN/SSYN combinations;
- UNIBUS attachments do not overlap and address translation never occurs in the
  bus;
- core memory accepts physical addresses only, preserves the non-addressed byte
  on DATOB, and may discharge a DATIP pause only with DATO/DATOB to the accessed
  word;
- observation/probes never participate in semantic control.
- viewer terminals launched for a supervisor session do not outlive that
  supervisor after orderly shutdown;
- background workspace tabs are presentation-inert: only foreground or detached
  views render/publish snapshots;
- H742 power-down asserts AC LO before DC LO, while power-up clears DC LO before
  AC LO; LOCK changes console authority without removing logic power;
- KW11-L INIT clears IE and sets MON, line pulses set MON, BR6/vector 000100 is
  requested only when enabled, and interrupt acknowledgement does not clear MON;
- KL11 RX/TX completion is scheduled on machine time and its standard BR4/vector
  paths remain independent;
- KT11-D is processor-internal: ordinary processor references are relocated only
  when enabled, maintenance mode applies only to final destination references,
  and UNIBUS DMA remains physical;
- RK11-D owns its `777400..777416` controller register block, schedules RK05
  mechanical completion on machine time, and performs data transfer only after
  winning NPR; DMA addresses remain 18-bit physical UNIBUS addresses.

## Common state-machine architecture

Stateful hardware should expose the computational relationship directly:

```text
current state + event
    -> next state + result / effects
```

Mutable wrappers read current state, invoke the mostly pure transition relation,
apply returned state/effects, and emit observation. Large physical storage may
remain wrapper-owned when copying it would obscure the architecture, provided
all semantic mutations are returned explicitly by the pure transition relation.

Presentation invariants:

- The interactive device workspace has no periodic presentation polling; view
  publication follows operator actions or real machine progress.
- On the KY11-D view, command input is admitted only while the processor is
  halted. The fixed panel cannot be displaced by command history; on 80x24 the
  history/prompt viewport is limited to the bottom five rows.

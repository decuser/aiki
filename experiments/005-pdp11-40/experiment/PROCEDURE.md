# Procedure — Experiment 005 Cut 1: KY11-D / KD11-A Console Control

## Question

Can Aiki represent the PDP-11/40 KY11-D programmer's console and the
console-control surface of the KD11-A as separate, observable state machines
without admitting CPU execution, core memory, or UNIBUS behavior ahead of their
serial cuts?

## Authority

The controlling hardware contract is derived from DEC documentation, primarily
DEC-11-H40SA-B-D, *PDP-11/40,-11/35 (21 inch chassis) System Manual*, with the
1972 PDP-11/40 Processor Handbook and the selected UNIBUS manuals used where the
console interacts with processor or bus semantics. Experiment 004 is historical
evidence only and is not an implementation or test source for this experiment.

## Cut 1 architecture

The reconstructed components are separate black boxes:

```text
KY11-D programmer's console
    | direct console/control interface
    v
KD11-A console-control surface
    |
    +-- future UNIBUS operation       Cut 2 / later integration
    +-- future instruction execution Cut 4
```

Each module declares inputs, outputs, state, and probes. State transitions are
explicit and mostly pure:

```text
current state + event -> next state + result
```

Mutable wrappers apply returned state and emit structured observation.
Observation must not affect semantics.

## Run

Make sure the Aiki executable under test is on `PATH`, then from this directory
run:

```sh
./run.sh
```

The runner records `command -v aiki` and `aiki -v`, executes all focused Cut 1
tests, and performs a noninteractive visible-console acceptance. The complete
transcript is written to a timestamped file under `../results/` while also being
displayed.

## Focused tests

The runner executes:

```sh
aiki test ky11_d/ky11_d_test.ai
aiki test kd11_a/kd11_a_control_test.ai
aiki test console_integration_test.ai
```

Expected current counts are:

```text
KY11-D              16/16 PASS
KD11-A control      26/26 PASS
integration         18/18 PASS
```

The tests cover pure transitions as well as wired behavior. In particular they
require that observers are not transition inputs and that missing later-cut
components remain explicit dependencies.

## Visible-console acceptance

The runner feeds a small operator sequence to `main.ai`:

```text
sw 1000
load
exam
halt
cont
quit
```

The acceptance requires a visible KY11-D panel, octal Switch/ADDRESS state, an
EXAM dependency on the absent UNIBUS, and a HALT+CONT single-instruction
dependency on the not-yet-implemented KD11-A execution engine. It must not fake
memory, bus, or CPU execution.

For interactive use:

```sh
aiki main.ai
```

Type `help` at the `KY11-D>` prompt.

## Repository gate

Focused experiment evidence does not gate the cut by itself. From the repository
root, Cut 1 requires:

```sh
make fmt
make lint
make validate
make historycheck
```

`make validate` includes tree integrity, Go tests, Aiki tests, architectural
invariants, and smoke/engine checks. Cut 1 remains `ACTIVE` until the complete
repository gate succeeds.

## Interactive supervisor and device workspace

Run the emulator supervisor from the repository root:

```sh
experiments/005-pdp11-40/experiment/aiki-pdp.sh
```

By default it opens a tabbed device workspace with KY11-D selected. Set
`AIKI_PDP_AUTOVIEW=0` for a supervisor-only/headless start. Supervisor commands
include `status`, `break`, `quit`, `views`, `view DEVICE`, `detach DEVICE`, and
`console COMMAND`; `^T`, `^C`, and `^D` are host-key equivalents for status,
break, and quit. Command history is persisted under the user's Aiki state path.

Within the workspace, Tab selects the next device, Shift-Tab selects the previous
device, and `^O` detaches (moves) the selected device into its own window. The
detached device is removed from the workspace tab set. In a detached instrument,
`^O` reattaches the view to the originating workspace and `^Q` closes + reattaches,
so an admitted view is never orphaned. Workspace tabs use compact `[name]` chrome,
wrap to a second row when needed, and display-only instruments receive all remaining
terminal rows. `^Q` closes the workspace.
KY11-D is interactive; current non-console views are output-only and redraw in place.


## Cut 2 — semantic UNIBUS

Cut 2 adds `unibus/` as a first-class device while leaving KY11-D -> KD11-A ->
UNIBUS integration blocked until the processor cut owns the real microoperation.
The controlling local contract is `unibus/README.md`.

Focused certification:

```sh
aiki test unibus/unibus_test.ai
```

The synthetic suite certifies the four transfer types, explicit MSYN/SSYN phases,
master-supplied timeout, DATIP follow-up obligation, 18-bit bounds, ordered fabric
and INIT broadcast, NPR/BR arbitration, observation neutrality, and admission of
the `[UNIBUS]` tab/detached device view. No core or peripheral fixture is used.

For the entire experiment:

```sh
aiki test ./...
./run.sh
```

## Cut 3 — core memory

Cut 3 admits configurable PDP-11/40 core memory in legal 8K-word increments as
the first real UNIBUS slave. The ordinary experiment configuration starts with
32K words, but installed core is a machine property rather than an architectural
constant. The controlling local handbook is
`core_memory/README.md`; the experiment-wide handbook/invariant policy is
`HANDBOOK.md`.

The memory implementation preserves the established state-machine architecture:

```text
control state + bus event + addressed current word
    -> next control state + slave response + explicit storage effects
```

Focused certification:

```sh
aiki test experiments/005-pdp11-40/experiment/core_memory/core_memory_test.ai
```

The UNIBUS suite also now certifies executable transaction/fabric/arbitration
invariants and functional attachment ports.

The experiment runner intentionally executes from the **repository root**. The
current Aiki alpha's module resolution is cwd-sensitive for this tree; running
the same test walk from inside the experiment directory is not authoritative.

### Visible Cut 3 operation

Run the supervisor from repository root:

```sh
experiments/005-pdp11-40/experiment/aiki-pdp.sh
```

The tabbed workspace now includes `memory`. Tab to `[unibus]` and `[memory]`
while issuing these modern supervisor diagnostics in the supervisor terminal:

```text
bus dato 000100 012345
bus dati 000100
bus datob 000101 000077
bus dati 000100
bus datip 000100
bus dato 000100 000001
```

These commands exercise the admitted UNIBUS/core-memory path using a synthetic
`:diagnostic` bus master. They are deliberately not KD11-A execution and do not
make KY11-D EXAM/DEP work ahead of Cut 4.

Expected visible behavior includes the core-memory attachment among the admitted
UNIBUS devices, moving DATI/DATIP/DATO/DATOB counters, and—under the ordinary
32K configuration—a memory monitor showing 32K words,
`000000-177777`, last cycle/address/data, read/write counts, and an explicit
DATIP pause between the DATIP and following DATO.


## Workspace UX reconciliation

The device workspace uses compact `[name]` tabs with no redundant title line.
Tabs wrap to a second row as the admitted device set grows. `Tab` and
`Shift-Tab` traverse forward/backward. `^O` moves the selected view into a
detached instrument; `^O` there reattaches it. Display-only instruments receive
all terminal rows remaining after actual chrome rather than a fixed 19-line
body, and their terminal cursor is hidden.

## Cut 11 — RK11-D / RK05 operator acceptance

Start the normal supervisor and select `[rk11]`:

```sh
experiments/005-pdp11-40/experiment/run.sh
```

At the supervisor:

```text
rk help
load rk-read
console enable
console cont
```

`load rk-read` creates/attaches a temporary RK05 pack, seeds the addressed sector
with known words, and loads a real PDP-11 witness at `001000`. The guest writes
RKWC/RKBA/RKDA/RKCS and then HALTs. Leave the processor halted: the RK05/RK11
operation continues on machine virtual time, wins NPR, and completes DMA without
a CPU-spin or monitor shortcut.

After completion:

```text
rk mem
rk status
```

Expected memory evidence is:

```text
002000 012345
002002 076543
002004 000777
002006 177000
```

The `[rk11]` panel should be READY/not ACTIVE, RKER should be clear, function
READ visible, and READS/BYTES IN advanced. This proves guest register programming
→ scheduled RK05 operation → NPR arbitration → 18-bit physical UNIBUS DMA →
installed core. Installed memory size is independent of the RK11's 18-bit DMA
capability; focused larger-memory fixtures certify successful MEX addressing,
while DMA above installed core certifies guest-visible NXM.

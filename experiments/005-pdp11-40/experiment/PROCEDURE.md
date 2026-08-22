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

Within the workspace, Tab selects the next device, `^O` detaches the selected
view, and `^Q` closes the workspace. KY11-D is interactive; current non-console
views are output-only and redraw in place.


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

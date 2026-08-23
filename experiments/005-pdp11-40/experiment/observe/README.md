# Experiment 005 observation

Observation is orthogonal to machine wiring. Hardware semantics do not depend on
whether an observer is silent or recording.

Cut 1 records immutable structured events emitted by KY11-D and the KD11-A
console-control surface. Human-readable terminal output is a consumer/presentation
concern and is not the event contract.

This follows the repository's existing architectural distinction: observers say
**what happened**; measurement/probe counters say **how much**. Cut 1 needs the
former. Device metrics may be added only when a later cut has a concrete
measurement requirement.

## Viewer lifecycle invariant

The emulator supervisor owns the observer/viewer session lifecycle. A tabbed
workspace or detached monitor launched by `aiki-pdp` is a child presentation
surface for that supervisor session, not an independent shell session.

When `aiki-pdp` exits through `quit`, `^D`, or another orderly shutdown path, it
closes the observer clients and hub. Viewer clients treat connection closure as
termination and exit. `observe/open.sh` must therefore run only the viewer
command in the terminal; it must not replace the exited viewer with an
interactive shell. Consequently, terminal windows opened for workspace or
detached views close when their viewer exits.

Invariant:

```text
supervisor session ended
    -> observer connection closed
    -> viewer process exited
    -> launcher terminal exited
```

## Foreground-view activity invariant

A tab is presentation, not a participant in the machine. A workspace client
subscribes to a set of admitted device names but declares exactly one foreground
view. The supervisor renders and publishes only that foreground view. Switching
tabs changes the active view and causes one fresh current-state snapshot; hidden
tabs do not poll, format, redraw, or accumulate independent renderer work.

Detaching is a presentation ownership move. `^O` launches a separate one-view
client for the selected device and removes that device from the originating
workspace tab set. The workspace activates the next remaining tab; if the last
tab is detached, the workspace exits and the detached viewer remains. Multiple
detached/foreground clients may therefore observe multiple devices concurrently
without leaving duplicate or empty tabs behind.

Snapshot viewers use current public machine state and do not require raw observer
event recording. The normal `aiki-pdp` machine therefore starts with a silent
observer; future dtrace-style capture must be explicitly enabled by a trace
consumer. This keeps observation allocation out of the normal CPU hot path.

### Event-driven workspace

Workspace presentation is notice-driven. The supervisor does not run a periodic
250 ms view-publishing timer. Operator commands publish their resulting machine state. During native RUN,
hardware/device events remain exact but presentation snapshots are coalesced to
a 50 ms host refresh cadence so high-rate KL11 output cannot turn terminal
redrawing into an execution bottleneck. The workspace blocks on terminal input
and observer messages between publications.

A tab switch is an atomic subscription move: the previously foregrounded device
is no longer active for that client, and the new foreground device receives one
fresh current snapshot. Detached viewers are separate one-device subscriptions.
Thus a hidden, nondetached tab causes no rendering or network publication work.

## Device-instrument presentation (Cut 6)

Hardware views follow physical role rather than a common dashboard template.
KY11-D is an operator console and therefore owns its panel prompt and visible
text cursor. KD11-A, UNIBUS, core memory, the 861/H742 power system, KW11-L, and
KL11 are observation-only instruments; they do not acquire fictional command
prompts or insertion cursors. Machine-facing values
remain octal. Rune lamps are presentation-only and are never inputs to execution.

The 80x24 workspace remains the minimum presentation target. Instrument bodies
fit inside the fixed upper region; the lower command/history viewport belongs to
KY11-D only when that view is foreground and the processor is halted.


### Workspace navigation

`Tab` advances to the next remaining workspace view and `Shift-Tab` moves to the
previous view, wrapping at either end. `^O` detaches (moves) the selected view;
`^Q` closes the workspace. Detached viewers render only their requested device
snapshot and ignore workspace-only protocol records such as `console\t0`.

### Compact workspace chrome and reattachment

The workspace has no redundant title banner. Device tabs render compactly as
`[name]` and wrap to a second row when the terminal width requires it. Display-
only instruments receive every remaining terminal row except tab/separator and
footer chrome; the older 19-line panel ceiling is not a layout contract.

`^O` moves the active tab into a detached window. A detached instrument retains
its helper line and `^O` returns the view to the originating multi-view workspace
(as the active tab). `^Q` closes the detached window and also returns the view so
an admitted device view is never orphaned. Tab/Shift-Tab traversal remains linear
across wrapped rows.

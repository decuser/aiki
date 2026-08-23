# Experiment 005 — PDP-11/40 Reconstruction

Experiment 005 is a clean reconstruction from DEC documentation.

Controlling proposal:

```text
proposals/active/pdp11-40-reconstruction-005.md
```

Current state: Cuts 1–8 and the machine virtual-time/event reconciliation are
`GATED`. Cuts 9 (KL11) and 10 (KT11-D) have complete carried-forward
implementation/operator evidence. The workspace UX reconciliation and Cut 11
(RK11-D/RK05) are `ACTIVE` pending the current user `make validate` repository
gate. Cut 11 includes timed NPR DMA, BR5/vector 000220, configurable-memory/MEX
coverage, live `[rk11]` instrumentation, and a real guest-programmed disk-read
witness.

Experiment 004 remains frozen historical evidence under
`experiments/004-v6-emulator/`. Do not copy, import, mechanically adapt, symlink,
or share PDP-11-specific implementation from it into this experiment. Every
behavior and test admitted here must be re-derived from the controlling DEC
manuals.

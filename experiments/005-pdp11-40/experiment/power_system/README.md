# 861 / H742 PDP-11/40 power system handbook

## Identity and authority

Experiment 005 reconstructs the PDP-11/40 cabinet power path as a first-class
black box: the 861 Power Controller plus H742 Power Supply/control board. The
controlling authority is DEC, *PDP-11/40,-11/35 (21 inch chassis) System Manual*,
Chapter 6, especially 6.4.1-6.4.2.3, cross-checked with the *PDP-11/40 Processor
Handbook* power-failure and console sections.

## Role and configuration

The front-panel three-position POWER switch is `OFF / POWER / LOCK`. POWER and
LOCK both leave electrical power on; LOCK disables the programmer-console
control switches while leaving the Switch Register functional. The power system,
not KD11-A, owns the cabinet power state and AC LO/DC LO generation.

The semantic path is:

```text
KY11-D/front-panel POWER switch
        -> 861 / H742 power system
        -> UNIBUS AC LO / DC LO / INIT
        -> KD11-A power-fail/restart input
```

## State machine

Analog regulator and RC behavior is not simulated. The architecturally visible
ordering is explicit and steppable:

```text
:on
  -- OFF --> :powering_down   AC LO asserted, DC LO clear
  -- step -> :off             AC LO asserted, DC LO asserted

:off
  -- POWER/LOCK --> :powering_up   DC LO clears first, AC LO remains asserted
  -- step       --> :on            AC LO clears, power-up event occurs
```

DEC specifies AC LO before DC LO on power-down, and DC LO clearing before AC LO
on power-up. AC LO initiates the processor power-fail/power-up sequences; DC LO
is also used to cause INIT and to inhibit core-memory operation. Experiment 005
preserves the signal ordering without inventing host wall-clock timing.

## Inputs

- physical POWER switch position: `:off`, `:power`, `:lock`;
- semantic `advance` used to inspect the documented signal sequence.

## Outputs

- logic-power state;
- UNIBUS AC LO;
- UNIBUS DC LO;
- INIT state during loss/restoration;
- KD11-A `:fail` / `:restore` power events at the AC LO edges.

## Invariants

- `:on`: AC LO clear, DC LO clear, logic power present;
- `:powering_down`: AC LO asserted while DC LO is still clear;
- `:off`: AC LO and DC LO asserted, logic power absent;
- `:powering_up`: DC LO is clear while AC LO remains asserted;
- LOCK changes console authority, not electrical power;
- observation is neutral and cannot pace the power state machine.

## Observation

The `[power]` workspace/detached view shows switch, semantic phase, logic-power,
AC LO, DC LO, and transition count. Presentation is not part of power behavior.

## Deferred/non-goals

- no analog voltage/regulator simulation;
- no arbitrary host-time delay is used to stand in for the documented power
  timing;
- KW11-L consumes the admitted line-frequency timing relation in Cut 8; analog
  waveform/threshold-detector realization remains outside the power model;
- peripheral-specific remote-power behavior is admitted with those devices.

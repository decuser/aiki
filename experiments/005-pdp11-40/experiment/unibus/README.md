# UNIBUS — Experiment 005 Cut 2

Status: ACTIVE

This directory reconstructs the PDP-11 UNIBUS as a semantic machine component.
DEC documentation is authoritative; SIMH and Experiment 004 may corroborate or
inspire implementation technique but do not define behavior.

## Black-box contract

Identity: the 18-bit, asynchronous, interlocked PDP-11 UNIBUS.

Inputs include master data-transfer requests, slave acknowledgements/releases,
master-supplied timeout events, ordered attachment declarations, bus requests,
grants/acknowledgements, INIT, AC LO and DC LO.

Outputs include explicit DATI/DATIP/DATO/DATOB transaction results, attachment
selection and broadcast effects, arbitration/grant effects, and read-only
structured status/probes.

State is explicit and transition-driven. Transaction and arbitration machinery
are pure relations of `state + event -> next state + result/effects`. Mutable
wrappers only apply returned state and emit observation.

Architectural rules admitted in Cut 2:

- A<17:00> is an 18-bit physical address. CPU 16-to-18-bit projection and
  KT11-D translation are outside UNIBUS.
- DATI, DATIP, DATO and DATOB remain distinct public transactions.
- MSYN/SSYN handshaking is explicit and interlocked; host nanosecond timing is
  not simulated.
- DATIP creates an in-modify-out obligation. The same master retains control
  and must next perform DATO or DATOB.
- A missing slave leaves the transaction waiting for SSYN until the initiating
  master supplies a timeout event. UNIBUS has no host wall-clock timeout.
- Attachments are ordered. Address ranges may not overlap. INIT is broadcast,
  not address decoded.
- NPR is distinct from BR and has highest request priority; BR priority is
  BR7 > BR6 > BR5 > BR4. Equal-priority requests resolve to the nearest
  attachment (lowest attachment order).
- Grant/SACK/BBSY acquisition is represented explicitly.
- AC LO and DC LO are represented signals only in this cut; processor and
  power-supply consequences belong to later components.
- Observation is orthogonal and may not affect transition results.

Cut 2 contains no core memory, complete KD11-A execution, KT11-D, RK11-D,
TM11, KL11, or other peripheral implementation. KY11-D EXAM/DEP remain stopped
at the KD11-A-to-UNIBUS integration boundary until the processor cut owns that
microoperation.

## Functional attachment ports

Cut 3 adds a wrapper-owned functional-port registry beside the pure fabric
metadata. `attach_device` first admits an ordered non-overlapping range into the
fabric, then associates that attachment identity with a callable slave port.
`service` asks the selected port to respond to the currently asserted cycle. A
missing address remains `waiting_ssyn`; it is never converted into a timeout by
UNIBUS itself.

The first real port is the 32K-word core-memory subsystem at physical
`000000-177777`.

## Executable invariants

`invariants.ai` certifies the local bus relationships, including:

- `idle` => MSYN clear and SSYN clear;
- `waiting_ssyn` => MSYN asserted and SSYN clear;
- `slave_acknowledged` => MSYN and SSYN asserted;
- `master_released` => MSYN clear and SSYN asserted;
- admitted attachment ranges are valid and non-overlapping;
- idle arbitration retains no grantee/level and active arbitration has both.

`unibus_test.ai` exercises these predicates across real transitions. Interface
and machine invariants, including physical-address ownership and observer
neutrality, remain part of the same focused suite.

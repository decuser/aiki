# KL11 Teletype Control handbook

Status: **Cut 9 ACTIVE / focused evidence passes; repository gate pending**.

This directory reconstructs the DEC KL11 Teletype Control as the PDP-11/40
console terminal interface. The controlling authority is DEC's *KL11 Teletype
Control Manual* (DEC-11-HR4C-D, 1971). The PDP-11 peripherals handbook and
processor handbook cross-check standard addresses, vectors, and BR priority.
UNIX V6 is acceptance evidence, not the device specification.

## Identity and role

KL11 converts UNIBUS parallel bytes to the serial stream used by the Teletype
transmitter and converts keyboard/reader serial input back to parallel bytes.
Experiment 005 models the programmer-visible controller behavior and documented
serial completion points; it does not model analog current-loop electronics or
individual shift-register electrical transitions.

## Configuration and programmer interface

```text
TKS receiver status       777560
TKB receiver buffer       777562
TPS transmitter status    777564
TPB transmitter buffer    777566
receiver vector            000060
transmitter vector         000064
priority                    BR4
same-level precedence       receiver before transmitter
```

Relevant bits:

```text
TKS bit 11   BUSY
TKS bit 07   DONE
TKS bit 06   interrupt enable
TKS bit 00   reader enable
TPS bit 07   READY
TPS bit 06   interrupt enable
TPS bit 02   MAINT
```

INIT clears receiver/transmitter interrupt enables, clears receiver
DONE/BUSY/reader-enable state, clears MAINT, and establishes transmitter READY.
Reading TKB clears receiver DONE/request. Loading TPB clears READY and begins a
transmit operation. READY completion with IE asserted requests transmitter BR4;
receiver DONE with IE asserted requests receiver BR4.

## Timing and machine scheduler

KL11 is a client of the machine-owned virtual-time scheduler established at the
Cut-7/8 timing gate. It never waits on host wall time.

The modeled console is the standard 110-baud KL11/Teletype configuration. The
receiver DONE point is modeled at 77.3 ms guest time after a start bit. The
transmitter READY point is modeled at 81.8 ms guest time after TPB load; the DEC
manual separately describes the complete 11-bit serial transfer as approximately
100 ms. This distinction preserves the programmer-visible READY event rather
than making software wait for unobservable trailing serial completion.

```text
host input accepted at guest time G
    -> schedule RX_DONE at G + 77.3 ms

TPB loaded at guest time G
    -> READY clears
    -> schedule TX_DONE/READY at G + 81.8 ms
```

FAST execution is bounded by the next machine event horizon. A KL11 completion
that becomes due during a FAST quantum is processed before the CPU is allowed to
execute beyond the corresponding architectural instruction boundary.

## UNIBUS and interrupt behavior

KL11 is attached as one four-register UNIBUS device. CPU-visible 16-bit I/O-page
addresses 177560..177566 project through KD11-A to physical UNIBUS addresses
777560..777566.

Receiver and transmitter interrupt requests are independent BR4 sources. When
both are pending, receiver is admitted first because DEC places it electrically
closer to the processor on BG4. Standard vectors are 000060 and 000064.

INIT reaches KL11 through the reusable UNIBUS INIT broadcast boundary. Device
code does not bypass the bus to reach KD11-A.

## State-machine boundary

`state_machine.ai` owns the transition relation:

```text
current KL11 state + input event -> next state + result + effects
```

`kl11.ai` is the mutable black-box wrapper. Its effects are limited to scheduled
machine events, interrupt requests, host-visible transmitted-byte output, and
observation records.

State includes receiver BUSY/DONE/IE/data/request, transmitter READY/IE/data/
request, maintenance mode, character counters, and queued transmitted bytes.

## Maintenance mode

Setting TPS MAINT feeds transmitter serial output into receiver input as DEC's
closed-loop maintenance path. Loading TPB in MAINT schedules both transmitter
and receiver completion from the same byte using the documented receiver and
transmitter timing points.

## Observation and operation

The `kl11` instrument tab is part of the standard Experiment 005 workspace. It
shows raw octal register assignments and values, RX BUSY/DONE/IE/request, TX
READY/IE/request/MAINT, byte buffers, and cumulative RX/TX counts.

The supervisor exposes diagnostic host injection without pretending it is a
hardware control:

```text
kl rx 101       inject octal byte 101 ('A') at current guest time
kl status       print the same KL11 instrument state
kl output       show bytes that have completed transmission
view kl11       open the KL11 tab
```

Host injection timestamps the external byte at the machine's current guest time;
completion remains a scheduled KL11 event. Presentation never advances the
device.

## Demonstrated guest path

`integration_test.ai` deposits a real PDP-11 polling echo loop using only the
standard KL11 register addresses. A host byte is completed on virtual time, the
guest tests TKS, reads TKB (clearing DONE), tests TPS, writes TPB, and the
scheduled transmitter completion emits the same byte. This is a CPU -> UNIBUS ->
KL11 -> scheduler -> KL11 -> host-output path, not a monitor shortcut.

The same integration test guards an Aiki-specific defect discovered by the live
witness: an address parity expression had been written as if arithmetic
precedence existed. Aiki's strict left-to-right evaluation caused even KL11
register reads to be projected as high-byte reads and made the guest poll
forever. The helper now groups the arithmetic explicitly and the regression
checks the TKS value through the actual bus interface.

## Invariants

- receiver request requires DONE and receiver IE;
- transmitter request requires READY and transmitter IE;
- both data buffers remain one byte;
- standard addresses/vectors/BR4 remain fixed;
- receiver wins simultaneous same-level requests;
- INIT is delivered through UNIBUS;
- RX/TX completion is guest-time scheduled, never host-slept;
- observer/view activity cannot affect device state or timing.

## Operator acceptance path

The interactive supervisor provides a hardware-path demonstration that does not
require a guest program and deliberately leaves KD11-A halted. Type `kl help`
for the same sequence at the prompt.

1. Open the `kl11` instrument view. Initially RX BUSY/DONE are clear and TX
   READY is set.
2. `kl rx 101` injects octal 101 (`A`) from the simulated teletype into the
   KL11 receiver. RX BUSY sets while the documented receive interval elapses.
   Autonomous machine time continues while KD11-A is halted; BUSY then clears,
   DONE sets, TKB becomes 101, and the receive character count increments.
3. `bus dati 777562` reads TKB through the diagnostic UNIBUS path exactly as a
   processor DATI would observe it. The value is `000101`, and reading TKB
   clears RX DONE.
4. `bus dato 777566 000101` writes `A` to TPB from the PDP-11 side. TX READY
   clears during the modeled transmission interval and sets again on
   completion.
5. `kl output` reports `OUTPUT  101 'A'`. Octal is canonical for the machine-facing byte; the character is a human-readable annotation.

The supervisor also distinguishes preparation from demonstration:

```text
load kl-echo       deposit the one-character guest echo witness and leave it halted
demo kl-echo       run the complete narrated 101 ('A') guest echo demonstration
```

`demo kl-echo` uses the machine scheduler and real guest program: it completes
KL11 receive timing, lets PDP-11 code read TKB and write TPB, halts the CPU, then
lets KL11 transmission complete autonomously.

The visible path is therefore:

```text
simulated teletype -> KL11 RX -> TKB -> UNIBUS
                  -> TPB -> KL11 TX -> simulated teletype output
```

The instrument lamps are observations of device state; they do not drive the
state machine.

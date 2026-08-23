# RK11-D / RK05 handbook

Status: **Cut 11 ACTIVE / repository gate pending**.

This component reconstructs the DEC RK11-D controller and RK05 removable
DECpack drive interface used by UNIX V6. DEC manuals are the behavioral
authority; V6 is acceptance evidence.

## Identity and interface

```text
RKDS  777400   drive status
RKER  777402   error
RKCS  777404   control/status
RKWC  777406   word count
RKBA  777410   current bus address
RKDA  777412   disk address
RKMR  777414   maintenance (address documented; detailed diagnostic semantics deferred)
RKDB  777416   data buffer
vector 000220
priority BR5
data transfer NPR
```

The supplied DEC programming material names the maintenance address but does not define enough diagnostic transition semantics here to reconstruct RKMR without invention. Experiment 005 therefore does not invent RKMR behavior; ordinary UNIX/V6 operation does not depend on it.

An RK05 cartridge presents 203 addressable cylinder numbers in the image model,
two surfaces, 12 sectors per surface, and 256 16-bit words per sector. DEC
specifies 200 normal tracks plus three spares and 1,228,800 words of nominal
data capacity. The host image preserves all 203 cylinder positions as 4,872
512-byte sectors; no guest geometry is invented from host files.

## Function coverage and explicit deferrals

The ordinary controller functions used by software are represented rather than
merely decoded:

- READ and WRITE transfer through NPR and update RKWC/RKBA/MEX/RKDA/RKDB;
- WRITE CHECK reads memory through NPR and compares each word with disk data,
  setting soft error WCE on a mismatch;
- READ CHECK traverses the addressed disk data and controller word/disk-address
  progression without a memory transfer;
- SEEK, DRIVE RESET, and WRITE LOCK retain their documented controller/drive
  state effects in the admitted single-operation model.

The raw RK05 image contains logical sector data only. It does not separately
encode magnetic sector headers or recorded checksum fields. Consequently full
FORMAT header rewrite/readback and injected checksum-error behavior are not
claimed. RKCS FMT is rejected explicitly rather than silently executing as a
normal READ/WRITE, and CSE cannot arise from a canonical raw image absent a
separately represented checksum fault. Multi-drive overlapping SEEK/DRIVE RESET
hardware-poll behavior is also deferred; V6 does not rely on overlapping seeks.
These are visible scope limits, not substitute semantics.

## Timing

The machine event scheduler owns disk completion time. The model uses DEC's
10 ms minimum/one-track positioning floor, approximately 50 ms average and 85
ms maximum seek range through a 0.375 ms/cylinder approximation, 20 ms average
half-rotation, and 11.1 microseconds per transferred word. These delays advance
guest machine time and never sleep the host.

## Transfer path

Guest software programs RKWC, RKBA, RKDA and finally RKCS/GO. The controller
becomes busy and schedules completion. At completion RK11 requests NPR, wins
UNIBUS arbitration, and transfers physical 18-bit bus addresses directly to
core memory. KT11-D translation does not participate in DMA. RKBA rollover
increments RKCS MEX, preserving the 18-bit bus address.

Completion sets READY and, when interrupt enable is set, requests BR5 vector
000220 through normal UNIBUS arbitration. Controller-detected errors remain
guest-visible RK11 state: NXM, WLO, OVR, NXD/NXC/NXS and WCE do not escape as
host-language failures.

## Observation

The `[rk11]` instrument is part of the normal device workspace. It shows all
programmer-visible registers in octal, ACTIVE/IRQ, function, selected drive,
cylinder/surface/sector, attachment/write-lock state, media path, cumulative
read/write byte counts, and lamps for the principal RKCS/RKER error states.
Presentation is read-only.

## Operator acceptance

`rk help` describes the interactive path. `demo rk-read` creates a temporary
RK05 image, seeds sector zero with four known words, attaches it to unit 0, and
loads a real PDP-11 witness at 001000. The guest programs RKWC/RKBA/RKDA/RKCS
and HALTs. The disk then completes autonomously, wins NPR, and deposits:

```text
002000  012345
002002  076543
002004  000777
002006  177000
```

The `[rk11]` tab visibly moves from ACTIVE to READY and increments READS/BYTES
IN. This proves guest -> RK11 registers -> scheduler -> NPR -> UNIBUS -> core
memory rather than a monitor shortcut.

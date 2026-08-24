# Aiki Session History

Consolidated decisions, findings, and architectural outcomes from the AI
working record. Individual session provenance files have been removed from
the repository; this document preserves the durable findings.

Sessions covered: 2026-08-14 through 2026-08-16.

---

## Profiling and computational visibility (2026-08-14)

- Two-view profiling architecture: deterministic Aiki semantic counts (what
  computation occurred) plus sampled Go substrate costs (what the host did to
  realize it). The two are correlated at the HAL boundary via pprof labels but
  never collapsed into a synthetic cost.
- Attribution can distort the computation it observes. Source-line caching in
  environments was required to prevent the profiler from dominating its own
  allocation measurements.
- Profiling exposed a concurrency correctness bug: spawned execution shared
  mutable call-stack state with the parent through environment chains. Fixed by
  splitting `NewCallEnv` (lexical bindings from definition, dynamic state from
  caller) and `NewIsolatedEnclosedEnv` for spawn.
- Channel send accounting requires a happens-before rule: send is counted before
  the handoff so a receiver's profile view is consistent.
- Go allocation profiles do not retain Aiki pprof labels. Allocation support is
  deliberately split between measured interval totals and Go hotspots.
- `Store` is an explicit exception to spawn isolation (sync.RWMutex, shareable
  via closure capture). Documented, not a defect.

## Code review and designer isolation (2026-08-14)

- Designer isolation is constitutive, not a deficit. Not reading the Go
  implementation mirrors the language's own commitments (exact rationals
  eliminate hidden numeric state; isolated spawn eliminates hidden coupling).
  The designer's confusion is diagnostic signal, not a knowledge gap.
- The executable documentation conformance suite is what makes isolation
  rigorous rather than aspirational.
- `value` importing `engine` for profiling types creates a dependency direction
  the designer is tracking.

## Paper review: "Beyond Effective Use" MISQ rejection (2026-08-14)

- EIC desk rejection contained a categorical mismatch: assigned Theory
  Development, prescribed Theory-Generative Research Synthesis method.
- One substantive finding survives: Section 7 (Capability Concealment) is
  asserted rather than evidenced, and the strongest cited study (Brynjolfsson
  et al.) is a counterexample at a load-bearing point.
- The self-citation dependency (Senn 2026 for K ≠ K′) is a venue vulnerability.

## Distribution integrity: treecheck (2026-08-14)

- `aiki treecheck` detects files with no recognized structural disposition.
  Infers common relationships aggressively; keeps intentional standalone
  material explicit in a small exception file.
- First run found eight real stale artifacts without broad false positives.

## Provenance repair (2026-08-14)

- Git history discontinuity from repository restart was repaired by joining the
  historical and current repositories as one lineage. Abandoned refactor
  experiments preserved as side branches. Colliding pre-restart tags namespaced
  under `pre-restart/`.

## Alpha release prep (2026-08-14)

- Authorship boundary formalized: Will Senn retains design authority. AI
  produces implementation under that authority. AI output has no authority
  merely because it was generated.
- Publication hygiene completed: historical debugging artifacts removed from
  reachable history, no secrets/credentials/personal paths in tracked content.

## Grammar as sole syntax authority (2026-08-14)

- D2: Newline policy remains behavior-preserving while grammar analysis is made
  explicit. `grammar.ebnfx` now declares the newline token, preceding token
  classes that trigger termination, and delimiter pairs that suppress it.
- `}` can end a complete expression (function literal is a primary) but is not
  a newline-completion token. A function literal can therefore continue as a
  call across a newline. This is a deliberate design choice, not an accident.
- Evaluator validation closes bidirectionally over 32 productions with dead
  handler detection. Formatter coverage is explicit with six parent-handled
  cases; unknown leaves cannot be silently dropped. BINOP membership is owned
  by syntax with bidirectional checking.
- `AMBIGUOUS = ( [ -` and the derived overblocked set
  `* + . / < <= > >= and or |>` are now executable analysis results.

## Negative-fixture tooling (2026-08-14)

- `# @negative parse` declares intent; smoke gold is evidence. Smoke checks
  the two bidirectionally.
- Parse-negative specimens are scoped to `*_smoke.ai` fixtures only; the same
  marker in ordinary source is an error.
- Recursive fmt/lint traverse past individual malformed files and accumulate
  errors. CLI dispatch propagates integer subcommand statuses.
- Lint module resolution for public package names was replaced with
  `ModuleRegistry` resolution, fixing a hand-written filesystem heuristic.

## Centralized grammar analysis (2026-08-15)

- D3: "Parse once. Derive shared structural facts once. Consume everywhere."
  Grammar package owns one cached analysis; consumers use it instead of
  independently traversing grammar expressions.
- Grammars are analyzed once at load. Tests that mutate a grammar must call
  `Reanalyze()` explicitly.

## Post-grammar hardening (2026-08-15)

- Parser newline suppression tracks expected closing delimiters instead of one
  aggregate depth. Stray closers cannot drive depth negative.
- Cached newline analysis is an optional diagnostic refinement, not a parse
  prerequisite. Unavailability is observable rather than silently degraded.
- Audit findings ledger (`docs/audit-findings.md`) uses stable `AF-###`
  identifiers with explicit dispositions.

## Relocatable release distribution (2026-08-15)

- The executable identifies its own distribution. Grammar and prelude are
  embedded; shipped modules resolve relative to the executable.
- Named-package discovery does not scan the process working directory. Installed
  Aiki uses executable-relative `lib/` and `vendor/`; development uses explicit
  `./lib` and `./vendor`; user packages live under `~/.aiki/lib`.
- `make dist` produces an unpacked distribution and archive. `make distcheck`
  tests the archive from an unrelated directory.

## Self-description and language services (2026-08-15)

- Independent Aiki front end (lexer, normalizer, parser) written without Go
  front-end facilities. Grammar reader derives lexical and newline policy facts
  from `grammar.ebnfx`.
- `equal()` is atomic and non-structural for lists. The then-current
  non-short-circuit behavior of `and`/`or` was discovered by running code, not
  inferred; this later became D4 and was corrected on 2026-08-16.
- `to_symbol("foo")` and `shaped(:point, [1,2])` were added to close a
  value-model sufficiency gap found by self-hosting.
- Self-hosted module loading delegates host `import()` only for platform
  effects; Aiki-source modules are loaded end-to-end by the self-host
  interpreter.
- `[@error, ...]` is a recoverable value, not an evaluator halt. The self-host
  evaluator uses private `:self_fault` for its own halting propagation.
- Three editor clients (Xed, nvi, VS Code) confirmed the LSP adapter model.
  Desktop editor PATH is not evidence of the editor's PATH.
- Full self-interpretation succeeded: Go runs Aiki interpreter; that runs
  another Aiki interpreter; the inner program `1 + 2 * 3` returns `9`.
  Performance was unlocked by rune snapshotting and lexical dispatch cleanup,
  not by architectural change.

## Experiment framework (2026-08-15)

- Experiments separate procedure, observation, and interpretation in the
  filesystem. This makes it harder to rewrite expectations after seeing results.
- Sequence identity comes from the distribution; creation occurs out of tree.
  Promotion is manual.

## Thompson 7094 regex reconstruction (2026-08-15 through 2026-08-16)

- Machine → paper → compiler: the narrative is deliberately sequential.
  The emulator required no language extension.
- Historical discrepancy in Thompson 1968: the printed final listing sends
  location 4 to `CODE+13`, but the compiler source overwrites that to
  `CODE+16`. The reconstruction independently confirms `CODE+16` by executing
  the compiler's own logic. Both variants are preserved as evidence.
- The test runner initially ran `*_test.ai` as ordinary programs rather than
  through `aiki test`. Aiki assertions accumulate without failing unless the
  test command reports them. This was a genuine gate defect, not a test defect.
- Aiki's left-to-right evaluation and then-eager `and`/`or` behavior produced
  several compiler bugs during reconstruction (e.g., `i < length(xs) - 1`
  evaluates as `(i < length(xs)) - 1`). These were language-semantics findings,
  not machine-semantics findings. The `and`/`or` portion was later corrected by
  D4.
- Phase IV added the operator monitor with octal presentation, disassembly,
  Thompson-specific views, and replayable command files.

## HAL redesign (2026-08-16)

- 117 registered primitives classified into five architectural roles: host
  capabilities, language/evaluator intrinsics, native/value primitives,
  native/FFI library providers, runtime/tooling services.
- Three-name invariant at every host crossing: Aiki name (meaning), HAL name
  (contract), substrate name (realization/provenance).
- Capability domains within the HAL (file, process, env, time), not a new
  architectural layer.
- Authority separated from scope: `AuthorityForSource` grants per-source
  bindings translated to canonical HAL identities. Filesystem path bootstraps
  trust but does not define it.
- Spawn authority defect identified and targeted: `NewIsolatedEnclosedEnv`
  inherits `ScopePrelude`, potentially exposing raw `_` primitives to
  user-spawned code.
- Runtime ownership: args, env, cwd, I/O, RNG, file reader caches, module
  registry, test state, and REPL environment are all runtime-scoped. Working
  directory is runtime-owned (does not mutate OS process cwd).
- Canvas narrowed from 17 individual primitives to `HAL.canvas.open`,
  `HAL.canvas.command`, plus resource accessors.
- Host-backed channel endpoints (not a new Transport type) are the candidate
  for future Canvas event integration. Evidence: `time.after` already creates
  host-produced receive-only channels that work with ordinary `select`.
- Programmer-facing surface added: `file.stat`, `file.rename`, `file.mkdir`,
  `file.mkdir_all`, `file.remove_all`, `file.temp`, `file.temp_dir`,
  `file.copy`, `file.size`; `path` module (pure Aiki except `separator` and
  `cwd`); `system.cwd`, `system.chdir`, `system.exec`; `time.now`.
- M1–M7 implementation migrations completed serially with evidence gates.

## Distribution formatting and project style (2026-08-16)

- Two formatting layers: `aiki fmt` (canonical, width-unaware) and
  `aiki distfmt` (project presentation, fixed 100-column threshold).
- `aiki fmt` preserves explicitly expanded lists/calls/parameters without
  selecting expansion itself. `distfmt` chooses where to expand.
- Bounded fixed-point iteration ensures one `distfmt` invocation produces final
  layout even from noncanonical input.
- Go restyling is AST-position-driven; source text inside strings/comments
  cannot be mistaken for structure.
- Compact calls containing multiline function bodies are not falsely expanded
  (immediate delimiter/element layout, not descendant span).

## Profiler calibration baseline (2026-08-16)

- Semantic counts identical across alpha-25 and beta-1 for all native/sanity
  workloads. Two-level self-host counts shift proportionally due to expanded
  baseline bootstrap, confirming no regression from HAL redesign.

## Guide mode for the Thompson 7094 monitor (2026-08-16)

- Added `guide on/off` mode to the monitor console. Guided trace shows
  Thompson's published CACM comments as the primary layer, modern gloss
  underneath, symbolic named addresses, and region context for compiled code.
- `info machine` and `info thompson` provide reference cards. `demo` runs a
  self-contained guided walkthrough. All fixed output fits 80×24.
- Annotation corpus is a static Aiki list of address/comment/gloss triples,
  separate from display logic. Covers CNODE, NNODE, FAIL, XCHG, INIT,
  TSXCMD, TRACMD, GETCHA, and FOUND.
- Compiled CODE region receives region context ("compiled pattern code"),
  not fabricated Thompson commentary.
- Store is a dense indexed array, not a sparse map. Using `store.new(256)`
  for address-keyed lookup with addresses at 1000+ fails. Simple list scan
  is the correct Aiki pattern for small static lookups.
- `and`/`or` non-short-circuit trap recurred in range checks. This motivated
  D4: make `and`/`or` lazy logical control operators while preserving eager
  function calls and eager ordinary binary operators.

## Lazy logical control operators: profiler comparison (2026-08-16)

- Pre-lazy and post-lazy profiler runs show no semantic-count change for
  sanity and native loop workloads. Arithmetic, comparison, and iteration
  counts match exactly in those fixtures.
- Self-host workloads improve after lazy `and`/`or`. Two-level self-host runs
  show lower wall-clock time, fewer allocation bytes, and fewer mallocs.
- The semantic-count shift is the main explanation: comparison, call, and index
  counts generally drop because guarded right-hand expressions are no longer
  evaluated when the left operand determines the result.
- This is expected evidence of the lazy logical-control change: it preserves
  native behavior while reducing unnecessary self-host evaluator work.

## HAL capability gates and host affordances (2026-08-17)

- Gate 1 selected as the next HAL effort: centralize HAL architectural metadata,
  add invariants, then add capability/profile metadata without adding a dispatch
  layer.
- Architectural pattern: centralize identity, decentralize concern, validate
  composition. `engine/runtime/hal` owns operation, authority, capability, and
  profile metadata; Go substrate files retain realization/provenance.
- Capability availability and authority are independent. Source-level queries
  use Aiki names via `system.has` and `system.require`, never raw HAL identities.
- Phase 1 introduces common `io.read`, `io.read_line`, and `io.write` over
  `:stdin`, `:stdout`, `:stderr`, and file handles. Stdin buffering is runtime
  owned so repeated line reads cannot lose buffered input.
- Phase 2 adds `file.walk`, `file.symlink`, and `file.read_link`; symlink is an
  optional capability. Relative symlink targets remain literal while link paths
  follow runtime-owned cwd semantics.
- Phase 3 adds `file.permissions` and `file.chmod` using the substrate's portable
  permission vocabulary. Unix-shaped mode bits are not asserted to describe all
  host permission models.
- Validation in this environment is limited: repository requires Go 1.24, while
  the available toolchain is Go 1.23.2 and network access prevents toolchain
  download. `make validate` is therefore required on the user's local tree.

## Engine authority centralization — Gate 2 (2026-08-17)

- Gate 1 completed locally by the user with `make validate` passing after the
  executable `io.read_line` documentation example was corrected to retain its
  write/close side effects through explicit expected results.
- Gate 2 scoped as behavior-preserving engine authority centralization. Governing
  rule: centralize identity, decentralize concern, validate composition.
- Gate 2 does not move authored artifacts merely for locality. It moves or
  centralizes architectural ownership and reusable derivation under `engine/`.
- Initial inventory already shows grammar/evaluator coverage is substantially in
  the desired state: grammar owns cached structural analysis and evaluator
  validates its handlers against that authority.
- First concrete Gate 2 candidate: named-module registry and module-root policy
  currently live under `engine/runtime/hal/substrate` despite being consumed by
  runner, language services, imports, help, and invariants. Treating this as
  substrate authority leaks a concrete implementation into engine-level
  consumers.
- Next action: move the module registry/policy to an engine-owned runtime package
  without changing resolution semantics, then retarget consumers and invariants.

- Gate 2 probe found an existing documentation asymmetry: prelude help coverage is
  complete, but `truncate` has no prelude `.doc` entry. Recorded as AF-017; Gate 2
  does not strengthen that contract silently because this project is
  behavior-preserving.

- Gate 2 implementation completed pending local `make validate`: module registry
  and root policy are engine-owned under `engine/runtime/modules`; module source
  metadata is derived once from the real AST; prelude source/help/docs join
  through `prelude.LoadCatalog`; runtime primitive roles are authoritative under
  `engine/runtime/primitives`; language services no longer reconstruct prelude
  exports or depend on the Go substrate for primitive vocabulary.
- Disposable Go 1.23 probe (go.mod lowered only in `/tmp`) passed focused tests
  for `engine/runtime/modules`, `engine/runtime/prelude`,
  `engine/runtime/primitives`, and `engine/language`. Full validation remains
  unavailable in this environment because Go 1.24 and uncached ebiten dependencies
  cannot be downloaded.
- Exact next action: apply the Gate 2 overlay to the user's `hal-capability`
  branch, delete the two retired substrate registry files, rebuild, and run
  `make validate`.

## Invariant system overhaul — Gate 3 (2026-08-17)

- New authoritative baseline: commit `9cc220c` on branch `hal-capability`.
- Gate 2 and the prelude help/doc coverage correction are committed and validated locally by the user with `make validate` passing.
- Gate 3 begins as an invariant-system overhaul, not a feature effort.
- Primary build contract: `make test` checks behavior, `make invariant` checks architecture, and `make validate` requires both.
- Critical rule: an architectural invariant is not considered protected until a negative test proves that violating it is detected through the same invariant path used by the real gate.
- HAL is the first full specimen; engine authorities and representation guardrails follow.
- Exact next action: inventory the current invariant test package and Makefile wiring, classify checks, then introduce the dedicated `make invariant` target without weakening existing validation.

### Gate 3 implementation state (2026-08-17)

- Added dedicated `make invariant`; `make test` excludes invariant/boundary packages and `make check`/`make validate` require `make invariant`.
- Reclassified execution-heavy self-host tests to `test/conformance` and exact-number execution behavior to `test/contract`; executable documentation examples moved to conformance with shared doc-example parsing support.
- HAL metadata now has a reusable validator with negative mutations for duplicate identity, unknown capability operation, and unknown profile capability.
- HAL capability/profile rules are pure architectural functions used by GoRuntime and directly mutation-tested.
- Runtime host binding coverage now compares canonical identities rather than fixed counts and has a missing-binding negative test.
- Primitive-role validation no longer depends on fixed totals; runtime primitive registrations are compared by exact name and role with missing/wrong-role negative tests.
- Prelude source/help/doc negative assurance now runs under the invariant gate through the same catalog validation path.
- Library export/help/doc coverage uses a shared coverage validator with missing/phantom negative tests.
- Added engine layer invariant: only the HAL substrate itself and `engine/runner` composition root may import the concrete Go substrate; injected leak is rejected.
- Added runtime-ownership invariant over Aiki-facing I/O/system implementations to prevent regression to ambient `os.Stdin`, `os.Stdout`, `os.Stderr`, `os.Args`, environment, or cwd APIs; injected regression is rejected.
- Added exact-number architecture invariant: production Go under `engine/semantics` and `engine/syntax` contains no float types or conversion paths; injected `float64` is rejected. Host-side graphics/time/inexact math remain outside this boundary.
- Disposable Go 1.23 probe compiled `engine/runtime/hal`, `engine/runtime/prelude`, `engine/runtime/primitives`, and shared doc-example support. Full invariant packages remain environment-limited by unavailable Ebiten download; user-side Go 1.24 validation is required.
- Exact next action: apply Gate 3 delta on `hal-capability`, rebuild, run `make invariant`, then run `make validate`; any invariant failure is treated as a Gate 3 defect before commit.

## Alpha-29 contract-surface audit cleanup (2026-08-17)

- Audited major contract surfaces after Gates 1–3; no broad Gate 4 justified.
- AF-018 resolved: randomness now has canonical HAL contracts `HAL.random.seed` and `HAL.random.below`, a `random` capability, desktop profile requirement, Go provenance, and host registration. Removed `_seed`/`_random` from duplicated non-HAL role metadata.
- Primitive-role validation now rejects any host-role primitive lacking a canonical HAL operation; negative assurance added.
- AF-019 resolved: canonical HAL descriptor vocabularies are validated, including contexts, effects, blocking classes, lifetimes, optionality, and error contracts; negative assurance mutates each family.
- AF-020 resolved: `spawn` no longer falls back to ambient stderr. Runtimes must supply asynchronous fault reporting before spawn launches; GoRuntime already does. Runtime-ownership invariant now covers the intrinsic implementation.
- Focused disposable Go 1.23 probe compiles `engine/runtime/hal` and `engine/runtime/primitives`. Full substrate/invariant validation remains user-side because uncached Ebiten and Go 1.24 cannot be downloaded here.
- Next action: apply cleanup overlay, rebuild, run `make invariant`, then `make validate`.

## Systems programmer convenience refinements (2026-08-17)

- New authoritative baseline: commit `20bc799`, release line `v0.4.0-alpha-29`, clean `master`.
- Project branch: `systems-convenience`.
- Proposal: `proposals/systems-programmer-convenience-refinements.md`.
- Scope is deliberately small: Phase 1 natural scalar ordering plus list sorting, Phase 2 pure `lib/number` base conversion, Phase 3 whole-file text/byte convenience. Phase 1 includes a semantic comparison refinement; no phase adds HAL capability.
- Phase 1 refinement: Aiki natural scalar ordering is centralized for numbers, strings (rune-lexicographic), runes (code point), and symbols (name). `<`, `>`, `<=`, `>=`, and default `list.sort(xs)` share that contract. Mixed types and composites remain unordered; `list.sort(xs, fn)` supplies explicit ordering. Sorting remains stable and non-mutating, with the pure-Aiki merge sort isolated behind an implementation seam for later native/FFI replacement if profiling justifies it.
- Phase 1 semantic decision recorded as D5. Exact next action: gate the combined systems-convenience implementation locally with `make invariant` and `make validate`; treat any failure as project work before commit.

### Systems convenience implementation state (2026-08-17)

- Phase 1 implemented in pure Aiki: stable non-mutating merge sort exposed as `list.sort(xs)` and `list.sort(xs, fn)`. Natural scalar ordering is centralized for numbers, strings, runes, and symbols and shared by comparison operators and default sort; custom comparator must be a function returning boolean. Merge sort is isolated behind a private implementation seam for later native/FFI replacement if profiling justifies it.
- Phase 2 implemented as new pure `lib/number`: `to_base` / `from_base`, bases 2..36, signed exact integers, lowercase formatting, upper/lowercase parsing, shaped domain errors, no HAL or float path.
- Phase 3 implemented by composition in `lib/file`: `read_all`, `write_all`, `read_all_bytes`, `write_all_bytes`. Helpers own open/read-or-write/close and add no HAL operation.
- Help, full docs, executable examples/tests, list tests, number tests, and file behavior smoke coverage were added with each surface.
- Sandbox limitation: authoritative Aiki execution is unavailable because the source-only baseline requires Go 1.24 and toolchain download is blocked.
- Exact next action: apply the project delta locally, rebuild, run `make invariant`, then `make validate`; treat any gate failure as project work before commit.

## Portable systems completeness (2026-08-17)

- Authoritative working baseline: `v0.4.0-alpha-30`, commit `c9769d6`, with the byte-boundary normalization refinement carried forward in this working tree.
- Project branch: `portable-systems`.
- Proposal: `proposals/portable-systems-completeness.md`.
- Goal: eliminate the remaining material gaps for portable Go-like systems programming while keeping policy/composition in Aiki and HAL limited to irreducible host mechanisms.
- Governing additions: sufficient portability rather than host-union completeness; every new byte-oriented host resource must first be tested against the existing `io` endpoint abstraction.
- Phase order: process lifecycle/pipes -> signals -> TCP/UDP networking -> terminal/TTY -> portable file locking -> final completeness audit.
- Exact next action: inventory current process HAL operations, `system.exec`, runtime resource ownership, and `io` endpoint dispatch; define the smallest Phase 1 contract before changing behavior.

### Portable systems Phase 1 implementation state (2026-08-17)

- Process lifecycle surface added as `lib/process`: `start`, `stdin`, `stdout`, `stderr`, `wait`, and `terminate`.
- Added opaque runtime-owned `process` and `endpoint` values. Process pipes are generic endpoints consumed by existing `io.read`, `io.read_line`, and `io.write`; no process-specific read/write API was introduced.
- Added `io.close` because closing child stdin is required to deliver EOF and complete pipeline/interactive process semantics. It also accepts file handles, preserving I/O convergence.
- Added canonical HAL operations, Go provenance, authority grants, capability membership, host registrations, and runtime-owned process/endpoint resource maps.
- Runtime teardown is generalized through `CloseAllResources`, which terminates/reaps child processes before closing canvases; existing canvas-only cleanup remains available for focused tests.
- `process.wait` is idempotent and returns the exit code, including nonzero codes; start failures remain shaped `:process` errors. `process.terminate` is the portable forceful termination primitive; graceful signaling remains Phase 2.
- Focused Go tests cover attached stdin/stdout/stderr, EOF by closing stdin, nonzero exit status, repeated wait, and cross-runtime handle rejection.
- Runtime-ownership invariant now includes process implementation. HAL metadata/role/binding invariants derive the new operations automatically.
- Sandbox probe confirms `engine/semantics/value` and `engine/runtime/hal` compile after the change; full substrate tests remain blocked by uncached Ebiten/Go 1.24 dependencies.
- Exact next action: apply Phase 1 on local `portable-systems`, rebuild, run `make invariant`, then `make validate`; any gate failure is Phase 1 work before Signals begins.

### 2026-08-17 — Portable Systems Completeness, Phase 2

Phase 1 process lifecycle/process I/O passed `make invariant` and `make validate` on the authoritative development tree.

Phase 2 adds portable signals without introducing a parallel event model. `signal.watch(...signals)` returns a receive-only Aiki channel carrying semantic signal symbols, `signal.stop(source)` releases the runtime-owned subscription, and `signal.send(process, signal)` targets the opaque process handle introduced in Phase 1. The portable vocabulary begins with `:interrupt` and `:terminate`; individual host mappings may return shaped `:unsupported` when a semantic signal cannot be represented faithfully. Signal receipt is edge-like and may coalesce rather than acting as a lossless queue.

The Go substrate owns signal subscriptions and tears them down with other runtime resources. The `:signals` capability is required by the desktop profile. Higher-level shutdown, cleanup, forwarding, and supervision remain Aiki policy.

## 2026-08-17 — Portable systems Phase 3: networking

- Added TCP connect/listen/accept using the existing generic I/O endpoint abstraction.
- Added network address inspection for local/remote TCP endpoints and bound resources.
- Added message-oriented UDP bind/send/receive with datagram boundaries preserved.
- Added runtime-owned listener/datagram resources and cleanup.
- Added `:network` HAL capability and desktop-profile requirement.
- No parallel TCP read/write API was introduced; TCP uses `io.*`.

## 2026-08-17 — Portable systems Phase 4: terminal/TTY

- Added minimal terminal HAL: detect, size, raw, restore.
- Terminal operations reuse existing I/O endpoints; no parallel terminal stream type.
- Raw-mode restoration is represented by an opaque runtime-owned token and is restored at teardown.
- ANSI rendering remains Aiki/library policy, not HAL.
- Go substrate uses the already-shipped `github.com/chzyer/readline` terminal primitives, avoiding a new dependency.

## 2026-08-17 — Portable systems Phase 5: file locking

- Added exclusive interprocess locking as the sufficient portable contract.
- `file.lock(path)` blocks until acquired; `file.try_lock(path)` is nonblocking; `file.unlock(lock)` releases.
- Locks are opaque runtime-owned resources and are released during runtime teardown.
- Shared locking is intentionally excluded from the portable contract.
- Go substrate uses `github.com/gofrs/flock` v0.12.1; Aiki remains responsible for locking policy and composition.


## 2026-08-17 — Portable systems Phase 6 audit remediation: runtime environment

- Completeness audit found the system environment was read-only despite the proposal requiring inspect/modify semantics.
- Added runtime-owned environ/set_env/unset_env; neither mutates the embedding process environment.
- system.exec and process.start now inherit a snapshot of the Aiki runtime environment.
- This closes the only material irreducible capability gap found by the Phase 6 source audit.
## 2026-08-17 — Portable systems final reconciliation

- Reconciled the validated Phase 6 implementation line-by-line against `proposals/portable-systems-completeness.md`.
- Confirmed public surfaces, canonical HAL operations, capability/profile membership, authority grants, Go provenance/registration, runtime ownership, and module docs/tests for process, signals, networking, terminal control, file locking, and runtime environment.
- Representative-program pressure check found no additional irreducible host capability: pipeline forwarding and supervisor coordination compose from existing process endpoints, spawn arguments, channels, signals, timers, and select.
- AF-022 found/resolved: common `io` help/docs lagged endpoint convergence and now explicitly describe process pipes and TCP connections as runtime endpoints.
- No material proposal/implementation contradiction remains. Portable-systems completeness is reconciled; showcase work is intentionally separate.


## 2026-08-17 — Experiment 003 Four-Way Life begins

- Baseline: `e09cf60` (`v0.4.0-alpha-30-2-ge09cf60`), branch/workstream `four-way-life`.
- Four-Way Life is experiment `003`, following the repository experiment layout.
- Governing proposal saved as `proposals/four-way-life.md`.
- Gate 1 implementation started as a true five-process design: coordinator + four `aiki worker.ai` children.
- Store is coordinator-only. Workers receive immutable newline-delimited generation frames and return color-specific next-generation proposals.
- Headless acceptance runs the same seed twice and requires identical committed-generation transcripts; canvas mode is optional and renders only committed generations.

## 2026-08-17 — Four-Way Life Gate 2 worker domains

- Gate 1 validated as five real OS processes with deterministic headless transcripts.
- Gate 2 keeps the protocol/barrier unchanged and makes worker domains load-bearing by protecting existing owner cells only, preventing new cross-owner proposal conflicts.
- Engine A: recurring file/path/string/bytes pattern input.
- Engine B: runtime env + deterministic random/hash; wall time is fallback seed only when explicit seed is absent.
- Engine C: project-controlled Aiki helper subprocess + process pipe + regex + base conversion.
- Engine D: pure list/sort/map/filter/reduce + pipeline + shape/match + exact math path.


## 2026-08-17 — Four-Way Life Gate 4

- Gate 3 systems acceptance passed: lock held/released, signal shutdown,
  generation logging, and terminal raw/restore.
- Added Gate 4 hardening acceptance with no new public capability.
- `helper.ai` supports deliberate `FWL_HELPER_FAIL=1` status-7 failure so
  Worker C's local subprocess-failure contract is exercised end to end.
- `terminal_probe.ai` now exits nonzero on actual raw/restore failure; non-TTY
  execution remains an explicit skip.
- `gate4.sh` composes deterministic five-process acceptance, failure recovery,
  and Gate 3 systems acceptance.
- Final completion requires `gate4.sh` plus repository `make validate`.


## 2026-08-17 — Four-Way Life final showcase reconciliation

- `showcase.sh` now launches the intended interactive presentation: coordinator
  in the current terminal, canvas window, and four worker-status terminal
  windows.
- Worker-status terminals display log views from the actual coordinator-owned
  A/B/C/D processes; they do not replace or duplicate the worker protocol pipes.
- Debian `x-terminal-emulator` compatibility was verified against
  `gnome-terminal.wrapper`; the launcher uses the working `-e` form.
- Canvas closure now terminates the coordinator run, stops/reaps workers, and
  causes all four worker-view terminals to stop and close.
- Final showcase architecture and lifecycle reconciled into experiment docs and
  proposal.

## 2026-08-17 — string/ffi from Four-Way Life profiling

- Four-Way Life hot-path attribution identified pure-Aiki `string.split`/`substring`
  and string indexing as a substantial generic allocation/iteration cost during
  line-protocol decoding.
- Added explicit `string/ffi` provider-accelerated sibling while preserving bare
  `string` as the pure/reference implementation.
- Accelerated coarse string operations through RoleProvider primitives; no HAL
  capability or authority surface was added.
- Provider implementations preserve Aiki rune-index semantics and ASCII-only
  whitespace behavior.
- Added native-vs-FFI parity tests with multibyte text.
- Four-Way Life explicitly opts into `string/ffi` in worker/protocol code so the
  optimization can be measured before considering any default-module change.


## 2026-08-18 — Native/FFI separation clean pass

- Clean branch `native-ffi-separation-clean` created directly from supplied baseline `ffe3622` (`v0.4.0-alpha-31-dirty`).
- Prototype branch/tree `native-ffi-separation` is reference-only and is not validation evidence. No prototype commit will be cherry-picked wholesale.
- Preserved supplied baseline dirt exactly: modified Four-Way `results/four-way-life.log` and untracked `results/showcase-20260818-182659/`.
- Froze 395 tracked pre-existing behavioral witness files by Git blob identity in `ai/evidence/native-ffi-baseline-witnesses.tsv`; manifest SHA-256 `f2e46ee66eea1c6fcc963b82974b456894f3c9c07ed802ab62817e99f023b154`.
- Clean-pass rule: implementation and new architecture/conformance tests may change; frozen witnesses do not change until they have completed baseline-preservation validation. Intentional API removals such as misplaced Store helpers occur only afterward as separately identified semantic changes.
- Exact next action: reapply semantic-role/module-policy authority and native/FFI truthfulness cuts without modifying any frozen witness.

## 2026-08-18 — Native/FFI clean pass, preservation-phase evidence

- Clean implementation Cut 1 committed as `f252cc9`: frozen witness manifest + revised semantic-role/module-policy authority.
- Clean implementation Cut 2 committed as `355ca5a`: truthful native paths reconstructed for bits/bytes/math/string; hash/string FFI provider work reconstructed; turtle routed through `math/native`; source import graph support added. Existing behavioral witnesses were not edited.
- Clean-pass reconstruction error found by new module-policy invariant: renamed `lib/bits/ffi.ai` initially still declared package `bits`; corrected to the actual `bits/ffi` provider source before validation claims.
- Disposable Go 1.23 compatibility copy passes `go test ./engine/runtime/modules ./engine/runtime/primitives`. This is focused structural evidence only; authoritative Go 1.24/substrate/full validation remains local-user work because external modules are unavailable in the sandbox.
- Substrate focused compile remains environment-blocked by uncached `github.com/chzyer/readline`, `github.com/gofrs/flock`, and `github.com/hajimehoshi/ebiten/v2`.
- Frozen witness verifier continues to report all 395 baseline witness blobs unchanged.

## 2026-08-18 — Native/FFI clean-pass mutation evidence

- Added source-derived local call graph metadata and invariant requiring every exported function of a portable `/ffi` realization to reach a `RoleProvider` primitive directly or through local Aiki helpers.
- Disposable mutation checks all fail as intended: native→FFI transitive leak, FFI→native fallback, bare-default hijack, provider primitive mislabeled non-provider, and turtle→`math/ffi`.
- Mutation details retained at `ai/evidence/native-ffi-mutation-results.md`; mutations never touched the authoritative clean tree.
- Focused disposable Go 1.23 compatibility check passes modules, primitives, and `cmd/subcommands/tools/check`.
- Store legacy helpers remain intentionally present during the preservation phase; their pre-existing tests have not been edited or retired before a rebuilt baseline-witness run.
- Anti-taint verifier mutation-tested independently: a disposable edit to frozen `lib/bits/bits_test.ai` is detected by blob mismatch.
- Neutral `test/nativeffi/*_contract.ai` corpus parses cleanly under the authoritative grammar in the disposable Go 1.23 compatibility harness.
- Proposal reconciled to the clean branch: Store helper removal is explicitly deferred until the untouched Store tests have completed the rebuilt preservation run.

## 2026-08-18 — Native/FFI post-preservation Store cleanup

- Preservation checkpoint fixed at `1f4e906` and tagged locally as `native-ffi-preservation-candidate`; that commit retains all 395 baseline witness blobs unchanged.
- After that checkpoint, removed misplaced public `store.digits_to_text` and `store.checksum` semantics and their raw primitives/authority/registration.
- Four-Way coordinator now composes `store.snapshot` with explicit `bytes/ffi` for digit-text conversion and uses its existing Aiki `life.store_checksum` logic.
- Exactly three frozen witnesses change intentionally in this API cut: `engine/runtime/hal/substrate/builtins_store_test.go`, `lib/store/store_test.ai`, and `experiments/003-four-way-life/experiment/coordinator.ai`. Post-preservation witness verification allowlists only those files.

## 2026-08-18 — Native/FFI post-preservation primitive-role terminology

- After the preservation checkpoint, renamed the misleading primitive architecture role `native` to `runtime`; this role is reserved for constitutive language/value/runtime atoms, while library provider implementations remain `provider`.
- Exactly three additional frozen invariant tests change intentionally to follow the architecture term: substrate registry-role test, HAL registration invariant test, and primitive-role invariant test.
- Post-preservation witness verification now permits exactly six known witness changes total: three Store API cleanup witnesses and three role-terminology invariant witnesses.

## 2026-08-18 — Native/FFI clean-pass final static reconciliation

- Clean implementation branch is `native-ffi-separation-clean`; prototype `native-ffi-separation` remains reference-only and was never cherry-picked wholesale.
- Regression-preservation checkpoint: `1f4e906`, local tag `native-ffi-preservation-candidate`; all 395 baseline witness blobs unchanged there.
- Final post-preservation API/terminology cuts: `e5e4fe3` removes Store workload helpers; `f725af3` renames primitive role `native` to `runtime`.
- Final witness delta is exactly six allowlisted baseline files: three directly obsolete/updated Store/Four-Way witnesses and three invariant tests updated for the explicit `runtime` role name. No unapproved frozen witness changed.
- Disposable Go 1.23 compatibility harness passes `go test ./engine/runtime/modules ./engine/runtime/primitives ./cmd/subcommands/tools/check ./test/nativeffi`; authoritative Go 1.24 substrate/full gates remain unrun in the sandbox because required external modules are not cached and network access is unavailable.
- Later runtime validation has two distinct checkpoints: run `make rigorous` at `native-ffi-preservation-candidate` to establish behavioral preservation against untouched witnesses, then run `make rigorous` at final branch head to validate the intentional Store/API and role-terminology cleanup.

## 2026-08-18 — Alpha 2 documentation reconciliation begins

- Authoritative baseline: `v0.4.0-alpha-34` / `8a33879`.
- Branch: `alpha2-doc-reconciliation`.
- Governing proposal: `proposals/alpha2-doc-reconciliation.md`.
- Scope: repo-wide README, help/doc, architecture/developer docs, examples, proposals, and durable internal records; remove leftover current-facing cruft while preserving explicitly historical evidence.
- Validation principle: implementation and current executable behavior remain authority; documentation is reconciled to code rather than code changed to match stale prose.

## 2026-08-18 — Alpha 2 documentation reconciliation, pre-validation closeout

- Audited README, all current Markdown docs, shipped library `.help`/`.doc` companions, project proposal statuses, repository READMEs, and both ODT language documents against `v0.4.0-alpha-34` / `8a33879`.
- Current-facing architecture now consistently separates stdlib semantic realization (`native`, `ffi`, capability, interop) from HAL authority/runtime boundaries; deleted paths and stale Store-helper/future-signal wording were removed from current instructions while historical evidence was preserved.
- `This Is Aiki` is the living Alpha 2 guide; RA1 remains the Aiki 1 report with its reference-implementation observations explicitly scoped to Alpha 1 (`v0.4.0-alpha` / `678aeea`).
- Reconciled CLI/tooling documentation including `debug -stage fmt`; replaced brittle release file counts with durable validation categories; corrected direct host-facing Go dependency count to readline, flock, and Ebiten.
- Static evidence: all current Markdown local links resolve; all shipped non-test library sources have `.doc` and `.help` companions; export/help/doc surface audit reports zero gaps; stale-term sweep has no unexplained current-facing hits; `git diff --check` passes.
- ODT evidence: both documents render successfully through LibreOffice as letter-size PDFs (`This Is Aiki` 54 pages; RA1 57 pages), with Alpha 2 title/provenance and Alpha 1 scope visually/textually verified.
- No disposable scratch/build cruft was found in the authoritative baseline. Historical experiment analyses, session history, and `ai/evidence` were deliberately retained.
- Remaining critical gate: apply the reconciliation drop to current Alpha 34 master and run `make validate` (or stronger) without blessing golds.

## 2026-08-19 — Experiment 004 PDP-11/40 V6 emulator begins

- Authoritative baseline: `v0.4.0-alpha-35` / `caade2f`, clean `master`.
- Project branch: `v6-emulator`.
- Governing proposal: `proposals/pdp11-40-v6-lions.md`.
- Experiment: `experiments/004-v6-emulator/`; Experiment 002 Thompson 7094 is the structural/process precedent, not an implementation template to copy mechanically.
- Target is the smallest architecturally faithful PDP-11/40 + UNIBUS machine required to construct and run the Lions V6 laboratory, not a general PDP-11 or all-V6 emulator.
- First campaign gates: (1) deterministic PDP-11/40 core diagnostics; (2) tape bootstrap/bus interaction; (3) standalone installer `=` from original distribution tape; (4) one system disk constructed by V6 `tmrk`; (5) boot that constructed disk through `@rkunix` to V6 `#`.
- Architectural decisions: one authoritative deterministic machine state; UNIBUS is the CPU/memory/device/DMA/interrupt coordination boundary; semantic folders enforce separation of concerns; observation/log/debug do not mutate or pace the machine; operator vocabulary is UNIX/V6 (`tape`, `disk`, `console`, etc.) while DEC controller names remain internal/deep-debug terminology; monitor identity/prompt is `aiki-pdp>`.
- Host-control contract: CTRL-T status without state change; CTRL-E suspends guest execution and returns to `aiki-pdp>`; CTRL-C and CTRL-D retain normal foreground interrupt/EOF effects. Guest hangs must not make the emulator monitor unrecoverable.
- Normative authorities supplied: 1972 PDP-11/40 Processor Handbook, 1979 UNIBUS Design Description, 1976 KT11-D manual, targeted peripheral manuals, Lions source/commentary, and the Lions laboratory setup guide.
- Working method: follow `ai/README.md`; make small serial cuts, retain evidence, update this durable record, report progress during work, and stop for user validation/input at critical design points and between project gates.
- Exact next action: implement Cut 1 in Gate 1 — machine state, byte/word memory, and declarative before/program/after diagnostic harness — without introducing peripheral behavior.

### 2026-08-19 — V6 emulator Gate 1 Cut 1 implementation written, validation blocked

- Added semantic experiment boundaries for `machine/`, `memory/`, `unibus/`, and `diagnostics/`; empty `cpu/`, `monitor/`, and `observe/` directories are not retained because Git does not track them and implementation has not begun there.
- Physical backing memory is explicitly 18-bit byte-addressed (262,144 bytes). Word access is little-endian and odd-address word access returns a shaped guest architectural fault rather than an emulator/host failure.
- Machine state contains eight 16-bit registers (R6/SP, R7/PC), 16-bit PSW, run state, deterministic step count, and logical machine time. Width reduction is centralized in `machine/width.ai`, including negative exact integers.
- Gate-1 UNIBUS currently routes byte/word accesses only to physical memory and exposes the single future device-advancement seam; no device behavior exists yet.
- Diagnostic harness establishes declarative before state, program words, bounded-step count, and expected after registers/PSW/memory. Cut 1 self-tests cover width wrapping, byte/word layout, odd-address fault classification, reset, machine/UNIBUS memory authority, and fixture comparison.
- Static evidence: `git diff --check` passes; manual source review completed against current Aiki syntax/examples.
- Validation limitation: no `aiki` executable is present in the supplied baseline or PATH. Building is blocked because `go.mod` requires Go 1.24 while the container has Go 1.23.2 and network access blocks toolchain download. Therefore Cut 1 remains ACTIVE, not GATED.
- Exact next action: run `aiki test experiments/004-v6-emulator/experiment/diagnostics/cut1_test.ai` with an Alpha-35-compatible Aiki executable. Any failure is Cut 1 work. Do not begin Cut 2 until this focused gate passes.

## 2026-08-19 — PDP-11/40 V6 emulator, Gate 1 Cut 1 gated / Cut 2 active

- Authoritative branch is `v6-emulator`; experiment is `004-v6-emulator`.
- User validation gated Cut 1: `aiki test experiments/004-v6-emulator/experiment/diagnostics/cut1_test.ai` -> 42 tests, 42 passed, 0 failed.
- Cut 2 removes local `reset` shadowing, adds fetch/decode and a single operand-resolution authority for PDP-11/40 addressing modes 0-7, including PC special forms and byte-vs-word register side effects.
- Added handbook-derived PDP-11 operator help for addressing, registers, PSW, instruction octal base codes, branches, traps, and selected mnemonics. Standalone `experiment/help.ai` is the current reader; the future `aiki-pdp>` monitor will use the same help authority.
- Process correction: active Cut-2 edits were detected in a scratch extraction before commit and migrated into the authoritative `v6-emulator` tree at `7e2596d`; the scratch tree is not evidence.
- Sandbox executable validation remains blocked by Go 1.23 vs repository Go 1.24 and no built `aiki`. Disposable Go-1.23 compatibility evidence passes `go test ./engine/syntax/...`, and every Cut-2 Aiki source lexes/parses under the authoritative grammar. Next evidence is user-run focused Cut-2 tests.

### 2026-08-19 — PDP-11/40 V6 emulator, Cut 2 addressing gate repair

- User validation kept Cut 1 green at 42/42 and gated PDP help at 16/16, but addressing returned 13/27 with 14 identical `unknown shape: operand` faults plus one `read` prelude-shadow warning.
- Root cause is Aiki lexical shape vocabulary, not PDP-11 addressing semantics: the shaped `@operand` value crossed the module boundary, while field names declared in `cpu/addressing.ai` did not become known in the importing diagnostic environment.
- Repair keeps `@operand` private to the addressing module and exports semantic accessors for kind/register/address; operand reading is renamed `read_operand` to remove the prelude shadow. No PDP-11 mode, side-effect, PC-relative, byte/word, or fetch semantics changed.
- Cut 2 remains ACTIVE until the repaired focused addressing test passes under the user's Alpha-35 Aiki executable.

### 2026-08-19 — PDP-11/40 V6 emulator, Cut 2 gated / Cut 3 execution core

- User validated the repaired Cut 2 addressing suite successfully; Cut 2 is GATED. Cut 1 remains GATED at 42/42 and PDP help at 16/16.
- Durable scope correction: KT11-D memory management is required before `rkunix`/V6 proper, but remains deliberately after tape bootstrap and standalone tape-to-disk construction. Proposal gates are now Gate 5 MMU, Gate 6 boot constructed disk into V6.
- Cut 3 is ACTIVE: added PSW/NZVC authority, architectural operand writes including MOVB register sign extension, representative double/single operand execution, full conditional branch family, JMP, JSR/RTS, HALT/NOP/condition-code operators, deterministic per-instruction machine/UNIBUS advancement, and bounded run.
- Execution distinguishes effective-address resolution from destination reading: MOV and CLR resolve destinations without performing an unnecessary read, preserving the correct future boundary for write-only or side-effecting device registers.
- The declarative Gate-1 fixture now owns bounded execution as well as before/after comparison, preserving one diagnostic authority. Focused Cut-3 tests include exact register/PSW/control-flow/stack behavior and a bounded accumulator program ending in HALT.
- Sandbox cannot run the Alpha-35 Aiki executable. Disposable Go-1.23 syntax evidence passes `go test ./engine/syntax/...`; all changed Cut-3 Aiki files lex and parse under the authoritative grammar. Next evidence: user runs `aiki test experiments/004-v6-emulator/experiment/diagnostics/cut3_execution_test.ai`.


### 2026-08-19 — PDP-11/40 V6 emulator, Cut 3 expanded to m40.s contract

- User directed Cut 3 to continue until it fulfills the actual Lions `m40.s` instruction workload rather than stop at a representative subset, and requested runtime audit of instruction and addressing-mode use.
- Static cross-check of Lions' commentary against the supplied `m40.s` source identifies 45 instruction forms in the workload; the cross-check caught omissions in the earlier hand inventory (`mul`, `ror`, `wait`), so the source-backed manifest now governs Cut 3.
- Cut 3 now includes execution support for the missing `m40.s` forms including ADC/SBC, SWAB, ROR/ASR/ASL, MUL/DIV/ASH/ASHC, SOB, MFPI/MTPI, RTT, WAIT, and RESET. Handbook review corrected the draft SBC carry rule before gating.
- Runtime audit is attached to the machine and counts decoded instruction kinds plus source/destination addressing modes through the execution path. A readable audit renderer uses octal-first numeric presentation; machine values and audit counts are not rendered in decimal.
- `MFPI`/`MTPI` are not claimed as full KT11-D behavior here: their instruction/stack-transfer boundary is exercised while previous-mode translation remains explicitly owned by Gate 5. Likewise WAIT/RESET/RTT establish the CPU/bus/control seams that later interrupt, device, and MMU gates complete.
- Added `cut3_m40_test.ai`: requires a 45-form source-backed contract, decoder recognition of every form, semantic witnesses for the newly admitted instruction families, and audit/addressing-mode evidence.
- Sandbox evidence: all Experiment 004 Aiki sources lex and parse under the authoritative grammar; `git diff --check` passes. Cut 3 remains ACTIVE pending user execution of both Cut-3 diagnostic files.

### 2026-08-19 — PDP-11/40 V6 emulator, Cut 3 packaging repair

- User validation reconfirmed Cut 2 addressing at 54/54. The supplied continued-Cut-3 drop then exposed a packaging defect rather than a new semantic defect: `cut3_execution_test.ai` was absent, and the user's tree still lacked the Cut-3 `write_operand` export from `cpu/addressing.ai`.
- Root cause: the continued-Cut-3 tarball was built from only the later `56f75c2` delta, even though it was intended to be applied directly over the gated Cut-2 baseline. It therefore omitted files introduced by `b5afeaf`, including `cpu/addressing.ai`, `cpu/psw.ai`, `diagnostics/cut3_execution_test.ai`, and the updated fixture.
- The observed `unknown shape: error` failures occurred downstream of this incomplete module surface and are not yet evidence against the PDP instruction semantics.
- Repair policy: no CPU semantic changes. Reissue Cut 3 cumulatively from gated Cut 2 (`d802169`) through the current m40 completion, including every file required by both Cut-3 diagnostic suites. Cut 3 remains ACTIVE pending user execution of both suites against the cumulative drop.

### 2026-08-19 — PDP-11/40 V6 emulator, Cut 3 semantic/grouping repair

- User validation against the cumulative Cut 3 drop: `cut3_execution_test.ai` -> 62/64, with two `cannot compare boolean and number` faults in bounded execution/fixture execution; `cut3_m40_test.ai` -> 103/105, with one ROR PSW expectation mismatch (`expected 11, got 9`) and one `cannot subtract boolean and number` fault in audit rendering.
- Handbook review confirms the ROR implementation was correct and the diagnostic expectation was wrong: ROR sets V to N xor C. For source `1` with incoming C=1, the result is `0100000`, N=1, C=1, V=0, hence NZVC value 011 octal (9 decimal).
- The two runtime type faults are Aiki left-to-right grouping defects, not PDP semantics: `run_bounded` now groups `(count < limit)`, and the audit renderer groups `(length(groups) - 1)` before comparison.
- No CPU instruction semantics changed in this repair. Cut 3 remains ACTIVE pending rerun of both focused suites.

### 2026-08-19 — PDP-11/40 V6 emulator, Cut 3 audit/PSW repair

- User validation: `cut3_execution_test.ai` is green at 73/73. `cut3_m40_test.ai` is 108/109; the only remaining failure is the audit-report assertion expecting an empty string while the renderer correctly returns the populated octal-first report.
- Audit contract is extended without changing PDP instruction semantics: every completed instruction now records full 16-bit PSW before/after and a bitwise change mask. The audit retains the latest transition plus per-bit change counts, avoiding an unbounded per-instruction trace during a future V6 boot.
- The report renders the latest PSW transition as octal `before`, `after`, and `delta`; condition-code changes are named `N Z V C` when present. Full masks are retained so later mode/priority changes from RTT/traps/interrupts are not discarded.
- Added `reference/octal.parse` (using the proven Experiment 002 monitor pattern) so PDP-facing tests/configuration can state machine values in octal strings even though Aiki numeric literals themselves are decimal.
- No CPU instruction semantics changed. Cut 3 remains ACTIVE pending the focused `cut3_m40_test.ai` rerun.

### 2026-08-19 — PDP-11/40 V6 emulator, Cut 3 gated / Cut 4 raw-tape bootstrap

- User validation gated Cut 3: `cut3_execution_test.ai` passed 73/73 and `cut3_m40_test.ai` passed after the PSW-transition audit repair. Cuts 1–3 are now GATED.
- User chose the bit-exact TUHS raw V6 tape artifact as the emulator media authority rather than OpenSIMH `enblock` framing. Uploaded `v6.tape.gz` expands to exactly 6,195,200 bytes = 12,100 fixed 512-byte records. Raw SHA-256 observed in the development environment: `18e3cff96933f7a2ced81050ca101507eed55a2d137d1fcfd7745ebaf1d4c2a5`.
- Cut 4 is ACTIVE. Raw media is isolated under `media/v6_tape.ai`; it treats the V6 artifact as fixed records plus a synthetic terminal tape mark. The master media is read-only.
- Gate-2 UNIBUS now owns the PDP-11/40 no-MMU I/O-page projection: CPU addresses `160000`–`177777` map to physical UNIBUS `760000`–`777777`. This is the first gate where that mapping is observable.
- TM11 behavior is isolated under `devices/tape/tm11.ai`; UNIBUS supplies physical DMA writes during deterministic device advancement. Initial scope is only MTS/MTC/MTBRC/MTCMA and the READ operation used by the six-word bootstrap. Controller INIT does not rewind the attached tape.
- Historical bootstrap execution exposed a CPU ordering defect not exercised by the earlier core fixtures: in `MOV R0,-(R0)`, the source value must be captured before destination autodecrement changes R0. Cut 4 corrects double-operand execution ordering rather than compensating in tape code.
- Static evidence: `git diff --check` passes; disposable Go-1.23 `engine/syntax/...` tests pass; all Experiment 004 Aiki files lex/parse against the authoritative grammar. Full Aiki execution remains user-side because the development container cannot build the Go-1.24 executable without network access.
- Exact next gate: run `cut4_tape_test.ai`, then run `tape_bootstrap.ai` against the uncompressed raw `v6.tape`. Gate 2 requires PC `100012`, tape position 1, MTCMA `001000`, and the known raw-record signature in memory. Do not begin console/standalone execution until user validates this gate.
- Observation decision recorded during Cut 4: future UI uses a separate UNIBUS observer plus one read-only semantic window per device family (tape, disk, paper tape, printer, console, clock), with CPU/debug separate. UI work is deferred; device/UNIBUS semantics must expose observation without accepting mutation from observers.

### 2026-08-19 — PDP-11/40 V6 emulator, Cut 4 observability repair

- User validation gated the synthetic raw-tape/controller suite at 31/31 after correcting shaped-record payload indexing (`@record` payload is element 0).
- Before real-media validation, the bootstrap runner now emits a concise octal-first execution narrative: each executed bootstrap instruction, the TM11 READ event, observed UNIBUS DMA range, TM11 byte-count transition/completion, final PC/device state, and known first-record memory signature.
- The trace reads authoritative machine/device state before and after architectural steps; it does not create a second mutation path. This is the same read-only state seam intended for future UNIBUS and per-device observer windows.
- No tape, CPU, or UNIBUS semantics changed for observability. Exact next gate remains real `v6.tape` bootstrap validation.

### 2026-08-19 — PDP-11/40 V6 emulator, Cut 4 gated / Cut 5 monitor and observers

- User real-media validation gates Cut 4: `tape_bootstrap.ai` against the TUHS `v6.tape` executed the historical six-word bootstrap, reported TM11 READ record 0 and UNIBUS DMA `000000..000777`, ended at PC `100012`, advanced tape to record `000001`, left MTCMA `001000` / byte count `173526`, loaded `000407 000654` at memory 0, and printed `TAPE BOOTSTRAP PASS`.
- The tiny `cut4_trace_test.ai` harness repair (`use("test")` / direct `run` and `equal`) is reconciled into the authoritative tree; it had been delivered separately after the earlier invalid `test.new()` use.
- Cut 5 is ACTIVE before Gate 3. Experiment 003 is the host-window/lifecycle precedent; Experiment 002 is the octal monitor-command precedent.
- `aiki-pdp.ai` is the normal control surface. Terminal input is raw and read by an isolated input process, but the main monitor event loop remains the single writer/stepper of machine state. CTRL-T is status-only; CTRL-E suspends; CTRL-C interrupts the foreground run; CTRL-D at an empty halted prompt is EOF/quit.
- Observer topology is one CPU/debug view, one UNIBUS view, and one view per implemented device family; Cut 5 currently instantiates CPU, UNIBUS, and tape. Future disk, paper-tape, printer, console, and clock views use the same contract.
- Review caught and corrected an observation-path design violation before gating: synchronous TCP writes would allow a slow observer to pace execution. Each observer now has a host-backed latest-snapshot mailbox and independent sender process. The machine loop only replaces snapshots; slow views coalesce updates and cannot block guest stepping.
- `showcase.sh`, following Experiment 003, owns terminal-emulator discovery and opens observer windows. Closing an observer drops only its read-only endpoint and does not alter machine state.
- Exact next evidence: user runs `aiki test experiments/004-v6-emulator/experiment/diagnostics/cut5_monitor_test.ai`, then `experiments/004-v6-emulator/experiment/showcase.sh`; manually attach `v6.tape`, deposit the six bootstrap words, `run 100000`, exercise CTRL-T/CTRL-E, and confirm `examine 0 2` plus CPU/UNIBUS/tape windows. Do not begin KL11/standalone Gate 3 until this cut passes.

### 2026-08-19 — PDP-11/40 V6 emulator, Cut 5 spawn-isolation repair

- User manual showcase validation reached the `aiki-pdp>` prompt but the observer broker failed immediately in its spawned accept loop with `undefined: net`; startup also emitted prelude-shadow warnings for local names `input` and `help`.
- Root cause is Aiki spawn isolation, not networking semantics: spawned computations do not capture module-local imports. Experiment 003 already demonstrates the correct pattern by importing `net` inside its spawned accept loop.
- Repair applies that rule consistently to every Cut-5 spawned computation, not just the first symptom: broker `accept_loop` imports `io`/`net` locally; broker `sender` imports `io`/`store`/`time` locally; monitor input `reader` imports `bytes/ffi`/`io` locally.
- Warning cleanup renames the main monitor module alias `input` to `monitor_input` and exported monitor function `help` to `help_text`; operator command remains `help`.
- No PDP, tape, UNIBUS, monitor-command, or observer-topology semantics changed. Cut 5 remains ACTIVE pending rerun of `showcase.sh` and the manual attach/deposit/run/CTRL-T/CTRL-E/examine gate.

### 2026-08-19 — V6 emulator Cut 5 observer spawn repair 2
- Local showcase startup exposed `undefined: VIEW_ALIVE` in `observe/broker.ai` after the import-isolation repair.
- Cause: spawned computations also do not capture module-level constants. `sender` still referenced `VIEW_VERSION`, `VIEW_TEXT`, and `VIEW_ALIVE` from its parent module.
- Repair: localize the observer-state indices inside `sender`; all current `spawn(...)` sites were rescanned for outer lexical dependencies.
- No PDP, UNIBUS, tape, monitor-command, or observer-topology semantics changed.


### 2026-08-19 — V6 emulator Cut 5 observer usability/state repair

- Manual bootstrap through `aiki-pdp>` is operational: real tape attach, six octal deposits, `run 100000`, repeated CTRL-T status while the terminal branch spins, CTRL-E return to the monitor, and `examine 000000 2` yielding `000407` / `000654`. CPU and tape observer windows display the corresponding machine/device state.
- User observation exposed two presentation/state issues before Cut 5 gating: after CTRL-E the CPU observer reported `HALTED`, and continuous observer redraw made terminal mouse selection impractical while the guest was running.
- Repair adds explicit machine `suspended` state. CTRL-E and foreground interruption set it; `run`/resume clears it. Observer and monitor status render `SUSPENDED` distinctly from guest architectural `HALTED`.
- Observer publication remains outside guest semantics and is now bounded to 500 ms while running. The broker does not increment a view version for identical text. CPU step/time counters are omitted while RUNNING and appear once stopped/suspended, allowing stable loops such as `BR 100012` to stop repainting after their architectural snapshot settles. Tape/UNIBUS views likewise do not repaint unchanged snapshots.
- Reconciled the prior ESC printable-key grouping repair: `(key >= 32) and (key <= 126)`. ESC at the main monitor is ignored and cannot terminate the monitor or observers.
- Static evidence: `git diff --check` clean; all 35 Experiment 004 `.ai` files lex/parse under the authoritative grammar in the disposable Go-1.23 syntax harness; `go test ./engine/syntax/...` passes there. Cut 5 remains ACTIVE pending user rerun of `cut5_monitor_test.ai` and manual showcase confirmation of SUSPENDED labeling plus mouse-selectable stable observer windows.


### 2026-08-19 — V6 emulator Cut 5 live observers, counters, restartable suspension, and tape boot

- User preferred the original visibly-live observer feel, but optimized rather than per-instruction redraw. Cut 5 now publishes at a bounded 100 ms cadence while preserving latest-snapshot coalescing; observer I/O remains unable to pace machine execution.
- CPU/debug again displays live step/time counters. Tape view adds selected unit plus cumulative reads, writes, bytes-in, and bytes-out; UNIBUS view adds cumulative DATI, DATO, DATOB, and NPR-write counters. Numeric presentation remains octal-first.
- CTRL-E suspension is explicitly restartable with `continue`, which resumes at the current PC and clears SUSPENDED without resetting machine/device state. Bare `run` remains capable of running from the current PC as before.
- Tape attachment is now unit-aware for TM11 units 0-7: `attach tape [UNIT] FILE`, with legacy `attach tape FILE` retaining unit-0 shorthand. TM11 media state is per unit under one controller.
- Added `boot tape UNIT`. It deposits the six-word V6 TM bootstrap at `100000` and uses the controller's real bits 10-8 Unit Select field; unit 0 encodes command `060003`, unit 1 `060403`, etc., then starts execution at `100000`.
- Focused diagnostics were extended to verify unit-select encoding, selected-unit raw-media transfer, tape/UNIBUS counters, and monitor help. Static evidence: `git diff --check` clean; all Experiment 004 Aiki sources lex/parse under the authoritative grammar; disposable `engine/syntax` tests pass. Runtime gate remains user-side.
- Exact next evidence: run `cut5_monitor_test.ai`; start `showcase.sh`; `attach tape 0 /path/to/v6.tape`; `boot tape 0`; observe live CPU/tape/UNIBUS counters; CTRL-E -> SUSPENDED; `continue` -> RUNNING from the same PC; CTRL-E again; `examine 000000 2` must yield `000407` / `000654`.
### 2026-08-19 — Cut 5 unit-aware tape test repair
- Local validation of the live-observer/unit-aware tape update produced 39/43 passes; all four failures came from the same assertion in `cut5_monitor_test.ai`.
- Cause: the diagnostic used `equal(shape(result), :pdp_fault)` while `equal` was the test assertion helper, and Aiki shaped lists retain base type `:list`; the main monitor also incorrectly used `shape(...)` to recognize `@pdp_fault`.
- Repair: add `monitor.is_pdp_fault(...)` using shaped-pattern matching and use that predicate in both the interactive monitor and the focused diagnostic.
- No PDP-11, TM11, UNIBUS, boot, or counter semantics changed. Cut 5 remains ACTIVE pending local rerun.

### 2026-08-19 — Cut 5 gated
- User reran `aiki test experiments/004-v6-emulator/experiment/diagnostics/cut5_monitor_test.ai` after the shaped-fault recognition repair and reported the gate passed.
- Cut 5 is GATED. The accepted monitor contract includes `aiki-pdp>`, unit-aware tape attach and `boot tape N`, CTRL-T status, restartable CTRL-E suspension via `continue`, distinct SUSPENDED/HALTED states, live/coalesced CPU/UNIBUS/tape observers, and cumulative tape/UNIBUS activity counters.
- Next cut is KL11 console support and execution of the real standalone image from address `0` to the first `=` prompt. Observer architecture expands with a separate console window; disk remains out of scope until the following gate.


### 2026-08-19 — Cut 6 KL11 console begins
- Cut 5 is GATED from user validation. Cut 6 is ACTIVE and targets the first real standalone `=` prompt from the V6 tape-loaded image before any RK11/RK05 work.
- Added a KL11 console device at physical UNIBUS addresses `777560`/`777562`/`777564`/`777566`, corresponding to CPU-visible `177560`..`177566` while memory management is disabled. Transmitter READY is set after INIT; TPB writes clear READY, advance restores it and makes the character available to the host console; receiver injection sets DONE and reading TKB clears DONE.
- Added a dedicated read-only KL11 observer window with register state, DONE/READY and interrupt-enable state, cumulative RX/TX counters, and last characters. Observer isolation is unchanged.
- While the guest runs, CTRL-T and CTRL-E remain emulator-private. All other input bytes, including CTRL-C and CTRL-D, now enter the KL11 receiver; at `aiki-pdp>` CTRL-C/CTRL-D retain monitor-terminal behavior.
- Added TM11 REWIND function `111`, required by the standalone startup path described by the Lions laboratory.
- Static evidence: the complete Experiment 004 Aiki tree parses under the authoritative grammar. Runtime evidence remains user-side. Exact gate: `cut6_console_test.ai`, then real `boot tape 0`, suspend at `100012`, `run 0`, and observe the first standalone `=` through KL11.

### Cut 6 repair — observer port allocation

- Runtime validation found a stale prior broker could retain fixed port 41140 and prevent a new showcase session from starting.
- `showcase.sh` no longer defaults to 41140. Unless `AIKI_PDP_PORT` is explicitly supplied, it selects a free localhost TCP port before launching the monitor and observer windows, then exports that single selected port to all participants.
- Explicit `AIKI_PDP_PORT` remains supported for deterministic/manual runs.
- No PDP-11, KL11, TM11, UNIBUS, or monitor-command semantics changed.


### 2026-08-19 — Cut 6 gated

- User ran the real TUHS V6 tape through `aiki-pdp`: `boot tape 0`, CTRL-E at the six-word bootstrap loop, then `run 0`. The standalone image printed its real `=` prompt through the emulated KL11.
- At suspension in the standalone command loop: PC `137300`, PSW `000004`, 41036 steps; tape was rewound to record `000000`, with exactly one read and `1000` octal bytes transferred by NPR. KL11 showed transmitter READY and console polling; UNIBUS NPR writes remained fixed at `1000`, confirming no continuing tape DMA.
- Cut 6 is GATED. The accepted contract is: real V6 record-zero bootstrap -> TM11 rewind -> KL11 interactive standalone prompt, with separate CPU/UNIBUS/Tape/KL11 observer windows and dynamically allocated observer port.
- Next cut: RK11/RK05 with one controller and 8 attachable drive slots, topology visible in observers, sufficient real register/NPR behavior for standalone `tmrk` to construct disk 0. Stop before booting the constructed disk.


### 2026-08-19 — Cut 7 RK11/RK05 and `tmrk` begins

- Cut 6 is GATED. Cut 7 is ACTIVE and targets V6 standalone `tmrk` constructing disk 0 from the real TUHS distribution tape; booting the resulting disk is explicitly the next gate, not this cut.
- Added one RK11 controller with 8 attachable RK05 slots. RK05 media is a separate host-file abstraction: 4800 sectors, 512 bytes/sector, 2 surfaces, 200 cylinders, 12 sectors/track. Existing packs must have exact RK05 size; absent paths are created as blank writable packs.
- RK11 exposes RKDS/RKER/RKCS/RKWC/RKBA/RKDA/RKDB at the historical UNIBUS addresses, unit selection through RKDA bits 15-13, two's-complement word count, bus-address increment, sector-boundary RKDA increment, and bounded READ/WRITE functions through UNIBUS NPR.
- TM11 now implements SPACE FORWARD using MTBRC as a two's-complement record count, required for `tmrk` tape offsets 100/101.
- Observer topology is explicit: Tape shows all 8 tape-unit attachments; RK shows all 8 disk slots plus controller registers/counters; UNIBUS lists connected tape/disk media and adds NPR-read counting. `show rk` and a dedicated RK observer window are wired into `showcase.sh`.
- Focused diagnostic `cut7_rk_test.ai` covers 8-drive attachment, exact pack size, one-sector WRITE/READ round trip through NPR, TM11 space-forward, and topology views.
- Static evidence: all 40 Experiment 004 Aiki files lex/parse under the authoritative grammar; `go test ./engine/syntax/...` passes in the disposable Go-1.23 compatibility tree; `git diff --check` and `bash -n showcase.sh` are clean. Runtime gate remains user-side.
- Exact next evidence: run `cut7_rk_test.ai`; then `showcase.sh`, attach real tape unit 0 and writable disk 0, boot tape, run standalone to `=`, run `tmrk` with disk/tape/count `0/100/1` and `1/101/3999`. Gate only when V6's own standalone program completes both transfers and the RK observer/counters agree.

### 2026-08-19 — Cut 7 attachment policy tightened

Before running the historical `tmrk` gate, attachment semantics were made explicit and testable. V6 raw tape is immutable input media: attach opens an existing exact-size image read-only, and a missing tape path must fail without creating a file. RK05 media is writable removable storage: attaching a missing disk path creates a blank 2,457,600-byte RK05 pack, while an existing pack of the wrong size is rejected without resizing or truncating it. These are emulator attachment-policy invariants, not guest-visible device semantics.

### 2026-08-19 — Cut 7 standalone workload extends CPU contract with NEG(B)

- Real standalone `tmrk` execution reached `=` and then faulted at PC `137236` on instruction `005400`; the monitor reported the instruction payload as decimal `2816`. The PDP-11/40 handbook identifies `005400` as `NEG R0`.
- This is executable evidence that the earlier `m40.s` instruction contract was complete for that kernel source workload but not for the V6 standalone installation program. Historical execution remains the authority for extending the emulator surface.
- Added PDP-11/40 `NEG`/`NEGB` decode and execution. NZVC follows the handbook: N/Z from result; V set for the most-negative result (`100000` word / `200` byte); C cleared only for zero result and set otherwise.
- Added `cut7_cpu_extension_test.ai` with word, most-negative, zero, byte, and reserved-instruction formatting evidence.
- Reserved-instruction monitor output now renders the faulting PC and IR in octal (`PC ...`, `IR ...`) rather than exposing the Aiki decimal payload.
- No RK11, RK05, TM11, UNIBUS, media, or transfer semantics changed. Cut 7 remains ACTIVE pending local execution of the focused diagnostic and rerun of real `tmrk`.

### 2026-08-19 — Cut 7 standalone fault probe and demo convenience

- User validation of `cut7_cpu_extension_test.ai` passed 12/13; the only failure was the reserved-instruction formatting probe itself, which reached an older unparenthesized decoder range predicate and faulted with Aiki's left-to-right `cannot compare boolean and number` behavior before a PDP reserved-instruction value could be returned.
- Corrected the remaining comparison-range expressions of the same class in Experiment 004 by grouping each comparison explicitly. This is an Aiki evaluation-order repair, not a PDP semantic change.
- Added `demo V6_TAPE RK0` as a convenience command over the normal monitor operations. It attaches tape unit 0 read-only, attaches or creates writable disk unit 0, deposits the historical V6 TM bootstrap, and starts at `100000`. It does not bypass the machine or standalone program. The operator still performs CTRL-E, `run 0`, and `tmrk` manually.
- Demo setup is ordered tape-first so an invalid/missing tape cannot create a disk as a side effect. Focused diagnostic evidence checks this failure policy; successful tape boot remains covered by the existing `boot tape` and historical raw-media gates.
- Cut 7 remains ACTIVE. Exact next runtime evidence: rerun `cut7_cpu_extension_test.ai` and `cut7_rk_test.ai`; then use `demo <v6.tape> <rk0>`, CTRL-E, `run 0`, and retry real standalone `tmrk`.

### 2026-08-19 — Cut 7 performance profiling gate added

- Real standalone `tmrk` progressed correctly but exposed objectionable emulator throughput while executing the finite `CLR (R0)+ / CMP R0,R6 / BLO` memory-clear loop. CPU state showed genuine forward progress and eventually reached the `disk offset` prompt; this is a performance finding, not a correctness failure.
- Optimization is paused pending measurement. Added a CPU-only deterministic benchmark using the exact three guest instructions and no tape, disk, KL11, or observer broker.
- The performance sweep runs independent profiler processes at 1x, 2x, 10x, 50x, and 100x. One x is 256 loop iterations / 768 guest instructions; 100x is 25,600 iterations / 76,800 guest instructions, deliberately near the observed standalone workload scale.
- Each stage uses `aiki profile --counts`, preserving independent semantic counts plus elapsed/allocation/malloc/GC realization measurements. Results are written beneath `experiments/004-v6-emulator/results/cut7-perf/` and are not to be interpreted until all five stages are available.
- Code inspection before measurement identifies possible hot-path multipliers (ordinary RAM currently traverses the machine/UNIBUS path; mutable machine and RAM state use `store`), but these remain hypotheses. Do not optimize from inspection alone.
- Development-container limitation remains: no current `aiki` executable and Go 1.24 cannot be downloaded, so the profiling sweep must run user-side. Exact next action: run `experiments/004-v6-emulator/experiment/diagnostics/cut7_perf_sweep.sh` and review the five profiles before any performance edit.

### 2026-08-19 — Cut 7 accelerated realization profile

- User-side staged profiling of the exact standalone `CLR (R0)+ / CMP R0,R6 / BLO` loop established a nearly linear but extreme fixed cost. At 10x (7,680 guest instructions), elapsed time was 35.88s with ~18.5M Aiki calls, ~14.25M arithmetic operations, ~7.58M comparisons, ~5.14M iterations, ~17.9GB allocated, and ~448M Go mallocs. The evidence points to per-instruction semantic realization cost rather than scale-dependent accumulation.
- Inspection found the dominant candidate: Experiment 004 used pure-Aiki `bits/native` throughout decode, execution, PSW, width, memory, audit, and devices. This is architecturally valid but unsuitable as the selected realization for a bit-oriented CPU emulator hot path. `store` is already provider-backed through `_store_*`; there is no `store/ffi` package and none is invented here.
- Experiment 004 now explicitly selects `bits/ffi` and `bytes/ffi` throughout. The pure native libraries and native/FFI parity architecture are unchanged. This is an explicit workload realization choice, not a semantic shortcut or boundary leak.
- The accelerated staged sweep writes to `experiments/004-v6-emulator/results/cut7-perf-ffi/`, preserving the prior `cut7-perf/` native baseline for direct 1x/2x/10x/50x/100x comparison.
- Static evidence in the disposable Go-1.23 harness: all 42 Experiment 004 Aiki files parse; `go test ./engine/syntax/...` passes; performance runner shell syntax and `git diff --check` are clean. Authoritative Go 1.24/runtime gates remain user-side because the sandbox cannot download the required toolchain.
- Exact next evidence: rerun `experiments/004-v6-emulator/experiment/diagnostics/cut7_perf_sweep.sh` locally and compare semantic counts, elapsed, allocation, and malloc rates against the preserved native baseline before considering any further hot-path changes.

### 2026-08-19 — Cut 7 performance repair: remove linear audit tax

- FFI profiling remained nearly linear at 50x: 38,400 guest instructions in 58.25s, with ~36.84M Aiki calls, ~1.78M iterations, ~561M Go mallocs, and ~27.1GB allocated. Per-instruction semantic ratios were stable, confirming fixed hot-path cost rather than accumulating state.
- One-step source tracing found that the measured ~46 Aiki iterations per guest instruction were almost exactly explained by audit implementation: `record_instruction` linearly searched the 62-entry instruction manifest, and `record_psw_transition` scanned all 16 PSW bits after every instruction. The benchmark instruction mix (`CLR`, `CMP`, `BLO`) makes the expected instruction-search average plus the 16-bit scan line up with the profiler count.
- Audit instruction lookup is now constant-time by instruction symbol. `INSTRUCTIONS` remains the factual vocabulary authority; `validate_instruction_index()` checks the derived fast map against manifest order and is covered by the Cut 7 CPU-extension diagnostic.
- PSW auditing still stores full before/after/mask data and all 16 per-bit counters. The normal NZVC path checks bits 0-3 directly; upper bits 4-15 are scanned only when the transition mask actually changes an upper PSW bit. No audit information is discarded.
- UNIBUS/device advancement, operand shapes, machine/state representation, and memory routing are intentionally unchanged in this cut. Exact next evidence is the same staged FFI performance sweep, written separately beneath `results/cut7-perf-ffi-audit/`; only after measuring this audit repair should the next fixed-cost layer be changed.

### 2026-08-19 — Cut 7 machine-shaped execution refactor ACTIVE

- Post-FFI/post-audit profiling remained linear but expensive: at 50x, 38,400 guest instructions took 36.87s with ~26.5M Aiki calls, ~387M Go mallocs, and ~19.6GB allocated. The remaining cost is fixed representation/dispatch churn rather than scale-dependent accumulation.
- Architectural refinement: the emulator execution representation now follows the machine more directly. CPU state is one compact store; physical memory is word-backed while preserving byte-addressed PDP semantics; addressing operands are compact internal tuples; instruction decode is classified once per instruction.
- UNIBUS now has an ordinary-RAM fast path and a configuration-time I/O ownership table built from controller-declared backplane address ranges. Runtime RAM accesses do not poll TM11/KL11/RK11 `handles` functions. I/O accesses select the configured controller.
- Controller/device ownership is explicit: TM11 owns controller registers/commands and references TU10 devices; TU10 owns tape attachment/media/position. RK11 owns controller registers/commands/NPR and references RK05 drive devices; each drive owns its pack attachment/media state.
- Idle devices no longer receive unconditional per-instruction `advance` calls. UNIBUS maintains one pending-work flag; only active controllers are serviced. Machine state remains single-authority and deterministic; concurrency remains at host input/observer/media-control boundaries rather than allowing concurrent mutation of architectural state.
- Observer lifecycle repair: `show cpu|unibus|tape|rk|kl11` remains an in-monitor snapshot. `observe TYPE` (alias `open TYPE`) invokes the same reusable terminal launcher used by `showcase.sh`, allowing a closed observer window to be spawned again without affecting the machine.
- New focused diagnostic `cut7_architecture_test.ai` checks word-backed byte semantics, CPU I/O-page projection, and configured KL11 routing. The staged performance sweep now writes to `results/cut7-perf-machine-architecture/` so native, FFI, audit, and architecture measurements remain separate.
- Static evidence in a disposable Go-1.23 syntax harness: all 39 Experiment 004 Aiki files parse; `engine/syntax` parser tests pass; `bash -n` passes for `showcase.sh`, `observe/open.sh`, and the performance runner. Full authoritative runtime/Go-1.24 validation remains user-side because this environment cannot obtain the required Go 1.24 toolchain/dependencies.
- Exact next evidence: run `cut7_architecture_test.ai`, `cut7_cpu_extension_test.ai`, `cut7_rk_test.ai`, then the same staged `cut7_perf_sweep.sh`. If semantics remain green, compare 1x/10x/50x against the FFI+audit baseline before returning to the real `demo` -> CTRL-E -> `run 0` -> `tmrk` gate.

### 2026-08-19 — Cut 7 explicit fixed-width machine domain ACTIVE

- Profiling after the machine-shaped refactor still showed ~607 Aiki calls, ~18 store reads, ~14 store writes, and ~8,815 Go mallocs per guest instruction at 50x. Inspection showed that the remaining hot path repeatedly represented PDP words/registers/RAM cells as general Aiki exact rationals / `value.Value` store cells.
- A proposed transparent "small/fast Number" realization was considered and rejected before integration. It is SUPERSEDED: ordinary Aiki `number` remains exact rational with no hidden fixed-width/int/float representation contract. Machine-width behavior is an explicit imported capability, not a language numeric semantic.
- Accepted boundary: `machine/ffi` provides opaque fixed-width machine values and operations. Private provider kinds distinguish byte, 16-bit word, and 18-bit physical address, but `inspect` exposes only `<opaque>` and no `:word`, `:byte`, or `:addr18` language types are introduced. Conversion to/from exact Aiki `number` is explicit.
- `store/ffi` is a typed mutable machine-storage capability, not an accelerated arbitrary Aiki store. Word backing is `[]uint16`, byte backing is `[]uint8`, and 18-bit address backing is bounded host storage; cells carry only matching opaque machine values. Ordinary `store` remains unchanged for heterogeneous Aiki values and emulator metadata.
- Current serial cut migrates the CPU/RAM hot path: R0-R7, PSW, fetched instructions, effective addresses, operand values, and physical RAM remain opaque fixed-width values through ordinary execution. PDP RAM is a 16-bit word store addressed by opaque 18-bit byte addresses; byte access selects/updates a lane without rationalizing the word.
- Existing diagnostic/control APIs remain exact-number-facing (`deposit`, `examine`, register/PC/PSW access, standalone addressing/decode diagnostics). Execution-facing APIs use explicit `*_machine` / `*_word` forms so boundary crossings are visible in source and do not occur in the hot path.
- PSW auditing was also corrected to remain fixed-width during execution. The audit stores opaque before/after/mask values and counts NZVC changes with machine-domain predicates; exact-number conversion occurs only when the audit report is requested.
- Controllers are an explicitly retained compatibility island in this cut: TM11/KL11/RK11 still expose their legacy numeric register surfaces at the I/O-page boundary. Ordinary RAM and CPU execution do not cross that boundary. Controller-register migration is the next bounded representation cut after profiling this CPU/RAM change.
- EIS `MUL/DIV/ASH/ASHC` remains a documented compatibility island using exact-number arithmetic internally for its wider signed calculations. The common V6 `CLR/CMP/BLO` performance path and ordinary PDP word/byte instructions are fixed-domain end-to-end.
- Compatibility/runtime evidence in the disposable Go-1.23 harness: focused `machine/ffi` / `store/ffi` substrate tests pass; `engine/semantics/value`, runtime module policy, and primitive catalog pass. Full substrate has only the known fake-`flock` contention failure caused by the local stub, unrelated to this cut.
- A disposable locally built Aiki runtime passes every Experiment 004 diagnostic: Cut 1 42/42, Cut 2 54/54, Cut 3 73/73 + m40 114/114, Cut 4 31/31 + trace 4/4, Cut 5 39/39, Cut 6 24/24, Cut 7 architecture 10/10, CPU extension 16/16, fixed-domain 12/12, RK 47/47, and help 16/16. All 46 Experiment 004 `.ai` files parse under the authoritative grammar.
- Non-authoritative local 1x semantic profile after the fixed-domain + opaque-PSW-audit change: arithmetic 9,627; comparison 13,173; calls 272,400; iteration 999; index 34,789; store reads 8,713; store writes 8,935. The prior machine-architecture 1x baseline was arithmetic 34,465; comparison 39,306; calls 467,537; index 22,991; store reads 14,091; store writes 10,996. Wall-clock from the Go-1.23/stub executable is not comparable to the user's Go-1.24 runtime and is not acceptance evidence.
- Exact next evidence: user runs the unchanged scaling workload, now writing beneath `results/cut7-perf-fixed-domain/`, and compares 1x/2x/10x/50x against the prior machine-architecture baseline before controller migration or returning to real `tmrk`.

### 2026-08-19 — Cut 7 fixed-domain realization: intern finite machine values

- User-side fixed-domain profiling at 50x (38,400 guest instructions) measured 19.31s, ~13.54M Aiki calls, ~174.3M Go mallocs, and ~9.97GB allocated. Semantic work was substantially lower than the prior machine-architecture baseline, but the substrate still allocated ~4,540 objects per guest instruction.
- Inspection found a representation-level cause below the Aiki semantics: every `machine/ffi` operation and `store/ffi.get` constructed a fresh `*value.Opaque`, even though the private machine domains are finite (256 byte values, 65,536 word values, 262,144 18-bit physical addresses).
- The provider now interns all three finite machine domains at process initialization. Machine operations and fixed-store reads return canonical opaque values; equal fixed-width results therefore require no per-result heap allocation. The Aiki boundary is unchanged: values remain opaque, `number` remains exact rational, and no `:word`/`:byte`/`:addr18` language types are introduced.
- Focused substrate invariant verifies canonical identity for equal byte/word/address results and for fixed-store round trips. Disposable Go-1.23 compatibility evidence with local readline/flock stubs: focused `machine/ffi` / `store/ffi` tests pass. Authoritative Go-1.24 runtime evidence remains user-side.
- This cut intentionally does not change the remaining Aiki list/index structure. Exact next evidence is the unchanged Cut-7 staged profile; compare malloc/allocation reduction first, then continue with the separately identified operand/machine-state indexing tax.

### 2026-08-19 — Cut 7 structural hot-path binding ACTIVE

- User-side interning measurements showed fixed-width opaque-value interning was not the dominant remaining allocation cost: the 10x benchmark improved only from 4.430s to 4.136s, with mallocs and allocated bytes changing by roughly 0.3%; semantic counts were identical. Heap boxing of machine values is therefore ruled out as the principal remaining cost.
- The next measured target is Aiki structural churn: the fixed-domain 50x profile still executes about 353 Aiki calls and 45 index operations per guest instruction. Inspection found repeated rediscovery of `machine -> processor state / UNIBUS / audit` and construction/indexing of operand descriptor lists in the common CPU path.
- `run_bounded` now binds processor state, UNIBUS, and audit once for the run. Fetch works directly against bound state + bus. `CLR/CLRB`, `CMP/CMPB`, and all branch instructions use the bound path; other instruction families fall back to the proven general executor after the already-fetched instruction, preserving serial migration rather than duplicating the whole CPU.
- Addressing now provides direct bound read/write-by-specification operations. The common CLR/CMP path performs PDP addressing-mode side effects and the actual register/memory access without allocating `[kind, register, address]` operand descriptors. Existing descriptor-based APIs remain for diagnostics and instruction families not yet migrated.
- Added `cut7_structural_hotpath_test.ai`, which compares twelve instructions of the exact `CLR (R0)+ / CMP R0,R6 / BLO` loop under legacy `step` and bound `run_bounded`, including registers, PC, PSW, memory, instruction/mode audit counts, step count, and machine time.
- Performance evidence for this realization is isolated beneath `results/cut7-perf-structural-hotpath/`. Exact next evidence: run the focused structural test and existing Cut 7 semantic diagnostics, then profile 1x/10x. The acceptance signal is a material reduction in `index` and `call`; store/counter policy is intentionally unchanged in this serial cut.
- Disposable-runtime semantic evidence after the structural hot-path change: 1x calls fell from 272,400 to 228,369 and indexes from 34,789 to 19,687; 10x calls were 2,269,713 and indexes 194,791. Store reads/writes remained exactly at the fixed-domain baseline (1x 8,713/8,935; 10x 87,049/87,271), confirming that this serial cut removed list/machine traversal without changing scalar-store policy. Wall-clock/allocation figures from the Go-1.23 stub runtime are not comparable to the user's authoritative build.
- Disposable semantic gate: `cut7_structural_hotpath_test.ai` 27/27; fixed-domain 12/12; architecture 10/10; CPU extension 16/16; RK 47/47. Full Experiment 004 parse count is 47 Aiki files. User-side 1x/10x profiling remains the acceptance evidence for actual elapsed/allocation behavior.

### 2026-08-19 — Cut 7 execution-bookkeeping store ledger and counter blocks

- User-side structural profiling left the exact `CLR (R0)+ / CMP R0,R6 / BLO` workload at 10x with 87,049 general-store reads and 87,271 writes. Static accounting reconciled those operations almost entirely to emulator bookkeeping rather than PDP machine storage: UNIBUS transaction counters, running/waiting flags, steps/time, audit instruction/mode/PSW counters, last-PSW capture, and the pending-device flag.
- This establishes a representation boundary: PDP RAM/register words remain on typed fixed-width `store/ffi`; heterogeneous configuration/controller metadata may remain on ordinary `store`; hot scalar execution bookkeeping must not perform `store.get -> Aiki arithmetic -> store.set` on every guest instruction.
- `store/ffi` now provides explicit provider-backed non-negative counter blocks with `new_counter`, `counter_get`, `counter_set`, and `counter_add`. `counter_add` performs the increment within the provider so the hot path does not materialize a get/add/set cycle in Aiki. This does not add an Aiki integer type and does not alter exact-rational `number` semantics.
- CPU running/waiting/suspended flags and steps/time, UNIBUS DATI/DATO/DATOB/NPR counters and pending-work flag, and audit instruction/mode/PSW counters now use counter blocks. Audit last-PSW before/after/mask remains fixed-width word storage; the last instruction kind is stored as a counter-coded manifest index and translated back to the symbol only at observation.
- Ordinary `store` remains in the UNIBUS configured I/O-route table because that structure is cold configuration/dispatch state; normal RAM traffic does not consult it. No controller/device semantics changed.
- Disposable runtime semantic evidence: structural hot-path 27/27, fixed-domain 16/16, architecture 10/10, CPU extension 16/16, RK 47/47. In the local 10x semantic profile, general-store traffic collapsed from 87,049/87,271 reads/writes to 9/117, identical at 1x and 10x and therefore initialization-only. Calls fell from 2,269,713 to 2,108,410 and arithmetic from 92,571 to 43,928. Wall-clock from the Go-1.23/stub runtime is not comparable to the user's authoritative Go-1.24 build.
- Exact next evidence: rebuild locally (Go/runtime changed), rerun the focused fixed-domain/structural/RK diagnostics, then profile 1x/10x. Acceptance signal is near-flat general-store counts across scale plus preserved visible audit/UNIBUS/steps results.

### 2026-08-19 — Cut 7 instruction-path flattening

- User-side bookkeeping profiling left the 10x `CLR (R0)+ / CMP R0,R6 / BLO` workload at 2,108,410 Aiki calls, 176,869 indexes, and initialization-only general-store traffic (9 reads / 117 writes). The next serial target was therefore the common CPU execution call graph rather than storage representation or bookkeeping.
- The bound hot path now decodes the instruction fields actually consumed by the modeled hardware once. `CMP/CMPB` extract source/destination mode/register fields directly from the fetched instruction and pass those fields to addressing; `CLR/CLRB` do the same for their destination. Addressing exposes `read_decoded_bound` / `write_decoded_bound` so the hot path no longer constructs an operand specification only to split it back into mode/register immediately.
- Branches now classify directly from the branch opcode byte and evaluate the condition from PSW bits without routing through the general instruction decoder and then a second symbol-to-condition dispatch. CLR/CMP NZVC updates on the bound path write the four fixed-width PSW bits directly rather than traversing the generic PSW helper chain.
- The general decoder/executor remains the compatibility path for instruction families not yet migrated; diagnostic/control APIs are unchanged. No PDP semantics, fixed-width representation, store/counter policy, controller behavior, or observer behavior changed.
- Disposable semantic evidence: `cut7_structural_hotpath_test.ai` 27/27; fixed-domain 16/16; architecture 10/10; CPU extension 16/16; RK 47/47; all 47 Experiment 004 Aiki files parse under the authoritative grammar.
- Disposable semantic profile at 10x: calls 1,706,490 (from 2,108,410, ~19% lower), arithmetic 20,888 (from 43,928, ~52% lower), comparisons 105,327 (from 128,367, ~18% lower); indexes remained 176,869 and general-store traffic remained 9/117. Wall-clock/allocation figures from the Go-1.23/stub runtime are not comparable to the user's authoritative build.
- Exact next evidence: user reruns 1x/10x on the normal Go-1.24 build. If semantic counts match, profile/trace the remaining 176,869 index operations separately; this cut deliberately does not combine that next structural target.

### 2026-08-19 — Cut 7 source-attributed component binding

- User-side post-flattening profiling left the 10x `CLR (R0)+ / CMP R0,R6 / BLO` workload at 1,706,490 Aiki calls and 176,869 index operations, with ordinary-store traffic already initialization-only (9 reads / 117 writes). The next serial target was therefore source-attributed structural indexing rather than further representation or store changes.
- Added `cut7_perf_sites.ai`, which runs the exact benchmark body under `profile.measure` and reports the hottest `:call` and `:index` source sites. Setup/validation occur outside the measurement interval. This uses the existing profiling source-attribution contract rather than adding runtime instrumentation.
- The 1x attribution identified repeated component rediscovery as the dominant index source: `state.words` 6,398 indexes, `state.flags` 2,308, `state.counts` 1,536, `unibus.physical_memory` 1,024, `unibus.counts` 1,024, and `unibus.pending` 768. These six sites accounted for 13,058 of the prior 19,687 local 1x indexes (~66%). Audit store selection was the next remaining index class.
- `run_bounded` now resolves the CPU word/flag/count stores and UNIBUS memory/count/pending stores once per run. Bound fetch/addressing/CLR/CMP/branch paths receive those owning stores directly. Ordinary RAM accesses use a bound UNIBUS fast path; I/O-page accesses still fall back to the configured controller-routing authority. No controller, device, audit, number, machine-value, or store representation changed.
- Added bound state operations for register/PC/PSW/flags/completion and bound UNIBUS read/write/advance operations. These are execution-only APIs; existing diagnostic/control facades remain unchanged.
- Disposable semantic gate: structural hot path 27/27, fixed-domain 16/16, architecture 10/10, CPU extension 16/16, RK 47/47.
- Disposable semantic profile after the component-binding cut: 1x calls 136,979 (from 172,026), comparisons 3,699 (from 10,863), indexes 4,843 (from 17,893), store 9/117 unchanged. At 10x: calls 1,355,795, comparisons 33,651, indexes 46,315, store 9/117. Wall-clock/allocation from the Go-1.23 stub runtime remains non-authoritative.
- Exact next evidence: user runs 1x/10x on the normal Go-1.24 build. The next source-attributed target is now audit store selection plus the remaining call-heavy fault/equality/PSW machinery; do not fold that next cut into this one before user-side evidence.

### 2026-08-19 — Store intent preserved; audit components bound

- User restated the intended Aiki `store` abstraction: `store` is isolated mutable mapped memory, meant to be extremely cheap and addressed through the existing functional access surface. It is not intended to become a generic object container or to pay collection-style overhead on every access. If isolation guarantees single authority, per-access mutex synchronization is redundant; synchronization belongs at the isolation/ownership boundary. This is a durable Aiki runtime follow-on and is intentionally not mixed into the current PDP serial performance cuts unless profiling directly implicates `store` again.
- After source-attributed CPU/UNIBUS component binding, the next remaining index class was audit aggregate selection. `run_bounded` now resolves the six audit stores once (instruction counts, source/destination modes, PSW-change counts, last-kind, last-PSW words) and passes the owning stores directly to bound audit operations.
- Audit semantics are unchanged: instruction/mode counts, all 16 PSW-change counters, and full last before/after/mask data remain available. The general diagnostic/control audit API remains intact; only the execution path uses the bound forms.
- Disposable semantic gate remains green: structural hot path 27/27, fixed-domain 16/16, architecture 10/10, CPU extension 16/16, RK 47/47.
- Disposable semantic profile after audit binding: index collapsed from 4,843 at 1x / 46,315 at 10x to 246 total at both scales, proving essentially all per-instruction list indexing has been removed. Calls and general-store counts are unchanged; the next source-attributed target is call-heavy fault recognition and PSW/audit machinery.

### 2026-08-19 — Cut 7 direct shaped-fault recognition

- After audit components were bound, source attribution showed repeated PDP fault recognition as the next avoidable call chain: `is_fault` called `shape` and `equal` several times per guest instruction even though PDP faults have one exact shaped-list form.
- `execute.ai` now recognizes `[@pdp_fault, kind, detail]` directly with Aiki pattern matching. No PDP-specific substrate primitive was added; fault representation and propagation remain entirely in Aiki.
- Disposable semantic gate remains green: structural hot path 27/27, fixed-domain 16/16, architecture 10/10, CPU extension 16/16, RK 47/47.
- Disposable 10x semantic profile: calls fell from 1,355,801 to 1,232,921 (~9%); index remained 246 total and general-store traffic remained 9/117. Next attribution target is the remaining PSW/audit/machine-FFI call surface.

### 2026-08-19 — Cut 7 call-site control cleanup

- After audit binding and direct shaped-fault matching, source attribution showed a remaining class of call overhead caused by control tests expressed through `equal(...)` rather than by machine work: CPU running/waiting flags, audit source/destination role selection, fetch fault recognition, idle-device pending checks, and hot opcode classification.
- Hot audit mode recording now has direct source/destination entry points, avoiding role-symbol comparisons in the execution path. Fetch uses shaped-pattern recognition for PDP faults. Counter flags use direct numeric comparisons. Bound opcode classification uses `match` dispatch rather than repeated `equal` calls.
- No machine representation, store policy, controller/device semantics, audit data, or fault representation changed. This is an Aiki control-flow simplification only.
- Disposable semantic gate remains green: structural hot path 27/27, fixed-domain 16/16, architecture 10/10, CPU extension 16/16, RK 47/47.
- Disposable 10x semantic profile after this cleanup: calls 1,094,677 (from 1,232,921 after direct fault matching, and 1,355,801 before audit/fault cleanup); index remains 246 total; general-store traffic remains 9/117. Comparison semantic counts rise because former `equal(...)` function calls are now direct comparisons/match dispatch; this is expected and intentionally trades function overhead for primitive comparison work.


### 2026-08-20 — Cut 7 PSW-audit no-change fast path ACTIVE

- Source attribution after call cleanup left PSW/audit machine-FFI calls as the next measured hot-path class. Branch instructions do not alter the PDP-11 PSW, yet the audit path still performed XOR + per-bit delta inspection and rewrote the full transition record on every branch.
- Added an Aiki-level `record_psw_unchanged_bound` path. Known PSW-preserving instructions can now preserve the exact last-transition report (`before == after`, mask zero, last kind) without invoking PSW delta analysis. No PDP semantics or audit observability changed.
- The exact `CLR/CMP/BLO` benchmark uses this path for BLO only; CLR/CMP continue through full PSW-delta auditing. This is intentionally a serial, source-attributed call-reduction cut.
- Separate durable runtime follow-on remains unchanged: general `store` is intended as isolated mutable mapped memory; per-access mutex synchronization should be removed if isolation already guarantees single authority.

### 2026-08-20 — Cut 7 live bounded execution and zero-wrapper FFI

- Source attribution showed that simple FFI modules were paying an interpreted Aiki lambda frame merely to forward to substrate primitives. `machine/ffi`, `store/ffi`, the primitive entries in `bits/ffi`, and `bytes/ffi` now bind one-to-one substrate functions directly; policy-bearing helpers such as `store/ffi.snapshot` remain Aiki functions.
- The trusted bounded PDP path addresses already-bound CPU/audit/UNIBUS typed stores directly and gives ordinary RAM the first UNIBUS branch before I/O-page dispatch. No PDP instruction semantics moved into the substrate.
- The interactive `aiki-pdp` monitor now runs bounded slices (128 guest instructions per host turn) rather than returning through the monitor loop after every guest instruction. This is the path profiled by the Cut 7 performance diagnostic.
- KL11 host output is queued after characters leave TPB, so bounded slices cannot overwrite console output before the host drains it. The PDP-visible READY contract is preserved.
- New `cut7_live_slice_test.ai` proves queued A/B output ordering and architectural HALT within a 128-instruction slice (16/16 assertions).
- Disposable semantic profile at 10x: calls 1,040,917 -> 541,586; index 246 -> 258; general store 9 reads / 119 writes (setup-level). Wall-clock from the disposable Go 1.23/stub build is not acceptance evidence.
- Preserve as a separate runtime-design follow-on: `store` was intended as isolated mutable mapped memory. The current general store permits crossing `spawn` and therefore uses mutexes. Reconcile the sharing/isolation contract before removing synchronization; do not conflate that language/runtime correction with PDP emulator tuning.

### 2026-08-20 — Adaptive exact Number proposal accepted; Cut 0 ACTIVE

- Accepted `proposals/adaptive-exact-number-representation.md` as the controlling numeric optimization proposal. `proposals/aiki-small-rational-fast-path-proposal.md` is now `SUPERSEDED` and retained as design history.
- Locked the semantic distinction: the binary64 carrier is not a user-visible float or permission to round. A finite host binary64 bit pattern may be retained as an exact dyadic rational representation of the value already returned by the host; ordinary arithmetic must promote rather than round unless exactness is cheaply certified.
- Locked the systems boundary: adaptive ordinary `Number` and the fixed-width machine FFI domain are complementary. PDP-11/7094 interiors remain opaque machine values and must not be routed back through ordinary Number semantics.
- Representation candidates remain evidence-gated. Any candidate tier that does not justify its complexity by measured coverage/performance is removed.
- Cut 0 inventory is recorded in `docs/adaptive-number-cut0-audit.md`: 26 production files and 10 test files currently depend directly on the `Number.Val`/`big.Rat` representation. The leakage is broad in location but narrow in semantic operations, making a Number-owned authority surface feasible.
- Added a durable baseline benchmark surface for construction, integer/rational arithmetic, comparison, and division. A disposable Go 1.23.2 diagnostic run confirms substantial allocation on current `big.Rat` common paths, but it is not authoritative project evidence.
- Critical-path gate remains user-side: repository requires Go 1.24 and the analysis environment cannot download that toolchain/dependencies. Run the focused semantic corpus and the Go 1.24 baseline benchmark recorded in the audit; if green, Cut 0 becomes `GATED` and Cut 1 becomes `ACTIVE`.

### 2026-08-20 — Adaptive Number implementation tranche ACTIVE

- Cut 0 is now `GATED` on the authoritative Go 1.24 project host. Focused semantic tests passed. Baseline measurements: integer construction ~78 ns / 40 B / 5 allocs; integer add ~190 ns / 216 B / 7 allocs; rational add ~193 ns / 216 B / 7 allocs; integer multiply ~128 ns / 120 B / 5 allocs; integer compare ~67 ns / 96 B / 2 allocs; rational division ~136 ns / 120 B / 5 allocs.
- Cut 1 implementation candidate establishes `Number` as the semantic authority. The concrete `*big.Rat` field is private; evaluator, ordering/equality, indexing, HAL consumers, contract tests, and property tests no longer depend on `Number.Val`. Explicit Number-owned operations now cover exact arithmetic, compare/equality, sign/zero, integer extraction, numerator/denominator, host binary64 conversion, construction, and canonical rational inspection.
- Cut 2/3 implementation candidate adds hidden small-integer and compact-rational representations. Machine overflow or unsafe compact-rational arithmetic promotes to arbitrary precision rather than wrapping. Randomized differential tests compare compact arithmetic and ordering against `big.Rat`.
- Disposable Go 1.23 value-package evidence after compact representation: integer construction ~29 ns / 32 B / 1 alloc; integer add ~38 ns / 32 B / 1 alloc; rational add ~59 ns / 32 B / 1 alloc; integer multiply ~40 ns / 32 B / 1 alloc; integer compare ~6 ns / 0 alloc; rational division ~53 ns / 32 B / 1 alloc. These figures are directional only; authoritative Go 1.24 evidence is still required.
- Cut 4/6 implementation candidate adds the finite binary64 carrier strictly inside `Number`. It stores the exact dyadic rational denoted by a host-returned finite bit pattern; `sin`, `cos`, and `sqrt` may return that carrier without immediate `big.Rat` expansion. NaN and infinities are rejected. Ordinary `+`, `-`, `*`, `/` do not use rounded binary64 arithmetic; binary-carrier operands fall back to exact rational computation unless a later exactness certification is accepted.
- The old no-float representation invariant is being replaced by the semantic invariant actually intended: float machinery may exist only inside Number authority as an exact carrier/host boundary; float paths outside Number and rounded ordinary arithmetic inside Number are rejected. Representation-specific contract/property docs are being reconciled accordingly.
- Cut 5 remains conservative: no certified binary arithmetic has been admitted. This is intentional, not a missing optimization. The carrier itself does not authorize arithmetic rounding.
- Local environment can compile/test `engine/semantics/value` under a temporary Go 1.23 compatibility check; full repository validation remains authoritative on the user's Go 1.24 tree because this environment lacks cached external dependencies. Continue implementation without per-cut interruption, but do not mark Cuts 1+ `GATED` until the integrated Go 1.24 gate is supplied.
- Focused disposable compile/test with local stubs for unavailable `readline`/`flock` dependencies is green for `engine/semantics/value`, evaluator, numeric substrate consumers, contract, property, boundary, and exact-number invariant. The unrelated file-lock exclusivity test is not meaningful under the stub and is excluded from this evidence.
- Critical path is now authoritative Go 1.24 integration on the real tree. Apply the adaptive-number tranche, rebuild, then run the focused semantic/invariant gate and adaptive benchmarks before full `make validate`. Do not admit certified binary arithmetic unless later measurement proves both exactness and value.

### 2026-08-20 — Adaptive Number Cuts 1–4/6 gated; Cut 5 candidate

- Authoritative Go 1.24 focused integration is green across value, evaluator, substrate, contract, property, boundary, and invariant packages after the adaptive-number tranche.
- Authoritative adaptive benchmarks on the Ryzen 7 7840HS: integer construction ~22 ns / 32 B / 1 alloc; integer add ~28 ns / 32 B / 1 alloc; rational add ~41 ns / 32 B / 1 alloc; integer multiply ~29 ns / 32 B / 1 alloc; integer compare ~4.7 ns / 0 alloc; rational division ~38 ns / 32 B / 1 alloc; binary carrier construction ~21 ns / 32 B / 1 alloc. Cuts 1–4 and host-boundary Cut 6 are therefore gated.
- The first binary64 ordinary-arithmetic fallback measured ~713 ns / 840 B / 25 allocs because failed certification expanded both exact dyadic carriers immediately through `big.Rat`. The Cut 5 candidate now first re-expresses a binary carrier as a compact exact rational when its exact numerator/denominator fit machine storage. Common host values such as binary64 0.1 therefore fall back exactly through compact rational rather than arbitrary precision.
- Disposable directional evidence after that change: common rounded binary add fallback ~70–72 ns / 32 B / 1 alloc; certified exact binary add ~30 ns / 32 B / 1 alloc; certified exact binary multiply ~34 ns / 32 B / 1 alloc. Truly extreme carriers that cannot fit compact rational still use `big.Rat` (~2.2 us / 2600 B / 29 allocs locally), preserving the intended arbitrary-precision escape path.
- Cut 5 exactness certification currently admits binary64 addition/subtraction only when TwoSum proves zero rounding residue, and multiplication only when exact dyadic significand/exponent analysis proves the product is binary64-representable. A prior FMA-based multiplication certificate was rejected after differential testing exposed underflow false positives.
- Randomized differential tests compare every certified binary operation and every compact binary64 conversion against `big.Rat`; subnormal boundary tests are included. Rounded ordinary arithmetic such as binary64-carrier 0.1 + 0.2 remains forbidden from retaining a rounded binary64 result.
- Cut 5 remains ACTIVE pending authoritative Go 1.24 integration of this delta. Cut 7 workload coverage follows; do not add certified binary division unless measured coverage justifies it.

### 2026-08-20 — Adaptive Number Cut 5 gated; Cut 7 realization profiling ACTIVE

- Authoritative Go 1.24 binary measurements gate Cut 5: binary carrier construction ~21 ns / 32 B / 1 allocation; certified exact add ~22 ns / 32 B / 1 allocation; certified exact multiply ~27 ns / 32 B / 1 allocation. Common failed certification now falls exactly through compact rational at ~52 ns / 32 B / 1 allocation rather than immediately expanding through `big.Rat`; only genuinely large dyadic cases pay the arbitrary-precision escape (~1.85 us / 2209 B / 26 allocations on the measured host).
- Certified division remains deliberately unshipped. Local directional evidence says it can be faster, but Cut 7 must first show that binary division is common enough in representative Aiki workloads to justify another exactness-proof path.
- Cut 7 adds hidden Number-realization observation to the existing profiler. The probe is evaluator-side and executes only when profiling counters are enabled; ordinary Number operations acquire no global hook, atomic counter, or representation-check overhead.
- Profile output now distinguishes arithmetic results carried as small integer, compact rational, binary carrier, or big rational, plus certified binary operations, binary fallbacks, and promotions into big rational. These are runtime realization facts, not new Aiki semantic kinds or user-visible numeric types.
- Exact next evidence: rebuild and run representative `aiki profile --counts` workloads, including the PDP diagnostic as a stress witness. Use representation distribution to decide whether certified division or any further representation mechanism earns its complexity.

### 2026-08-20 — Adaptive Number Cut 7 gated; representation set frozen

- Authoritative workload coverage gates Cut 7. The three-level self-host witness recorded 1,122,252 small-integer arithmetic results and no other Number realization while executing 1,289,910 arithmetic events and 8,701,738 calls. This establishes small integer as the dominant realization for ordinary interpreter machinery.
- Experiment 004 PDP-11 Cut 7 at 10x / 7,680 guest instructions recorded 20,834 small-integer Number results and no rational/binary/big results while the machine interior remained in the distinct fixed-width FFI domain. Against the same 541,586-call workload before adaptive Number, elapsed fell from ~2.534 s to ~1.924 s, allocation from ~1.667 GB to ~1.302 GB, and mallocs from ~26.47 M to ~21.12 M. Adaptive Number and the machine domain are therefore complementary rather than competing.
- The rational witness recorded 300,001 small-integer and 200,004 compact-rational arithmetic results with zero big-rational promotion while preserving exact outputs `0`, `3/10`, and `1`. Compact rational survives its evidence gate.
- The corrected `math/ffi` witness recorded 399,998 binary-carrier call returns. Arithmetic realization was 200,002 small integer, 54,486 compact rational, 145,436 binary carrier, and 76 big rational. Of 299,997 binary attempts, 245,435 were certified exact and 54,562 fell back exactly; only 76 promoted to arbitrary precision. The binary carrier and certified add/subtract/multiply survive their evidence gate.
- Certified binary division is explicitly not admitted. Common exact fallback is already ~52 ns / 32 B / 1 allocation on the authoritative host, and workload coverage does not justify another exactness-proof path.
- Durable measurements and interpretation are recorded in `docs/adaptive-number-results.md`. `extra/profiling/` now owns the self-host, rational, and host-math witness programs.
- Cut 8 is ACTIVE for documentation/invariant reconciliation. The remaining critical path is the strongest whole-tree validation; no further representation machinery is planned.
- Historical Aug 19 notes rejecting a transparent small/fast Number describe the decision at that time, before the semantic-boundary distinction was clarified and the adaptive proposal was accepted. They are retained as history, not current architecture.


### 2026-08-20 — Adaptive Number COMPLETE

- Whole-tree `make validate` passed after final profiling/treecheck
  reconciliation. Cuts 8 and 9 are `GATED`; the controlling Adaptive Exact
  Number proposal is `COMPLETE`.
- Surviving realizations are small integer, compact rational, exact finite
  binary64 carrier, and `big.Rat` escape. Certified binary add/subtract/multiply
  remain; certified division was not admitted because workload evidence did not
  justify it.
- The final architectural invariant is: **The number is exact. The
  representation is negotiable.**
- The fixed-width machine FFI domain remains distinct from ordinary Number.
- Next runtime investigation moves away from numeric representation and into the
  larger call/allocation/runtime-cost surface exposed by the self-host and
  PDP-11 profiling witnesses.


### 2026-08-20 — Adaptive Persistent List project ACTIVE

- New authoritative baseline is branch `runtime-optimization` at `b829e2c` (`call/allocation work finished`). Three-level self-host baseline: 14.427563993 s, 25,005,019,784 allocation bytes, 50,560,133 mallocs, 829 GC cycles. PDP-11 Cut 7 10x regression baseline: 1.562006621 s, 1,040,319,496 allocation bytes, 16,463,419 mallocs, 33 GC cycles.
- Created project branch `adaptive-persistent-list` and accepted `proposals/adaptive-persistent-list-representation.md`. Controlling invariant: **The list is persistent. The representation is negotiable.**
- Delivery policy is two user gates only unless a genuine semantic contradiction, baseline inconsistency, or blocking validation failure requires input: Gate 1 after complete semantic implementation; Gate 2 after workload evidence/reconciliation. Routine implementation/test fixes are not user stops.
- Audit found 116 direct `.Elements` uses in current production/test surfaces but only one production mutation through an existing list (`builtins_workdir.go`). Tranche A will avoid a wholesale read migration: the existing `Elements` slice may remain an immutable logical-prefix view while adaptive ownership metadata stays private. Mutation authority must move behind List methods.
- `rest`/slice aliasing is load-bearing: a flat list derived by subslicing has no mutation authority over spare capacity. Appending to a flat/rest-derived list must promote by copying its logical prefix. Tests must separately cover append-to-rest-derived and append-to-original-after-rest.
- Rejection condition sharpened: if historical-prefix forks materially dominate frontier extensions, or copied-element volume remains high enough to erase linear-append benefit, reject/simplify the frontier representation. Do not compensate with trees/ropes/builders inside this proposal.
- Exact next action: implement flat-to-frontier promotion, synchronized frontier extension/growth, historical fork, profiling counters, and differential/alias/concurrency tests continuously to Critical Gate 1.


### 2026-08-20 — Adaptive Persistent List Tranche A implemented; Gate 1 pending

- Implemented private synchronized frontier backing while retaining `List.Elements` as an immutable logical-prefix compatibility view. Flat lists promote by copying; frontier append extends/grows amortized; append from a historical prefix forks. Older wrappers remain semantically immutable because their logical slice length cannot observe newly published backing slots.
- `rest` remains a flat subslice with no frontier authority. Appending to a rest-derived list therefore promotes by copying its logical prefix. Tests separately cover append-to-rest-derived and append-to-original-after-rest.
- Removed the one production in-place `List.Elements[i]` mutation (`builtins_workdir.go`) and added a source invariant rejecting direct production List.Elements assignment outside value authority. Read-only direct consumers remain permitted during this tranche; wholesale materialization/migration was intentionally avoided.
- Added a lightweight probe-aware substrate call capability so `_append` can report hidden realization facts without becoming EvalContext-requiring. CLI profiling now reports frontier promotions/extensions/growth/forks plus copied elements and backing slots allocated; Aiki-visible profile.measure/counts shapes remain unchanged.
- Added randomized persistent-list differential testing, long linear history preservation, historical fork, shape preservation, rest aliasing, same-frontier concurrent append, focused substrate realization tests, and `extra/profiling/adaptive-list.ai`.
- Disposable local compatibility evidence: Go 1.23 value/evaluator/invariant tests green; focused substrate adaptive/registration tests green with local readline/flock stubs; `go test -race ./engine/semantics/value -run TestAdaptiveList` green. Full substrate under fake flock fails only the expected lock-exclusivity test. Environment cannot fetch Go 1.24, so authoritative Gate 1 is still pending.
- Critical Gate 1 next: apply the cumulative Tranche A overlay to the authoritative Go 1.24 tree, rebuild, run `make validate`, and run the focused adaptive-list profile once. Stop only if correctness/invariant validation fails or profile counters expose a semantic contradiction.


### 2026-08-21 — Adaptive Persistent List COMPLETE

- Critical Gate 1 passed on the authoritative Go 1.24 tree: `make validate`
  green, adaptive-list race tests green, and the focused 100,000-append witness
  showed 100,000 frontier extensions, 15 grows, one historical fork, and
  linear-scale copied-element volume.
- Critical Gate 2 passed. Three-level self-host improved from 14.4276 s,
  25.005 GB allocated, 50.560 M mallocs, and 829 GC cycles to 10.6196 s,
  8.902 GB allocated, 50.402 M mallocs, and 267 GC cycles.
- Self-host list realization: 52,928 promotions; 209,407 frontier extensions;
  4,039 grows; **0 historical forks**; 274,328 copied elements; 760,368 backing
  slots allocated.
- PDP-11 Cut 7 10x remained materially flat: 1.5620 s -> 1.5694 s and
  1.040319 GB -> 1.040368 GB, with unchanged semantic/call counts.
- Final `make validate` passed.
- The adaptive persistent-list proposal is `COMPLETE`. The surviving
  representation set is flat + synchronized frontier + historical fork.
  No trees, ropes, builders, small-list inline form, or parser-specific
  machinery were admitted.
- Architectural invariant: **The list is persistent. The representation is
  negotiable.**

### 2026-08-21 — Runtime optimization synthesis and post-tag history hygiene

- Added `docs/runtime-optimization-results.md` as the cumulative runtime record.
  It distinguishes the call/runtime tranche's allocation-frequency problem from
  adaptive lists' allocation-volume problem and records the overall self-host
  improvement from 19.3947 s / 28.291 GB / 110.604 M mallocs / 899 GC cycles to
  10.6196 s / 8.902 GB / 50.402 M mallocs / 267 GC cycles: about 45.2% lower
  elapsed, 68.5% lower allocated bytes, 54.4% fewer mallocs, and 70.3% fewer GC
  cycles for unchanged semantic work.
- Recorded the general architectural rule in `docs/decisions.md`: semantic
  properties are authoritative; physical representation is negotiable. Current
  demonstrated drivers are **the number is exact; the representation is
  negotiable** and **the list is immutable; the representation is negotiable**.
  Persistence remains the list append/branch property the hidden representation
  must preserve.
- Added `make historycheck` and pre-push enforcement for disposable post-tag
  session/proposal artifacts. Tracked cruft and unpublished historical-only
  cruft fail; historical-only cruft already reachable from remote refs warns
  rather than triggering automatic history rewriting.
- `ai/sessions/` is retired except for its README tombstone. Per-session folders
  belong in neither the current tree nor private post-tag history before the next
  release tag.


### 2026-08-21 — Alpha-36 runtime realization survey ACTIVE

- New authoritative baseline is release `v0.4.0-alpha-36` at merge commit
  `875bdf0`. Three-level self-host baseline remains 10.619609147 s,
  8,901,681,936 allocated bytes, 50,401,888 mallocs, and 267 GC cycles; PDP-11
  Cut 7 10x remains the systems comparison witness at 1.569385077 s,
  1,040,367,792 allocated bytes, 16,463,466 mallocs, and 34 GC cycles.
- Started `proposals/runtime-realization-survey.md`. This is an attribution
  project, not an implementation project: it must account for the dominant
  remaining allocation-space and allocation-object families before proposing
  another adaptive representation. Strings/runes are a static candidate, not a
  conclusion.
- Added `extra/profiling/runtime-realization-survey.sh` to collect self-host and
  PDP allocation profiles plus flat/cumulative `alloc_space` and
  `alloc_objects` tables. The survey has one planned critical gate: semantic
  family selection after attribution.
- Reviewed `ai/README.md` against the retired-session policy and corrected stale
  handoff language that still referred to per-session `README.md`/`summary.md`
  artifacts and an `ai-session.tgz` handoff. Durable restart state remains in
  `docs/session-history.md`; no per-session directories are to be created.
- Exact next action: run the allocation survey on the authoritative alpha-36
  build, classify the leading self-host/PDP sites into semantic realization
  families, and stop only when the family-selection gate is ready.
- Local validation limitation for this survey setup: the extracted alpha-36 tree
  requires Go 1.24 and this sandbox cannot fetch the toolchain, so repository
  `make treecheck`/build could not run here. The survey helper passed shell
  syntax validation and the tree passed `git diff --check`; authoritative
  profiling and repository validation remain on the project host.


### 2026-08-21 — Alpha-36 runtime realization survey selects string observation

- Runtime-realization survey completed on the alpha-36 baseline.
- Three-level self-host: `evalStringIndex` owns 6.171 GB / 73.2% of allocation
  space by repeatedly materializing `[]rune` for single-rune indexing.
- Selected next project: `proposals/immutable-string-observation-realization.md`.
- Initial design keeps flat immutable UTF-8 strings. Rune indexing, length,
  first-rune access, `ord`, and rune-wise comparison are centralized as
  non-materializing observations.
- No rune cache or adaptive string representation is admitted yet. Such a
  representation requires post-fix evidence that scanning rather than
  allocation is the remaining bottleneck.
- PDP-11 survey separately exposes parser failure bookkeeping as its dominant
  allocation family; defer that concern rather than mixing it into the string
  project.
- Governing statement: **The string is immutable. Observation need not
  materialize it.**


### 2026-08-21 — Immutable string observation focused witness PASS

- Runtime realization survey selected string indexing because
  `evalStringIndex` accounted for about 6.17 GB / 73.2% of self-host allocated
  bytes.
- The implementation centralizes rune-aware observation without introducing a
  second string representation.
- Corrected focused witness returned 1,538 expected hits over 100,000 indexed
  observations of a 65-rune mixed-width UTF-8 string.
- Semantic distinction recorded: string indexing and `first(string)` return
  `rune`; a one-character literal remains `string`.
- Focused run: 385.94 ms, 106.96 MB allocated, 4.020 M mallocs, 8 GC cycles.
- Final gate remains the post-change self-host/PDP allocation survey and
  whole-tree validation.


### 2026-08-21 — String observation static closure complete

- Audited remaining `[]rune` conversions after the immutable-observation
  tranche. Remaining conversions are transformation/materialization operations,
  rune-literal decoding, symbol ordering, or separate string APIs; the measured
  observation paths no longer materialize whole strings.
- Added an invariant covering string indexing, `first`, `length`, `ord`, and
  `value.String` rune observation methods, plus natural string ordering
  delegation through `CompareRunes`.
- No alternate string representation has been introduced.
- Final evidence gate remains the post-fix self-host/PDP allocation survey and
  `make validate`.
- If the former 6.17 GB `evalStringIndex` site disappears, the old residual
  self-host candidates are approximately: `NewCallEnv` 931 MB,
  `evalCallArgs` 210 MB, parser failure bookkeeping 193 MB, and
  `NewNumberFromString` 160 MB. These are survey candidates only, not current
  work.


### 2026-08-21 — Environment realization wave begins

- New branch: `environment-optimization`, based on release
  `v0.4.0-alpha-37`.
- Alpha-37 authoritative self-host baseline: 9.224568502 s,
  2,395,612,824 allocated bytes, 50,296,696 mallocs, 79 GC cycles.
- PDP-11 Cut 7 10x baseline: 1.556346663 s, 1,040,471,456 allocated bytes,
  16,463,422 mallocs, 33 GC cycles.
- Post-string allocation leaders select environment realization:
  `NewCallEnv` ~979.7 MB / 42.9% and `Env.Set` ~155.0 MB / 6.8%.
- `NewCallEnv` corresponds to roughly 4.52 million fresh physical call
  environments after subtracting tail-env reuse, implying about 227 bytes per
  physical call frame.
- Started `proposals/environment-realization-and-binding-storage.md`.
- Tranche A moves cold module/source/shape metadata behind a lazy sidecar and
  instruments physical versus logical Env realization plus maximum ordinary
  local-binding cardinality.
- Tail-reset invocations count as new logical call lifetimes but not new
  physical Env allocations.
- Compact binding storage is not admitted yet. The binding histogram must earn
  it, and any compact storage must be external rather than fattening every Env.
- Next critical stop: Tranche A whole-tree/self-host/PDP gate and histogram
  interpretation.


### 2026-08-21 — Environment Gate 1 PASS; compact bindings admitted

- Cold Env metadata sidecar improved self-host from 9.2246 s / 2.396 GB to
  8.8645 s / 2.022 GB, with malloc count essentially flat.
- PDP remained materially flat at 1.5701 s / 1.021 GB / 16.464 M mallocs.
- Logical call-binding histogram: 4,809,241 lifetimes; 4,276,125 reached zero
  ordinary locals; 338,033 peaked at one; 119,289 at two; 54,570 at three-four;
  21,224 at five-plus.
- About 88.9% of call lifetimes therefore need no local-binding storage; about
  96% of the stateful remainder peak at four or fewer locals.
- Gate 1 passed and Tranche B is admitted: external four-binding compact
  storage, promoting to Go map on the fifth distinct ordinary local. Env itself
  is not enlarged.
- Tail-reset frames retain the external binding block allocation but reset it
  to compact-empty state so one large invocation does not permanently force a
  recycled frame onto the map path.
- Fixed the profiling denominator for the top-level user environment, which is
  created before the profile probe is attached.


### 2026-08-21 — Environment realization COMPLETE

- Final self-host: 8.792440682 s, 1,928,120,376 allocated bytes,
  49,812,106 mallocs, 64 GC cycles.
- Relative to alpha-37: elapsed -4.7%, allocated bytes -19.5%, mallocs -1.0%,
  GC cycles -19.0%.
- Final call histogram remained stable: 4,809,241 logical calls; 4,276,125
  zero-local; 338,033 max-one; 119,289 max-two; 54,570 max-three/four;
  21,224 max-five-plus.
- Final compact realization: 526,837 compact-block allocations and exactly
  21,224 map promotions. Promotion count therefore equals the measured
  five-plus population exactly.
- Stateful logical calls total 533,116; the lower 526,837 compact allocations
  reflect retained external block reuse across tail-reset logical lifetimes.
- PDP-11 Cut 7 10x remained materially flat/slightly improved at
  1.545114031 s, 1,016,470,360 allocated bytes, 16,440,547 mallocs,
  33 GC cycles.
- Proposal `environment-realization-and-binding-storage.md` marked COMPLETE.
- Surviving driver: **Scope and binding semantics are authoritative.
  Environment storage is negotiable.**
- No further environment pooling/arena/symbol-ID/frame-specialization machinery
  admitted.

### 2026-08-21 — Alpha-38 survey selects speculative parser failures

- Fresh `v0.4.0-alpha-38` survey reranked allocation sites after environment
  optimization.
- Self-host leaders: `NewCallEnv` ~589.6 MB, `evalCallArgs` ~207.5 MB,
  `Parser.recordFailure` ~191.6 MB. PDP Cut 7 10x is dominated by
  `Parser.recordFailure` at ~617.7 MB / 60.9% of allocation space.
- Selected parser failure realization because it is material in self-host and
  dominant in the systems workload.
- Inspection showed the parser production stack exists only to copy into each
  speculative `ParseFailure`; final rendering uses it solely to locate the
  innermost active production carrying grammar `@error` metadata.
- Active proposal: `proposals/parser-failure-realization.md`.
- Tranche replaces the diagnostic production stack with one incrementally
  maintained relevant-production scalar and stores the best failure by value
  inside `Parser`.
- `ParseFailure.Stack` remains as a legacy compatibility field but normal
  parser operation no longer materializes it.
- Next and only critical gate: `make validate` plus fresh self-host/PDP pprof
  survey. No parser memoization, grammar redesign, or arenas are in scope.


### 2026-08-21 — Four-Way Life selects speculative parser mismatch realization

- Expanded alpha-38 survey added deterministic Five-Way Life as a third
  permanent evidence family beside three-level self-host and PDP-11 Cut 7.
- Post-parser-failure survey shows parser startup as the strongest common
  residual family across PDP and every Life process.
- PDP allocation objects are led by `parseTerminal` (~3.0 M),
  `fmt.errorf` (~1.79 M), and `errors.New` (~1.77 M).
- Life workers show the same terminal-mismatch/error-object pattern, often
  accounting for a majority of all allocation objects.
- New proposal: `parser-speculative-mismatch-realization.md`.
- Tranche A replaces per-mismatch Go errors with one shared internal no-match
  signal and defers quoted terminal expectation materialization until final
  diagnostic rendering.
- Lexer/token and AST representations remain out of scope until this tranche is
  independently gated.


### 2026-08-21 — Parser mismatch closes; startup/execution split adopted

- Speculative parser mismatch realization passed across the three-leg evidence
  suite.
- PDP Cut 7 10x improved from 1.1985 s / 431.4 MB / 13.65 M mallocs to
  1.0279 s / 337.1 MB / 6.85 M mallocs.
- Four-Way Life workers fell from roughly 26–28 MB / 0.85–0.89 M mallocs each
  to roughly 19–20 MB / 0.32–0.37 M mallocs.
- Remaining lexer/parser/module-scan allocation is now classified primarily as
  startup rather than steady execution. Ordinary one-shot AST/token
  construction is not a current optimization target.
- New survey rule: report startup and execution families separately; a startup
  site must be pathological rather than merely large in a short-lived process
  to justify work.
- Execution-side inspection selected repeated NUMBER literal parsing:
  `evalNumber` calls `NewNumberFromString(node.Value)` on every observation of
  immutable source text.
- Started `proposals/immutable-number-literal-realization.md`.
- Tranche A uses evaluator-local, concurrency-safe literal-text interning;
  dynamic `to_number(string)` remains unchanged.


### 2026-08-21 — Number literal realization COMPLETE; call-arity measurement begins

- Immutable source-number literal interning passed the three-leg runtime gate.
- Self-host improved from 8.4151 s / 1.772 GB / 47.88 M mallocs / 53 GC to
  7.6945 s / 1.342 GB / 29.23 M mallocs / 40 GC.
- PDP Cut 7 10x improved from 1.0279 s / 337.1 MB / 6.85 M mallocs to
  0.9288 s / 266.2 MB / 3.66 M mallocs.
- Four-Way Life coordinator improved from 584.9 ms / 73.6 MB / 2.05 M mallocs
  to 532.3 ms / 51.9 MB / 1.08 M mallocs; all four workers also improved.
- `NewNumberFromString` disappeared from the dominant self-host profile.
- Number-literal proposal marked COMPLETE.
- Next steady-execution candidate is `evalCallArgs`, but prior failed carrier
  experiments make representation changes evidence-gated.
- Started `proposals/call-argument-realization.md` as a measurement tranche.
- Added argument-arity counters 0,1,2,3,4,5+ plus total arguments evaluated.
- No argument representation change has been admitted yet.

### 2026-08-21 — Recursion-first argument-frame Gate 1 prepared

- Call-argument work moved from measurement-only into a bounded experimental
  realization while preserving the public `[]Value` callable ABI.
- Reuse eligibility is restricted to user functions with
  `TailEnvReusable == true` and no rest parameter. Closure-capable, rest, and
  substrate calls remain on the durable exact-sized slice path.
- Added evaluator-local external argument frames: arity 1-4 uses inline slots;
  5+ promotes within the frame. The threshold 4 is provisional pending the
  arity histogram.
- Active ordinary recursion owns one exclusive frame per active level.
- Proper tail recursion uses two-frame ping-pong: incoming arguments are built
  in a second frame before the outgoing environment releases its borrowed
  parameter view. Tail depth therefore does not grow argument-frame depth.
- The internal tail-call sentinel now transfers argument-frame ownership across
  the evaluator jump.
- No argument values are cached; only storage capacity is reused.
- Added realization counters for frame creation/reuse/promotion, durable calls,
  and tail-frame transfers, plus direct recursion/retention tests.
- Next critical gate: `make validate` and the complete self-host/PDP/Four-Way
  Life survey. The frame design is reverted if it only moves allocation or
  harms systems/application workloads.


### 2026-08-21 — Argument store Gate 1 arity refinement

- Corrected arity accounting showed self-host calls are overwhelmingly arity
  one or two: 3,126,534 arity-one and 5,411,979 arity-two calls versus 161,755
  calls at arity three or greater.
- PDP and Four-Way Life coordinator also strongly favor small arities.
- Recursion/tail ownership evidence is excellent: self-host allocated only 509
  reusable frames while reusing them 4,806,909 times and transferring ownership
  across 143,766 tail calls; PDP allocated only two frames while reusing them
  192,710 times and transferring across 28,214 tail calls.
- Provisional four-slot compact realization saved allocation but carried a
  systematic CPU tax. Gate 1 is therefore refined rather than accepted.
- Compact argument capacity reduced from four to two; arity three and above now
  promote. Release clears only active slots / active spill length.
- Recursion-safe exclusive ownership and tail-call transfer semantics are
  unchanged.


### 2026-08-21 — Call argument realization COMPLETE

- Corrected arity measurement showed self-host overwhelmingly uses arity one
  and two calls, earning a two-slot compact external argument frame with
  promotion at arity three.
- Recursion/tail evidence remained bounded: roughly 500-600 physical reusable
  frames served about 4.807 million self-host frame reuses, with 143,766 tail
  ownership transfers; PDP required only single-digit physical frames for
  roughly 192.7k reuses and 28,214 tail transfers.
- Reusable frames materially reduced allocation: representative self-host
  movement was about 1.342 GB -> 1.211 GB and 29.23 M -> 24.43 M mallocs.
- Focused CPU profiling showed acquire/release/sync.Pool mechanics were small.
- Same-binary unprofiled A/B medians: self-host store ON 7.74 s vs OFF 7.70 s;
  PDP ON 0.94 s vs OFF 0.94 s. No material normal-execution CPU penalty was
  established.
- Temporary `AIKI_ARG_STORE` diagnostic switch removed before closeout.
- Proposal moved to `proposals/completed/call-argument-realization.md`.
- Surviving rule: **Argument values are ephemeral; argument capacity may be
  reused only when call lifetime is proven bounded.**
- Recursion invariant: active recursive calls never alias argument storage;
  tail replacement may transfer ownership at bounded depth.

### 2026-08-21 — Experiment 005 clean reconstruction state established

- Authoritative tree is clean `v0.4.0-alpha-39` at
  `bffff5cd80b02ba237a5d77e695a5a62ee1ad0c0` on branch
  `pdp11-reconstruction-005`.
- New controlling proposal is
  `proposals/active/pdp11-40-reconstruction-005.md`; the new experiment path is
  `experiments/005-pdp11-40/`.
- Experiment 004 is frozen historical evidence only. Its implementation and
  tests are not admissible in 005 without fresh derivation from DEC authority.
  The old completed proposal is explicitly marked historical and non-controlling.
- Evidence hierarchy is fixed: **DEC defines. SIMH corroborates. UNIX V6
  validates.** SIMH may be consulted only after the DEC-derived contract exists.
- Cut sequence is fixed from Cut 1 machine skeleton/programmer's console through
  Cut 11 UNIX V6 acceptance. Cuts are serial and evidence-gated.
- This restart/state cut introduces no PDP-11 implementation. Cut 1 remains
  `PLANNED`.
- State-cut validation: `git diff --check` passes and `make historycheck` reports
  no post-tag session/proposal cruft. No source rebuild is required for this cut.
- Exact next action: read the PDP-11/40,-11/35 System Manual KY11-D console
  material, cross-check processor/UNIBUS interactions in the selected DEC
  handbooks, and write the DEC-derived Cut 1 console contract before code.


### 2026-08-22 — Experiment 005 Cut 1 DEC contract and shell candidate

- Read the PDP-11/40,-11/35 System Manual KY11-D console material and
  cross-checked the 1972 Processor Handbook and DEC UNIBUS INIT behavior before
  implementation. No Experiment 004 source or tests were admitted.
- Added `experiments/005-pdp11-40/contract/ky11-d-console.md` as the Cut 1
  authority record and a fresh Aiki machine/console shell under
  `experiments/005-pdp11-40/experiment/`.
- The shell owns only console-local state and explicit architectural requests.
  EXAM/DEP do not access private memory; START/CONT/HALT do not execute a private
  CPU; missing UNIBUS/KD11-A components return explicit dependency errors.
- DEC corrections discovered during review and encoded before gating: START and
  CONT have no effect while program execution is already running; the RUN lamp
  represents the processor clock and remains on during WAIT/HALT/console loops;
  processor general-register console addresses 777700-777707 retain odd
  addresses and consecutive EXAM/DEP increments by 1 rather than 2.
- Static repository checks: `git diff --check` PASS; `make historycheck` PASS.
- Focused Aiki execution and `make validate` have not run in this analysis
  environment because the user's current `aiki` executable is not mounted here,
  and rebuilding the clean baseline is blocked by unavailable Go 1.24/dependency
  downloads. Cut 1 therefore remains `ACTIVE`, not `GATED`.
- Exact next action: with the current installed Aiki binary, run
  `aiki fmt experiments/005-pdp11-40/experiment`,
  `aiki lint experiments/005-pdp11-40/experiment`, and
  `aiki test experiments/005-pdp11-40/experiment/cut1_test.ai`; correct any
  contract-derived failure, then run `make validate` before changing Cut 1 to
  `GATED` or beginning Cut 2.

### 2026-08-22 — Experiment 005 Cut 1 KY11-D/KD11-A console architecture

- Replaced the first flat Cut 1 console candidate with device-owned black boxes:
  `ky11_d/` owns the physical programmer's panel and `kd11_a/` owns the
  processor-side console-control state. R(ADRSC), manual EXAM/DEP sequencing,
  START/CONT interpretation, and future DATI/DATO requests are therefore KD11-A
  responsibilities rather than KY11-D state.
- Added controlling subproposal
  `proposals/active/pdp11-40-ky11-d-console.md` and updated the parent 005
  proposal with permanent module rules: each hardware component owns a directory
  and declares inputs, outputs, state, and probes; hardware source retains actual
  DEC identities; observation is orthogonal to functional wiring and may not
  alter machine behavior.
- Added a visible terminal frontend under `ky11_d/`. Host commands operate actual
  KY11-D controls; EXAM and CPU execution requests stop visibly at the missing
  Cut 2 UNIBUS or Cut 4 KD11-A execution dependency rather than succeeding via a
  private substitute.
- Added structured neutral observation modeled on Aiki's existing Observer/Probe
  separation. Cut 1 records `ky11d.*` and `kd11a.*` events; silent and recording
  observers are required to produce identical semantic results.
- Focused validation with the supplied current `v0.4.0-alpha-39` binary:
  formatter and linter pass all Experiment 005 Aiki files; KY11-D tests 9/9 PASS;
  KD11-A control tests 15/15 PASS; integration tests 9/9 PASS; scripted terminal
  acceptance displays octal KY11-D state and the expected missing-component
  messages; `git diff --check` PASS; `make historycheck` PASS.
- The terminal acceptance exposed two Aiki left-to-right arithmetic mistakes in
  the first rewrite. Address masking/alignment expressions were corrected and
  then verified through the real `aiki test` runner. Direct execution of test
  files is not accepted as test evidence.
- Full repository gate remains BLOCKED in this analysis environment:
  `GOTOOLCHAIN=local make validate` stops at build because `go.mod` requires Go
  1.24 while the available host toolchain is Go 1.23.2. Cut 1 therefore remains
  ACTIVE, not GATED.
- Exact next action: apply the console-cut overlay, remove the superseded flat
  `experiment/console.ai` and `experiment/cut1_test.ai` if present from the prior
  candidate, run `make validate` with the repository's required Go 1.24+
  toolchain, and review the visible KY11-D behavior before declaring Cut 1 GATED.


### 2026-08-22 — Experiment 005 Cut 1 explicit state-machine refinement

- Refined the KY11-D/KD11-A console cut so state machinery is explicit rather
  than embedded in mutable store operations. Each device now owns a
  `state_machine.ai` transition relation of the form `state + event -> next state
  + result`; mutable `panel.ai`/`control.ai` wrappers only apply returned state and
  emit observation.
- KD11-A console-control state is now one explicit value containing execution
  observation, ENABLE/HALT, R(ADRSC), prior manual operation, and pending request.
  KY11-D operator state similarly groups power, ENABLE/HALT, and Switch-register
  state; processor-driven lamps/displays remain panel presentation inputs.
- Added `ky11d.transition` and `kd11a.transition` structured probes. Observation
  remains orthogonal: transition functions have no observer input and tests prove
  semantic behavior with direct, observer-free transitions.
- Strengthened focused evidence with direct transition tests: KY11-D 16/16 PASS;
  KD11-A control 26/26 PASS; integration 11/11 PASS using the supplied current
  `v0.4.0-alpha-39` binary. Existing operator behavior remains the regression
  boundary; no DEC machine semantics were intentionally changed by this refactor.
- Cut 1 remains ACTIVE pending the full repository `make validate` gate. No Cut 2
  implementation was begun.


### 2026-08-22 — Experiment 005 Cut 1 treecheck correction

- The first 005 console overlays omitted the repository-required experiment
  scaffold files `experiment/PROCEDURE.md` and executable `experiment/run.sh`.
  A user-run `make validate` correctly stopped at `aiki treecheck` with those two
  errors. This was an overlay construction defect, not a PDP-11 semantic failure.
- Added a 005-specific procedure and runner. The runner records the Aiki binary,
  runs the three focused state-machine/integration suites, and performs a
  noninteractive visible KY11-D acceptance without admitting later-cut behavior.
- Corrected the recorded validation procedure: repository formatting and linting
  are `make fmt` and `make lint`; the authoritative integration gate remains
  `make validate`, followed by `make historycheck` for post-tag history hygiene.
- Cut 1 remains `ACTIVE`. Exact next action: rerun `make validate` from the
  repository root; if it passes completely, run `make historycheck`, reconcile
  the proposal/session evidence, and only then consider Cut 1 `GATED`.


### 2026-08-22 — Experiment 005 Cut 1 supervisor and tabbed device views

- Added a modern `aiki-pdp` emulator supervisor distinct from the reconstructed
  KY11-D. The supervisor remains the single machine authority and exposes host
  `status`/`^T`, `break`/`^C`, `quit`/`^D`, view launch, detach, and debugging
  console-command surfaces. Persistent line editing/history is implemented in the
  host supervisor layer rather than as KY11-D semantics.
- Added a localhost observation/control hub and tabbed device workspace. KY11-D is
  selected by default; admitted views may be launched as all, a subset, a single
  tab, or detached. Detached and tabbed views consume the same authoritative
  machine snapshots. Only KY11-D's declared panel-command path is interactive.
- Device monitors redraw complete snapshots in place with ANSI clear/home rather
  than scrolling. Delivery is latest-snapshot/coalescing and unchanged snapshots
  are not republished, so observer speed cannot pace the machine. Experiment 004
  informed this usability requirement only; the 005 broker/workspace code was
  written anew against the 005 black-box/probe architecture.
- Live PTY smoke with the supplied alpha-39 binary found and corrected two host
  compatibility defects before delivery: alpha-39 uses `to_number` rather than a
  `number.parse_int` export for the broker port, and byte-oriented raw input must
  use the bytes accessor rather than indexing a bytes value directly. The smoke
  then demonstrated KY11-D command round-trip (`sw 1000`), tab selection to the
  KD11-A monitor, direct detached KD11-A rendering, supervisor `status`, `^T`, and
  Up-arrow command-history recall.
- Current focused tests: KY11-D 16/16 PASS, KD11-A control 26/26 PASS, integration
  18/18 PASS. `./aiki fmt ./...`, `./aiki lint ./...`, and `./aiki treecheck` pass
  with the supplied current binary. Full `make fmt`/`make validate` remain host-side
  because this analysis environment cannot obtain the Go 1.24 toolchain required
  by `go.mod`. Cut 1 remains ACTIVE; Cut 2 has not begun.


### 2026-08-22 — Experiment 005 Cut 2 semantic UNIBUS

- Began Cut 2 under explicit user direction after re-verifying the supplied
  authoritative baseline and current Aiki executable. Existing Cut 1 focused
  suites remained green before modification: KY11-D 16/16, KD11-A 26/26,
  integration 18/18.
- Added `experiment/unibus/` as a first-class device directory with a DEC-derived
  black-box contract, semantic signal inventory, pure transaction state machine,
  ordered attachment fabric, pure arbitration state machine, thin mutable bus
  wrapper, focused synthetic certification, and a read-only UNIBUS monitor.
- Preserved the 005 state-machine architecture: transaction and arbitration
  behavior is `current state + event -> next state + result/effects`; mutable
  wrappers only store returned state and emit observation.
- DEC evidence sharpened DATIP beyond a label distinction: successful DATIP
  leaves a same-master in-modify-out obligation and the next transfer must be
  DATO or DATOB. The transaction state machine preserves and tests that obligation.
  Missing SSYN remains an explicit waiting state until the initiating master
  supplies a timeout event; UNIBUS does not use a host wall-clock timer.
- UNIBUS accepts 18-bit physical addresses only. PDP-11/40 16-to-18-bit I/O-page
  projection remains processor behavior, and KT11-D translation remains outside
  the bus.
- The fabric rejects overlapping ranges, preserves attachment order, and emits
  INIT broadcast effects to every attachment. AC LO and DC LO are represented as
  bus signals without inventing later processor/power behavior.
- Arbitration keeps NPR distinct from BR7..BR4, resolves NPR first and equal BR
  requests by nearest attachment order, and exposes grant -> SACK -> bus free ->
  BBSY acquisition -> release explicitly. Losing requests remain pending. CPU PSW
  masking remains outside generic UNIBUS policy.
- Added UNIBUS to the existing tabbed/detached device workspace. The monitor uses
  only the public bus status projection and is observational. KY11-D remains the
  default interactive tab.
- Corrected a now-stale Cut 1 message: EXAM/DEP no longer claim that UNIBUS itself
  is unavailable; they stop at `:kd11_a_unibus_integration`, the truthful future
  KD11-A integration boundary. No Cut 4 execution or console bypass was admitted.
- Development testing caught three Aiki left-to-right grouping errors in fabric
  range comparisons on the first run (69/72 assertions passed). Explicit grouping
  corrected the issue; focused Cut 2 certification is now 79/79 PASS and the full
  Experiment 005 test walk is 139/139 PASS. The updated experiment runner passes
  all focused suites and visible-console acceptance.
- Final Aiki-side validation: `aiki fmt -n ./...` PASS, `aiki lint ./...` PASS,
  `aiki treecheck` PASS (998 files), Experiment 005 `aiki test ./...` 139/139
  PASS, and repository-wide `aiki test ./...` 1423/1423 PASS. The experiment
  runner also passes all focused suites and visible-console acceptance.
- `GOTOOLCHAIN=local make validate` was attempted and stops before validation at
  the repository build step because `go.mod` requires Go 1.24 while this host has
  Go 1.23.2. No Go/source rebuild is required by the Cut 2 changes themselves;
  the supplied alpha-39-dirty Aiki executable was used for all Aiki-side evidence.
- Cut 2 remains ACTIVE pending the full repository gate. Cut 3 has not begun.

### 2026-08-22 — Experiment 005 Cut 3 core memory + handbook/invariant policy

- Began Cut 3 under explicit user direction after Cut 2's focused/Aiki-side
  evidence was green; earlier cuts remain formally `ACTIVE` because the analysis
  host still lacks the Go 1.24+ toolchain required by the full repository gate.
- Established `experiment/HANDBOOK.md`: every reconstructed hardware directory's
  `README.md` is now its durable local handbook, recording DEC authority,
  configuration, black-box inputs/outputs/state/probes, state-machine realization,
  architectural behavior, invariants, observation, non-goals, and certification.
  Invariants are classified as local/interface/machine and are executable in
  `invariants.ai` where practical.
- Added `core_memory/` as a state-driven 32K-word PDP-11/40 core-memory subsystem.
  The capacity is deliberate historical 8K-word granularity rather than SIMH's
  maximum-memory default: 32K words = 65,536 bytes = physical 000000-177777.
  KT11-D virtual-to-physical translation/protection remains Cut 7.
- DEC-derived semantics: memory is always a UNIBUS slave; DATI returns/restores
  the full selected word; DATIP returns data and enters an explicit destructive-
  read pause; DATO writes the selected full word and ignores A00 for word
  selection; DATOB writes only the addressed byte, consuming D<07:00> for even
  A00 and D<15:08> for odd A00.
- Preserved the 005 state-machine architecture without copying a 32K value on
  every transition. The pure relation receives semantic control state + bus event
  + addressed current word and returns next control state + slave response +
  explicit `@write_word` effects. The thin wrapper alone reads/applies backing
  storage, stores returned control state, and emits `core_memory.transition` /
  `core_memory.rejected` observation.
- Added executable core-memory invariants and UNIBUS transaction/fabric/arbitration
  invariants. Core memory requires admitted 8K-word configuration, physical-only
  addressing, correct idle/pause relation, non-mutating DATI/DATIP, word-local
  DATO, byte-local DATOB, and same-word DATO/DATOB discharge of DATIP pause.
- Extended UNIBUS with wrapper-owned functional attachment ports while preserving
  pure ordered fabric metadata/decode. The machine attaches `:core_memory` at
  000000-177777. A selected port supplies the slave response/SSYN; an address miss
  remains `waiting_ssyn` until the initiating master provides timeout.
- Added `[memory]` to the tabbed/detached workspace. The monitor exposes capacity,
  physical range, phase/DATIP pause, last cycle/address/data, and counters without
  reaching into backing storage or participating in control. Cleaned the UNIBUS
  idle display from `GRANTEE :none :none` to `GRANTEE :none`.
- Added modern supervisor `bus` diagnostics solely for pre-Cut-4 demonstration:
  `dati`, `datip`, `dato`, `datob`, and `timeout`. They use a synthetic
  `:diagnostic` master and are explicitly not KD11-A execution; KY11-D EXAM/DEP
  remain blocked at the Cut 4 processor integration boundary.
- Live PTY smoke: `bus dato 000100 012345` then `bus dati 000100` returned 012345;
  `bus datob 000101 000077` then DATI returned 037745; DATIP returned 037745 and a
  following DATO discharged the pause. Live monitor projection showed UNIBUS
  `ATTACHMENTS 1` and memory `32K WORDS`, range `000000-177777`, with moving
  read/write counters.
- Development caught Aiki left-to-right grouping mistakes in the first memory
  size/modulo and byte-composition expressions; these were corrected before
  delivery. The experiment runner also exposed cwd-sensitive Aiki module
  resolution, so `run.sh` now executes from repository root with repo-relative
  paths; that is the authoritative test location.
- Final focused evidence: KY11-D 16/16, KD11-A 26/26, console integration 18/18,
  UNIBUS 87/87, core memory 66/66 (213 assertions total); Cut 1-3 runner and
  visible console acceptance PASS. Repository-wide `aiki test ./...` 1497/1497
  PASS; `aiki fmt -n ./...`, `aiki lint ./...`, `aiki treecheck` (1007 files),
  `git diff --check`, and `make historycheck` PASS.
- `GOTOOLCHAIN=local make validate` stops before validation at build because
  `go.mod` requires Go 1.24 while this host has Go 1.23.2. No Go/runtime changes
  were made and no rebuild is required for the Cut 3 overlay. Cut 3 remains
  `ACTIVE`, not `GATED`, pending the user's full repository gate.
- Exact next action after deployment: run `make validate` with Go 1.24+, then run
  the supervisor and use the documented `bus` sequence while watching `[unibus]`
  and `[memory]`; reconcile gate status before beginning Cut 4.

### 2026-08-22 — Experiment 005 viewer lifecycle correction

- Live review after Cut 3 established a missing host-lifecycle invariant: device
  workspace and detached monitor terminal windows launched by `aiki-pdp` must
  close when the controlling supervisor exits via `quit`, `^D`, or orderly hub
  shutdown.
- Root cause was confined to `experiment/observe/open.sh`: after the Aiki viewer
  process exited, each terminal command executed `exec bash`, intentionally
  replacing the viewer with an interactive shell and leaving the terminal open.
  The observer clients themselves already terminated correctly when the
  supervisor closed their sockets.
- Removed the trailing interactive-shell handoff for all supported terminal
  launch forms. The terminal now owns only the viewer command and exits when the
  viewer exits. No machine, UNIBUS, memory, or observer protocol semantics were
  changed.
- PTY lifecycle smoke used a live `aiki-pdp` supervisor and a live workspace
  client in separate pseudo-terminals. Before shutdown both processes were
  alive; issuing `quit` caused both supervisor and workspace to exit with status
  0. The same `open.sh` path controls detached monitors, so they inherit the
  corrected lifecycle behavior.
- Added the lifecycle rule to the experiment handbook and observation handbook.
  This is host/presentation-only; no Go/runtime rebuild is required.


### 2026-08-22 — Experiment 005 Cut 5 power system + foreground-view activity

- Inserted a power-system cut immediately after the base KD11-A rather than
  allowing the processor to manufacture its own power events. The new
  `power_system/` black box represents the 861 Power Controller / H742 power
  supply path and is sourced from the PDP-11/40 system/processor manuals.
- Preserved DEC-visible ordering without analog simulation: on power-down AC LO
  asserts first, leaving a power-fail interval, then DC LO asserts and INIT is
  held; on power-up DC LO clears first, then AC LO clears and queues the KD11-A
  restore event. POWER/LOCK retain logic power; LOCK remains a KY11-D control
  interlock with Switch Register access intact.
- Wired the power component to the already-admitted semantic UNIBUS AC LO/DC LO
  lines and KD11-A `request_power_event` boundary. Added `[power]` workspace view
  and `power-step` diagnostic for one visible power sequencing transition.
- Added foreground-view activity semantics. A tabbed workspace client retains its
  admitted view set but declares one active foreground view; the supervisor
  renders only that view. Detached monitors are separate one-view active clients.
  Hidden tabs no longer render, format, poll, or redraw. On selection the newly
  foregrounded tab receives a fresh current-state snapshot rather than replaying
  hidden renderer history.
- Changed normal `aiki-pdp` snapshot operation from recording observer events to a
  silent observer. Current-state views do not need raw event retention, so this
  removes observation-list allocation from the CPU hot path. Future dtrace-style
  capture remains explicit/opt-in.
- Focused evidence: power state machine 27/27 PASS; machine power integration
  27/27 PASS; view activity 9/9 PASS. Repository-wide `aiki test ./...` passes
  1782/1782. `aiki fmt -n ./...`, `aiki lint ./...`, `aiki treecheck`,
  `git diff --check`, and `make historycheck` pass.
- Full repository validation remains blocked in this environment: `go.mod`
  requires Go 1.24.0 while `GOTOOLCHAIN=local go version` reports Go 1.23.2;
  automatic toolchain download cannot reach the network. No Go/runtime files were
  changed by Cut 5, so no Aiki executable rebuild is required for this overlay.
### 2026-08-22 — Experiment 005 KY11-D octal rune panel

- Added a presentation-only blinkenlights projection to the KY11-D monitor.
  `●` means asserted/on and `○` means clear/off. Each lamp is separated by one
  blank cell, with a wider gap at octal boundaries, so font changes affect glyph
  appearance without changing the panel's logical alignment.
- ADDRESS remains 18-bit and is grouped as six octal triplets. DATA and the
  Switch register remain 16-bit and render as bit 15 followed by five octal
  triplets. Canonical octal values remain printed alongside the lamps.
- The lamps are derived only from the existing KY11-D public status projection;
  no symbolic instruction translation or monitor state enters the machine.
  Existing foreground-view activity semantics mean hidden nondetached KY11-D
  tabs do no rendering work; foreground/detached snapshots are coalesced by the
  supervisor rather than pacing CPU execution.
- Added `ky11_d/monitor_test.ai` to certify rune polarity and octal grouping.
  This is Aiki-source/viewer-only; no Go/runtime rebuild is required.

## 2026-08-22 — Experiment 005 KY11-D event-driven console viewport

- Replaced the workspace's periodic 250 ms view refresh with publication after
  real machine progress or an operator command.
- KY11-D prompt/input now exists only while the KD11-A processor is halted;
  START removes the prompt during execution and HALT restores it.
- Split the terminal into a fixed upper device panel and bounded lower command
  history. On 80x24 the panel occupies rows 1-19 and history/prompt rows 20-24.
- Foreground tab selection remains the sole active workspace subscription;
  hidden nondetached tabs perform no rendering/publication work.
- PTY smoke: no full-screen clear after initialization; panel command history
  remains bounded; `MOV #5,R0; INC R0; HALT` finishes PC 001010, R0 000006,
  three instructions, with the KY11-D prompt restored.

## 2026-08-22 — Experiment 005 LOAD ADRS display correction

- Interactive KY11-D exercise exposed a display-projection defect: after `sw 001000`
  followed by `load`, ADDRESS and SWITCH correctly showed 001000 but DATA was also
  overwritten with 001000.
- Kept KD11-A LOAD ADRS semantics unchanged: the Switch Register still loads
  processor-owned R(ADRSC). Corrected only the machine completion projection so
  LOAD ADRS updates ADDRESS while preserving the current DATA display. EXAM/DEP
  continue to drive DATA from their actual transfer.
- Added the exact regression sequence: initial ADDRESS/DATA/SWITCH 000000;
  `sw 001000` changes SWITCH only; `load` then changes ADDRESS to 001000 while
  DATA remains 000000 and SWITCH remains 001000.
- Focused console integration is 27/27 PASS. Repository-wide `aiki test ./...`
  passes 1805/1805; fmt, lint, treecheck, historycheck, and diff check pass.
- Aiki-source-only correction; no runtime rebuild required.

### 2026-08-22 — Experiment 005 Cut 6 device-instrument UI cleanup

- User full repository gate reconciled Cuts 1–5 to GATED.
- Inserted Cut 6 as presentation-only hardware UI cleanup; later hardware cuts shift by one.
- KD11-A, UNIBUS, core-memory, and 861/H742 views now use compact role-appropriate raw-octal instruments.
- Only KY11-D retains a reconstructed-hardware command prompt; other views remain observation-only.
- Shared viewer-only lamp/octal formatting lives under `experiment/observe/instruments.ai`; it does not feed machine execution.

### 2026-08-22 — Experiment 005 Cut 7 timing foundation blocked by realtime gate

- User confirmed Cut 6 device UI cleanup passed the full repository gate; Cuts 1–6 are GATED.
- Inserted Cut 7 as the PDP-11/40 virtual-time foundation before KW11-L; later cuts shift by one and KE11-E EIS is explicitly scheduled before UNIX V6 acceptance.
- DEC Appendix C is the timing authority. Integer nanoseconds preserve the published nominal timings and memory-cycle counts; FAST/REALTIME/STEP are execution policies over one timing model, not separate CPUs.
- Permanent first witness is `MOV #000400,R0; INC R1; SOB R0,loop; HALT`: 514 guest instructions, 862,000 ns nominal PDP-11/40 time from Appendix C.
- Raw in-process host measurements on the supplied `v0.4.0-alpha-39-dirty` executable are 643–665 ms after setup, about 0.0013x historical realtime (~750x slower), so Cut 7 is BLOCKED and KW11-L does not begin.
- `aiki profile --counts` reports 426,032 call crossings for the 514-instruction PDP witness (~829 calls/instruction). A plain 256-iteration Aiki arithmetic loop profiles at only four call crossings, indicating the dominant deficit is the factored realization path rather than arithmetic alone.
- Performance work must preserve the DEC-derived semantic authority; no second PDP-11 implementation or guest-specific bypass is admitted.


### 2026-08-22 — Experiment 005 Cut 7 pure-Aiki acceleration tranche

- Kept Cut 7 BLOCKED at its >=1.0x historical-realtime gate while reducing the
  permanent 514-instruction DEC witness from ~643–665 ms to ~135–152 ms host
  elapsed on the supplied executable. The historical witness remains 862,000 ns.
- Rejected coarse KD11-A control-frame boxing after direct measurement showed it
  slowed the witness. Current Aiki adaptive value/list and fixed-width carriers
  are not the dominant bottleneck.
- Preserved one semantic CPU while admitting silent FAST macro-realizations only
  where intermediate states are unobservable: fetch/decode/execute bookkeeping,
  successful UNIBUS handshake completion, admitted core-memory DATI, and local
  processor counter batching. STEP/observed execution keeps the explicit state
  machines and bus phases.
- Partitioned opcode decode by PDP-11 major fields, bound FAST fetch more directly,
  removed internal KD11-A register wrapper crossings in favor of the same typed
  fixed store, and flattened PSW bit helpers. No PDP instruction semantics moved
  into the substrate.
- Permanent regression remains green: Experiment 005 focused acceptance passes;
  repository-wide `aiki test ./...` passes 1844/1844; fmt, lint, treecheck,
  historycheck, and diff check pass.
- Profiling now shows the dominant remaining deficit in general Aiki evaluator
  composition/function-call execution. Direct fixed-store micro-witnesses are
  ~1 ms for 514 reads and ~2–3 ms for 514 typed increments on this host, so the
  next acceleration tranche belongs in general evaluator realization rather than
  a PDP-specific native path.

### 2026-08-22 — Cut 7 intrinsic state-machine pivot

- Continued pure-Aiki Cut-7 acceleration after the earlier timing blocker. The
  permanent 514-instruction DEC witness is unchanged at 862,000 ns modeled
  PDP-11/40 time.
- Silent FAST-path specialization, bound fetch routing, batched exact accounting,
  major-opcode partitioning, and direct register-mode realization reduced host
  execution from the original ~643–665 ms to approximately 35–40 ms while the
  reference STEP/observed machine remained authoritative and green.
- Coarse additional boxing was measured and rejected: current adaptive Aiki
  values/lists and fixed-width carriers are not the bottleneck; added accessor
  crossings made the witness slower.
- At ~35–40 ms the witness is still only ~0.022x historical realtime. Stripped
  ordinary-Aiki/fixed-width loops show that evaluator/primitive crossing cost is
  now the limiting floor. Cut 7 remains BLOCKED and KW11-L remains deferred.
- Accepted a new active proposal, `intrinsic-state-machine-engine.md`: a generic
  Go-backed executor for Aiki-declared fixed-width state machines. Aiki remains
  semantic authority; Go must remain domain-neutral. Differential parity,
  bounded emit, immutable admitted programs, fixed-width hot-path values, and
  visible-effect ordering are hard constraints.
- Exact next action: implement a tiny neutral two-state intrinsic prototype via
  `lib/` and the existing HAL/provider boundary; require >=10x speedup plus
  differential parity before allowing KD11-A FAST to use it. Rebuild is required
  once Go/runtime changes begin.

### 2026-08-22 — Intrinsic state-machine neutral prototype implemented

- Began from the frozen pre-intrinsic Cut-7 snapshot; this tranche changes Go/runtime code and therefore requires a rebuild.
- Added `state_machine/native` as an ordinary-Aiki semantic reference and `state_machine/ffi` as its provider-backed acceleration twin. Stdlib policy records the FFI semantic authority explicitly as `state_machine/native`.
- Go intrinsic remains domain-neutral: immutable admitted transition programs, mutable machine instances, numeric state/event ids, 16-bit slots, equality guards, SET/ADD slot operations, transition targets, and a preallocated bounded output ring with explicit drop-newest accounting. No PDP-11 or UNIBUS vocabulary exists in the engine.
- Added differential tests for state, slots, ordered boundary outputs, guards, 16-bit wrap, bounded-output drops, and invalid-program rejection. The pure-Aiki reference realization independently passes under the existing executable.
- Added `make intrinsicgate`: rebuild and run a neutral one-million-event reference-vs-intrinsic benchmark; parity is mandatory and speedup must be >=10x before KD11-A may use the intrinsic.
- Local Go execution is BLOCKED by environment only: host Go 1.23.2 vs repo Go 1.24 and missing cached external modules with network disabled. The intrinsic is implemented but not admitted; next evidence must come from a Go 1.24 rebuild followed by `make validate` and `make intrinsicgate`.

### 2026-08-22 — Intrinsic prototype lint registration correction

- First Go/runtime prototype rebuild exposed `aiki lint ./...` failures for all
  `_state_machine_*` names referenced by `lib/state_machine/ffi.ai`.
- Root cause: the substrate implementations were registered and the FFI authority
  whitelist was present, but the eight names were omitted from
  `engine/runtime/primitives/catalog.go`, which is the tooling-visible primitive
  namespace used by lint.
- Added `_state_machine_compile`, `_state_machine_new`, `_state_machine_step`,
  `_state_machine_run`, `_state_machine_state`, `_state_machine_slot`,
  `_state_machine_outputs`, and `_state_machine_dropped` as `RoleProvider`.
- Extended the compatibility registry policy test so representative state-machine
  provider primitives must remain context-free and architecturally registered.
- Runtime rebuild remains required. After applying this correction rerun
  `make validate` and then `make intrinsicgate`.

## 2026-08-22 — intrinsic KD11-A Gate C candidate

- Neutral `state_machine/ffi` gate passed on the user's rebuilt tree: 1,000,000
  transitions, exact parity, 36,486 ms reference vs 6 ms intrinsic (6081x).
- Extended the generic intrinsic with masked guards, fixed-width slot operations,
  optional bound typed word stores, and `run_until`; no PDP semantics entered Go.
- Added Aiki-generated KD11-A intrinsic candidate for core fetch, MOV immediate
  to mode-0 registers, mode-0 INC, SOB, and HALT. Unsupported decode is isolated
  and does not commit architectural state.
- Reference Aiki execution of the generated candidate reproduces the permanent
  witness: 514 instructions, 515 reads, R1 000400, PC 001012, IR/PSW 000000.
- Added `make intrinsiccpugate`: differential CPU/bus/memory parity first, then
  1000 complete in-process DEC witnesses for a stable realtime factor.
- Production `processor.run` remains unchanged until Gate C/D passes.

## 2026-08-22 — Experiment 005 Cut 7 operational realtime gate corrected

- Profiling after intrinsic admission showed the Go transition loop is no longer
  the dominant cost; correlated CPU data attributes most remaining time to Aiki
  evaluator/wrapper activity. A proposed one-shot intrinsic API reduced setup
  overhead only marginally and was discarded rather than expanding runtime
  surface without need.
- Rejected the original 1000-repeat CPU timing method: it charged Aiki-side
  register reset, START, binding/setup, and verification work inside the timed
  interval while modeled time included guest instructions only.
- Added a long guest witness: 30,000 INC/SOB iterations, 60,002 instructions,
  100,504,400 ns nominal DEC 11/40 time. Setup and START are outside timing.
- Production silent `processor.run()` now attempts the admitted intrinsic first
  and falls back exactly to the reference Aiki FAST path for unsupported input.
  STEP/observed execution is unchanged.
- `aiki-pdp` cooperative free-run batch changes from 256 to 8192 instructions.
  The old 5 ms / 256 policy imposed an accidental theoretical ceiling of only
  51,200 guest instructions/s regardless of CPU speed.
- Corrected operational evidence on the analysis host, including the real 5 ms
  supervisor yield cadence, is 52–60 ms host for 100.5044 ms modeled DEC time
  (about 1.68–1.93x realtime). Cut 7 is locally past its >=1.0x performance gate
  and remains ACTIVE pending the user's full repository gate.

### 2026-08-22 — Experiment 005 Cut 7 final gate and Cut 8 KW11-L

- User accepted the Cut-7 virtual-time/performance gate after authoritative-host
  evidence: FAST equivalence 20/20, DEC timing 21/21, and twenty consecutive
  operational intrinsic runs all `HEADROOM PASS >=2x` at 30–35 ms host elapsed
  for 100.5044 ms modeled PDP time. The admitted silent FAST batch is 030000
  instructions with the existing 5 ms cooperative yield only between batches.
  Cut 7 is GATED.
- Began Cut 8 from DEC's KW11-L Line Time Clock Manual. Reconstructed the M787 as
  a first-class black-box UNIBUS device: LKS 777546, vector 000100, BR6, D06
  interrupt enable, D07 monitor, 50/60 Hz operation, and explicit INIT behavior.
- KW11-L state is a pure transition relation plus mutable wrapper. INIT clears
  IE/sets MON; a line pulse sets MON and requests BR6/vector 000100 when enabled;
  interrupt acknowledgement clears the request flip-flop without clearing MON.
  DATO loads D06 and clears D07 when BUS D07 is clear.
- Reconciled a DEC manual surface inconsistency explicitly: the summary table
  names DATI/DATO, while the programming chapter uses `CLRB LKS`/`TSTB LKS`.
  Experiment 005 admits low-byte DATOB at even LKS for the documented CLRB case,
  without inventing a general high-byte register model.
- Added exact virtual line phase using integer nanoseconds and a 1,000,000,000
  denominator, avoiding a rounded 60 Hz period. `machine.advance_time` applies
  line-pulse effects through real UNIBUS BR6 arbitration into KD11-A; no host
  wall-clock timing is part of device semantics.
- Generalized UNIBUS attachment with INIT-delivery ports so BUS INIT reaches
  devices through the bus contract rather than a KW11-L-specific reset path.
- Added a read-only KW11-L hardware instrument and durable component handbook;
  reconciled core-memory attachment tests for the new second device.
- Local evidence: KW11-L 44/44, instrument views 22/22, core-memory regression
  67/67, and repository-wide `aiki test ./...` 1949/1949. Cut 8 remains ACTIVE
  pending user-side repository acceptance.

### 2026-08-22 — Experiment 005 timing/event reconciliation

After Cut 8 KW11-L passed the user's repository gate, live observation exposed
that ordinary CPU RUN did not yet drive the line clock. The timing boundary was
reworked before Cut 9 using the established SIMH/QEMU pattern: one machine
virtual timeline, scheduled device events, CPU execution bounded by the next
event horizon, and host pacing kept outside guest semantics. KD11-A STEP/FAST
parity now includes modeled guest nanoseconds. KW11-L is the first scheduler
client; the 60,002-instruction operational witness advances machine time to
100,504,400 ns and fires six 60-Hz pulses under normal `machine.cpu_run()`. Native
supervisor pumping removes the fixed 5 ms inter-batch throttle and uses only a
zero-delay cooperative host yield. Focused Aiki-side gates pass; user `make
validate` remains the authoritative closeout gate for this reconciliation.


### 2026-08-22 — Experiment 005 timing gate accepted and Cut 9 KL11

- User ran `make validate` after the machine virtual-time/event reconciliation;
  the repository gate passed. The retained intrinsic witness remained PARITY PASS,
  60,002 guest instructions in five batches, 100,504,400 ns modeled guest time,
  33 ms host, REALTIME PASS and HEADROOM PASS >=2x. Timing reconciliation is GATED.
- Began Cut 9 from DEC's KL11 Teletype Control Manual. Added the four-register
  console controller at 777560/2/4/6, receiver/transmitter vectors 000060/000064,
  BR4 arbitration with receiver precedence, DEC INIT state, maintenance loop,
  and virtual-time receive/transmit completion.
- KL11 is attached through the ordinary UNIBUS device/INIT boundary. Receiver and
  transmitter requests enter the same UNIBUS priority machinery as other devices;
  their completion events are clients of the machine scheduler, not host timers.
- Added the `kl11` instrument tab and supervisor diagnostics `kl rx BYTE`,
  `kl status`, and `kl output`. The view exposes raw octal register assignments
  and live BUSY/DONE/READY/IE/request/MAINT state.
- The live PDP-11 polling-echo witness exposed an Aiki-specific implementation
  defect: `_word_for_address` computed byte parity as if arithmetic precedence
  existed. Under Aiki's strict left-to-right evaluation, every register was
  treated as odd and TKS 000200 became high-byte 000000, making the guest poll
  forever. Explicit grouping fixed the defect; an integration regression now
  reads TKS through the real CPU/UNIBUS-facing path.
- Focused local evidence: KL11 component 46/46, machine integration 18/18, and
  instrument views 27/27. `demo_echo.ai` materializes the guest path and emits
  octal 101 after real PDP-11 polling/register execution plus scheduled peripheral
  completion. Cut 9 remains ACTIVE pending user `make validate`.

### 2026-08-22 — Experiment 005 Cut 9 KL11 closeout candidate

- Reconciled the interactive KL11 acceptance path after live operator use. Timed
  peripherals now continue while KD11-A is halted without a zero-delay idle spin;
  the halted supervisor remains quiet while KW11-L and KL11 scheduled events
  continue on machine time.
- Workspace navigation now supports reverse `Shift-Tab`; detach is a true view
  ownership move, and detached clients ignore workspace-only protocol records.
- Instrument-only views no longer expose a terminal insertion cursor. The cursor
  belongs only to the foreground KY11-D command prompt.
- KL11 presentation is octal-first with optional character annotation: e.g.
  `TKB 101 'A'`, `TPB 101 'A'`, and `OUTPUT 101 'A'`. Decimal host list rendering
  is no longer part of the PDP-11-facing operator surface.
- Split `load kl-echo` from `demo kl-echo`. `load` prepares the one-character guest
  witness for manual operation; `demo` now executes and narrates the complete
  simulated-teletype -> KL11 RX -> guest PDP-11 -> KL11 TX -> output path.
- Observer snapshots during native RUN are coalesced to a 50 ms host presentation
  cadence. Hardware/device events remain exact; repaint frequency cannot become
  the KL11 execution bottleneck.
- Local evidence after closeout reconciliation: 2046/2046 Aiki tests pass; lint,
  fmt check, and treecheck are clean. Cut 9 remains ACTIVE pending the user's
  authoritative `make validate` gate.

## Experiment 005 Cut 10 — KT11-D (2026-08-22)

- Reconstructed KT11-D as a processor-internal KD11-A address-management option, not a UNIBUS device; DMA remains physical.
- Added Kernel/User PAR/PDR banks, SR0/SR2 fault evidence, separate KSP/USP, vector 000250 aborts, PLF/access/W behavior, MFPI/MFPD/MTPI/MTPD, and User privilege restrictions.
- Added DEC timing surcharge and previous-space instruction timing to the shared architectural-time authority.
- Implemented SR0 maintenance/destination mode: when normal management is disabled, only the final destination memory reference relocates/protects; fetch/source/address-calculation references bypass.
- Added the `kt11-d` instrument plus guest `kt-map` and `kt-fault` demonstrations. Focused Cut-10 suites: 93/93 PASS; intrinsic witness remains parity PASS, 30 ms, >2x headroom locally.

## 2026-08-23 — Experiment 005 workspace UX and RK11-D/RK05 Cut 11

- Reconciled the device workspace before adding more peripherals: removed the
  redundant workspace title, compacted tabs to `[name]`, allowed multi-row tab
  wrapping, made body height dynamic, retained Tab/Shift-Tab traversal, and made
  detach/reattach an explicit single-owner presentation move.
- Corrected an implementation detour that had confused 18-bit physical address
  capability with installed core. Installed PDP-11/40 core remains configurable;
  the ordinary experiment configuration is 32K words, while larger legal fixtures
  are used only when a test specifically requires installed memory above that.
  RK11 NPR DMA bypasses KT11-D and DMA to unpopulated memory produces NXM.
- Reconstructed RK11-D/RK05 register/control behavior at 777400–777416 with BR5
  vector 000220 and NPR DMA. DEC-defined RKWC/RKBA/MEX/RKDA progression, INH,
  READ/WRITE, WCHK/RCHK, write lock, geometry/overrun/nonexistent-drive/memory
  errors, and interrupt behavior have focused executable evidence.
- RKCS arithmetic was rewritten with the `bits` module after a left-to-right Aiki
  expression defect corrupted READY/option-bit handling. Controller hardware errors
  remain guest-visible state rather than escaping as Aiki runtime errors.
- Raw RK05 images model logical sector data. FORMAT header/checksum behavior, RKMR
  diagnostic transitions, independent CSE injection, and overlapping multi-drive
  hardware-poll seeks remain explicit Cut-11 deferrals rather than fake successes.
- Live operator witness: guest code programs RKWC/RKBA/RKDA/RKCS and HALTs; the
  disk continues on machine virtual time, wins NPR, and deposits 012345, 076543,
  000777, 177000 at physical 002000..002006. The `[rk11]` tab exposes registers,
  operation/error state, selected geometry, media, and transfer counts.
- Focused local evidence: RK11 contract 39/39, RK11 base 11/11, demo 5/5, observer
  instruments 42/42, core-memory/configuration 72/72; lint/fmt/treecheck clean;
  KD11-A intrinsic capacity gate remained above 2x (40 ms for 100.5044 ms modeled).
  A whole-tree Aiki test walk exceeded the analysis execution window after all
  completed suites remained green. The user's `make validate` is the authoritative
  integrated gate.

## 2026-08-23 — Profiling Network Cut P1 nervous-system foundation

- Started `profiling-network` work from baseline commit `732db8e` and installed
  the current `ai/README.md` working method supplied for this project.
- Refined the active profiling-network proposal around three hard invariants:
  one accounting authority after migration; capture each fact once and derive
  thereafter; legacy accountants may serve as temporary migration oracles but
  may not dictate the network's anatomy or survive as permanent dual writes.
- Split migration from foundation. Cut P1 builds only the neutral nervous system;
  semantic/site migration is P2, realization-accountant migration is P3, and
  reporting/closeout is P4.
- Added `engine/observe/network.go`: source-safe node identity, immutable node
  classification metadata, schema-assigned event/measure IDs, explicit execution
  cursors carrying caller `NodeID`, preallocated atomic flat storage, and a
  bounded preallocated open-addressed direct-edge table with explicit overflow.
  No existing accountant is wired to or duplicated into the network in P1.
- Identity is not a bare name: node kind plus authority/source identity separates
  same-named primitives/functions and same-named functions at different source
  sites. Caller identity is explicit cursor state rather than reconstruction from
  environment frame names.
- Corrected an edge-table concurrency defect during local testing: after losing
  an empty-slot CAS, a writer must re-read the same slot before probing onward or
  concurrent first insertion can create duplicate entries for one edge.
- Local evidence (Go 1.23 disposable facade because the repository requires Go
  1.24): complete `engine/observe` package `go test -race` PASS; focused network
  suite `go test -race -count=20` PASS; steady-state existing-edge capture reports
  0 allocations/run. Repository Go 1.24 build and `make validate` were not run in
  the assistant environment.
- Cut P1 remains **ACTIVE** pending the user's authoritative `make validate` gate.
  If that gate passes, next action is Cut P2: migrate semantic/source-site
  accounting to the network with temporary exact-parity comparison, then remove
  the old semantic/site accounting path in the same cut.

## 2026-08-23 — Profiling Network P1 gate and P2A semantic/site migration candidate

- User reported the authoritative `make validate` gate PASS for Cut P1. Cut P1
  is therefore GATED.
- Refined the former broad P2 into two serial cuts. P2A moves semantic totals and
  source attribution to the network first; P2B then wires explicit execution
  identity and direct call edges. This keeps each cut coherent and prevents
  legacy semantic/site accounting from dictating call-graph design.
- P2A adds network-native semantic event IDs and scoped event capture. In
  attributed mode an event is captured once as `(site node,event)` and flat
  totals are derived from scoped observations at snapshot time. The flat atomic
  event slot is intentionally not also incremented.
- Added source-site network subjects (`NodeSite`) with immutable file/position,
  function, detail, and source metadata. The site cache performs identity
  registration only; all counts remain in the network's bounded preallocated
  scoped-event table.
- Removed semantic scalar counters, `siteKey`/`siteCounter`, and attributed-site
  maps from legacy `Counters`. Production profiling now routes semantic work only
  to `SemanticCapture`; the remaining `Counters` object is explicitly temporary
  realization/coverage machinery for P3. A `ProfileProbe` migration adapter owns
  no accounting state and forwards only still-unmigrated realization facts.
- Coverage remains separate because it is a test-tool coverage facility, not an
  Aiki profiling fact governed by this proposal.
- Local Go 1.23-compatible evidence used the working-method workaround rather
  than attempting a Go 1.24 repository build: `engine/observe` was copied into a
  disposable Go 1.23 facade and `go test -race -count=20 ./engine/observe` PASS.
  New tests prove attributed capture does not dual-write the flat event slot and
  that same-printable source sites remain distinct.
- A broader copied-tree Go 1.23 test attempt was blocked by unavailable external
  module downloads (`github.com/chzyer/readline`, `github.com/gofrs/flock`), not
  by source compilation evidence. Authoritative repository validation remains
  the user's `make validate` gate.
- Cut P2A remains ACTIVE pending user gate. If it passes, next action is P2B:
  explicit function/primitive identity and caller->callee edge wiring.

## 2026-08-23 — Profiling Network P2A user-gate compile correction

- The user's authoritative P2A `make validate` reached Go compilation after
  treecheck PASS and exposed one stale evaluator test reference:
  `ev.Profile.Measurement().Counts.CallSnapshot()` no longer compiles because
  semantic `Counts` is now a network-derived `observe.SemanticCounts` snapshot
  and call-realization accounting remains, temporarily, in the distinct
  `Measurement().Calls` field.
- Corrected only the stale test assertion to read `ev.Profile.Measurement().Calls`.
  This does not add an accountant or compatibility path; it aligns the test with
  the already-existing measurement boundary used by the P2A migration adapter.
- Repository search found no other `Measurement().Counts.CallSnapshot` reference.
- P2A remains **ACTIVE** pending a fresh authoritative `make validate`; the prior
  gate attempt is not counted as a pass. P1 remains GATED.

## 2026-08-23 — Profiling Network Cut P2A gated

- User authoritative `make validate` gate PASS after the focused stale-test fix.
- Acceptance witnesses exercised the unchanged level-zero profile surface:
  selfhost-three-level semantic totals remained arithmetic 1289910,
  comparison 1911310, call 8701738, iteration 1005458, index 1443452,
  with send/receive/store read/store write all zero; the PDP-11 operational
  witness remained arithmetic 688, comparison 804, call 4461, iteration 193,
  index 904, store_read 225, store_write 153.
- Cut P2A is GATED. Next action: Cut P2B execution identity and direct call
  edges. Legacy realization accountants remain intentionally untouched until P3.

## 2026-08-23 — Profiling Network Cut P2B implementation ready for user gate

- Wired the P1 execution cursor/edge substrate into real evaluator call
  boundaries without consulting call-stack names or environment frames.
- Node identity is session-scoped rather than process-global. `NodeRegistry`
  carries a compact token; source-defined function values cache `(registry
  token, NodeID)` and therefore use integer loads after first encounter while
  remaining safe if the same value is observed in a different profiling
  identity space. Nested profile measurements share the parent registry so
  cached IDs remain valid without making node identity global state.
- Function nodes use source file/line/column plus function kind/name; synthetic
  functions with no source identity receive an instance identity. Same
  printable names do not collapse.
- Runtime primitives receive a stable one-based profiling ordinal from the
  authoritative `runtime/primitives` catalog at runtime registration. Each
  profile pre-registers catalog nodes once and steady-state primitive dispatch
  resolves ordinal -> NodeID by array indexing; no name map lookup occurs on
  the call edge path.
- Dynamic `observe.Cursor` state now follows `value.Env` call execution.
  Ordinary calls, tail-call jumps, and the existing `_apply` intrinsic direct
  dispatch record caller->callee edges. `_apply` keeps its established direct
  execution path; `EvalContext` carries observation-only cursor/call hooks so
  profiling does not create a new call execution model.
- Per-node call totals and architectural boundary crossings are post-run
  derivations from captured edges. No primitive-call or boundary-crossing
  counter was added. Same-boundary edges are excluded from the derived
  crossing view.
- Existing `NewProfileProbe` remains depth-flat; edge capture is opt-in through
  `NewProfileProbeWithDepth` until the reporting/CLI cut exposes `-depth`.
- Go 1.23 workaround evidence: a copied tree with only the go directive lowered
  to 1.23 and disposable local stubs for unavailable readline/flock modules
  compiled the affected evaluator/substrate/value/observe/primitives packages.
  Focused race tests for derived edge views, same-name identity, and zero-allocation
  steady-state call capture PASS. A standalone evaluator facade produced
  `<main> -> g -> f -> _equal` with the `_equal` incoming total derived as 1 and
  boundary crossings derived as `function -> runtime: 1`. A focused substrate
  test confirms `_apply` carries the target cursor while retaining direct
  dispatch.
- Cut P2B remains ACTIVE pending authoritative user `make validate` and optional
  profile-surface exercise. No realization accountant was migrated in this cut.

## 2026-08-23 — Profiling Network Cut P2B gated; P3A number migration candidate

- User authoritative gate PASS for P2B: repository validation completed with
  2222/2222 Aiki tests, enginesmoke coverage 32 productions/10 inputs, behavior
  smoke 48/48, and enginesmoke structural check 10 inputs. Focused Go race tests
  also PASS for `engine/observe`, `engine/semantics/evaluator`, and
  `engine/runtime/hal/substrate`.
- The unchanged level-zero selfhost profile remained semantically stable:
  arithmetic 1289910, comparison 1911310, call 8701738, iteration 1005458,
  index 1443452. P2B is therefore GATED.
- Began P3 as smaller serial realization-accountant cuts. P3A migrates number
  realization first; P3B call realization, P3C list realization, and P3D
  environment realization follow independently so an old accountant cannot
  force a distortion into the network.
- P3A registers arithmetic-result and call-return numeric realization as
  schema-assigned network events. Existing evaluator numeric choke points now
  write those facts directly to the network. The legacy `Counters` numeric
  fields, mutators, and snapshots were removed in the same cut; number report
  DTOs are derived from the network snapshot. No numeric dual-write path exists.
- The numeric classifications themselves were preserved because they describe
  real existing representation outcomes at authoritative evaluator boundaries;
  no numeric execution or representation change was introduced to retain them.
- Go 1.23 workaround evidence: copied affected files into the existing disposable
  facade with local readline/flock API stubs. `go test -race ./engine/observe
  ./engine/semantics/evaluator` PASS; substrate package compile-only check PASS.
  Full substrate tests in the facade are invalid because the disposable flock
  stub does not implement locking semantics; that unrelated failure is not used
  as evidence. Building the full CLI facade is also blocked by the intentionally
  minimal readline stub.
- P3A remains ACTIVE pending authoritative `make validate` plus profile parity
  witnesses for the Number arithmetic realization and Number call-return
  realization sections.



## 2026-08-23 — Profiling Network P3A gated; P3B call migration candidate

- User authoritative gate for P3A passed. Both established profile witnesses
  preserved numeric realization exactly: selfhost arithmetic small-integer
  1,122,252 and call-return small-integer 2,180,700; PDP operational arithmetic
  small-integer 679, compact-rational 2, and call-return small-integer 1,184.
  P3A is GATED.
- P3B design decision: legacy `user_entry` and `substrate` are retired rather
  than migrated. They represented two `applyFunctionOwned` branches, not the
  actual function/primitive target population, and omitted direct `_apply` and
  tail-dispatch structure. The network now defines truthful `function` and
  `primitive` transition populations.
- Capture-once rule for call populations: flat profiles record one classified
  transition event; edge profiles record only the caller->callee edge and derive
  the population from callee node kinds. No run writes both representations.
- Tail reuse, tail environment reuse, arity, argument-frame realization, durable
  argument storage, and tail argument ownership transfer remain intentional
  realization facts. They are now network events/measures. Frame realization is
  captured as mutually exclusive new/reused x inline/promoted events and the
  familiar new/reused/promoted report totals are derived.
- Corrected a P2B graph defect discovered during P3B reconciliation: the
  `return <tail-call>` path recorded the semantic/tail-reuse observations but
  failed to advance the explicit profiling cursor. It now records the same
  caller->tail-callee transition as the direct tail-jump path.
- Removed all call accounting fields/mutators/snapshot state from legacy
  `Counters`; it now retains only not-yet-migrated list/environment accounting
  plus the separate coverage test-tool state.
- Assistant evidence using the operative Go-version workaround: copied tree with
  only the Go directive lowered to 1.23 and disposable local API stubs for the
  unavailable `readline`/`flock` modules. `go test -race ./engine/observe
  ./engine/semantics/evaluator` PASS; compile-only `go test -run '^$'
  ./engine/runtime/hal/substrate ./cmd/subcommands/tools/profile` PASS. Full
  substrate tests are not claimed because the disposable flock stub does not
  implement real lock contention semantics.
- P3B remains ACTIVE pending user `make validate` and profile exercise. Expected
  intentional report change: Call realization labels `user_entry`/`substrate`
  become `function`/`primitive`, and their counts may differ because they now
  describe actual transitions, including tail and direct intrinsic dispatch.

## 2026-08-23 — Profiling Network P3B gated; P3C list migration candidate

- User authoritative gate PASS for P3B: repository validation completed with
  2222/2222 Aiki tests, enginesmoke coverage 32 productions/10 inputs, behavior
  smoke 48/48, and enginesmoke structural check 10 inputs. Focused race tests
  PASS for `engine/observe` and `engine/semantics/evaluator`.
- P3B profile witnesses confirm the intentional truthful transition semantics:
  selfhost reports function 4,809,241 and primitive 3,892,499; PDP operational
  reports function 2,550 and primitive 1,917. Semantic and number realization
  witnesses remain stable. P3B is GATED.
- P3C reconciliation found no legacy distortion in the list accountant. The six
  reported facts are direct outputs of `List.Append` realization: promotion,
  extension, growth, and fork are physical append events; elements copied and
  backing slots allocated are numeric measures. They require no execution-model
  change, list node, or synthetic edge.
- P3C registers those six facts in the profiling-network schema, records them
  directly from the existing append realization choke point, and derives the
  existing `ListRealizationCounts` report DTO from the network snapshot. The
  legacy list fields, mutator, and snapshot are removed from `Counters`; only
  environment realization plus separate coverage state remain there.
- P3C is ACTIVE pending assistant evidence and the user's authoritative
  `make validate` plus the established selfhost/PDP list-realization witnesses.
- Assistant Go 1.23 workaround evidence for P3C: copied the four affected code
  files into the existing disposable facade. `go test -race ./engine/observe
  ./engine/semantics/evaluator` PASS; focused substrate append-realization test
  `go test -race ./engine/runtime/hal/substrate -run
  '^TestAdaptiveAppendRecordsRealizationWithoutEvalContext$' -count=20` PASS;
  profile-command compile-only check PASS. The focused append test now reads the
  network-derived `Measurement().Lists` view rather than legacy counters.

## 2026-08-23 — Profiling Network P3C gated; P3D environment migration candidate

- User authoritative gate PASS for P3C: repository validation completed with
  2222/2222 Aiki tests, enginesmoke coverage 32 productions/10 inputs, behavior
  smoke 48/48, and enginesmoke structural check 10 inputs. Both established
  profile witnesses preserved list realization exactly: selfhost 52,928
  promoted / 209,407 extended / 4,039 grown / 0 forked / 274,328 elements
  copied / 760,368 backing slots allocated; PDP operational 5 / 15 / 1 / 0 /
  4 / 28. P3C is GATED.
- P3D reconciliation found no legacy semantic distortion requiring a design
  exception. Physical call/enclosed/isolated environment creation, logical call
  lifetimes including tail reuse, compact binding-block allocation, map
  promotion, and local new/update are direct realization events at existing
  environment choke points.
- The local-size distribution is already derived rather than independently
  counted. Each logical environment lifetime records monotone high-water
  crossings at 1, 2, 3, and 5 locals; the profile report derives max-0, max-1,
  max-2, max-3/4, and max-5+ populations from those crossings and the logical
  call/physical-enclosed populations. Tail `ResetCallEnv` resets the high-water
  lifetime, so reused physical frames remain one physical allocation but form a
  new logical-call observation.
- P3D registers the surviving environment realization facts as profiling-network
  events and routes the existing Env observation hooks directly into the network.
  `Measurement().Envs` is derived from the network snapshot. The legacy
  environment fields, mutators, and `EnvSnapshot` are removed from `Counters`;
  `Counters` now contains coverage-tool state only. The one runner-created user
  enclosed environment, which predates probe attachment, is still explicitly
  registered through the same network event rather than through a side counter.
- Focused assistant evidence using the operative Go 1.23 facade: `go test -race
  ./engine/observe ./engine/semantics/evaluator` PASS; compile-only checks for
  `engine/runner` and the profile command PASS. A focused environment witness
  repeated 20 times under `-race` confirms physical vs logical call populations,
  high-water crossings across a reused tail-call environment, compact allocation,
  promotion, and local new/update are all read from the network-owned
  `Measurement().Envs` view.
- P3D remains ACTIVE pending user `make validate` and the established selfhost/PDP
  environment-realization witnesses.

## 2026-08-23 — Profiling Network P3D gated; coverage follow-on recorded

- User authoritative gate PASS for P3D: repository validation completed with
  2222/2222 Aiki tests, enginesmoke coverage 32 productions/10 inputs, behavior
  smoke 48/48, and enginesmoke structural check 10 inputs. Established selfhost
  and PDP operational profile witnesses preserved the complete environment
  realization populations exactly. P3D is GATED.
- The accountant-removal tranche is complete for profiling: semantic/site,
  number, call, list, and environment realization accounting are network-owned.
  The residual evaluator `Counters` state serves the runtime test-coverage path,
  not profiling.
- Design decision: do not fold coverage redesign into P4. Coverage combines
  static anatomy (what could execute) with dynamic observation (what did
  execute). The profiling network should remain the sole dynamic execution
  authority, while a static program/AST model should own the coverable-site
  universe. Coverage should compare those two rather than maintain a second
  runtime hit accountant or force static responsibility into the network.
- Follow-on cuts P5A/P5B are added after the current profiling tranche. P5A
  reconciles the current `CoverHit(file,line)` path, defines a principled static
  coverable-site model, and determines whether any genuinely missing runtime
  nerve ending is required. P5B migrates runtime coverage to static anatomy +
  network observations, removes duplicate runtime coverage accounting, and
  enriches coverage by file/function/module/library/layer where supported.
- `enginesmoke --coverage` grammar/engine structural coverage remains a separate
  concern unless later evidence shows it asks the same execution question.
- Exact next action: continue with P4 graph production/reporting/closeout; do not
  start coverage redesign until the P4 tranche is gated.

## 2026-08-23 — Profiling Network P4A graph production candidate

- P3D user gate and both established environment-realization witnesses PASS;
  P3D is GATED. The profiling accountant-removal tranche is complete.
- Refined broad P4 into serial P4A (graph production/reporting) and P4B
  (targeted allocation attribution/closeout) so the optional expensive
  allocation mechanism cannot dictate the basic network/report design.
- P4A exposes `-depth 0|N|full`. Positive depths all capture the same direct
  caller->callee edge authority; N-hop and unrestricted traversal are derived
  after execution. Level zero remains the existing flat path.
- Graph reporting derives top primitive call populations, top direct edges,
  true boundary crossings, file/module-library/layer rollups, direct callers,
  and reachable subgraphs. No independent report counters are introduced.
- Deliberately did not manufacture an inclusive/exclusive call “cost”: the
  network currently owns call populations, not a cost measure for which such a
  rollup would have a coherent meaning.
- Disposable Go-1.23 facade evidence: `go test -race ./engine/observe
  ./engine/semantics/evaluator` PASS; compile-only checks for `engine/runner`
  and profile command PASS. A disposable facade binary successfully profiled
  the PDP 60,002-instruction operational witness at depth 1: 428 nodes, 371
  direct edges, edge_overflow 0; true crossings included function->runtime
  1688, function->provider 198, function->intrinsic 13, function->host 12,
  intrinsic->host 6. Top primitives began `_equal` 591, `_length` 238,
  `_store_get` 225. `-callers _equal` reported `equal` 486 and `is_error` 105;
  `-depth 2 -from from_base` produced the expected two-hop reachable graph.
- P4A remains ACTIVE pending overlay delivery and authoritative user gate.
- The disposable full-tree facade is not used as a selfhost parity oracle:
  replacing unavailable host dependencies with stubs changes enough module/file
  behavior to shift the selfhost workload's dynamic counts. The PDP operational
  witness remains exact under the facade and is used for causal-graph evidence;
  level-zero selfhost compatibility remains an authoritative user-tree check.

## 2026-08-23 — Profiling Network P4A gated; P4B targeted allocation candidate

- User authoritative gate PASS for P4A: repository validation completed with
  2222/2222 Aiki tests, enginesmoke coverage 32 productions/10 inputs, behavior
  smoke 48/48, and enginesmoke structural check 10 inputs. Level-zero selfhost
  output remained unchanged. PDP operational depth-1 witness produced 428 nodes,
  371 direct edges, edge_overflow 0, true boundary crossings, expected primitive
  populations, and direct callers of `_equal`; depth-2 `from_base` traversal
  produced the expected two-hop reachable graph. P4A is GATED.
- P4B allocation design keeps allocation measurement optional and on the
  network's terms. `-alloc-target <primitive>` resolves the registered primitive
  once to its existing NodeID, requires edge capture, and allocates bounded
  allocation-edge storage only for that diagnostic run. Calls to the selected
  primitive are bracketed with `runtime.ReadMemStats`; bytes/mallocs are attached
  to the existing caller->callee identity. Edge call counts remain the sole call
  population authority and routine level-0/level-1 profiling has no allocation
  table or ReadMemStats-per-call path.
- Allocation-bracket semantics are explicitly diagnostic: runtime MemStats is
  process-global, so unrelated concurrent allocation can contaminate a bracket;
  the delta is inclusive of work nested inside the selected primitive call, so
  recursively nested selected calls can overlap and must not be treated as a
  partition of total program allocation. Measured-interval substrate totals and
  Go allocation pprof remain complementary external measurements.
- Reconciled legacy-disposition wording: `SemanticProbe`/`AttributionProbe` remain
  useful execution-facing nerve contracts, and `SemanticMeasurement` plus the
  realization-count structures remain result DTOs. They own no profiling state
  and are not competing accountants; deleting them merely to satisfy old naming
  would not improve the single-authority architecture.
- Assistant Go-1.23 facade evidence so far: race tests PASS for `engine/observe`
  and `engine/semantics/evaluator`; compile-only checks PASS for `engine/runner`,
  profile command, and HAL substrate. A real facade run of the list-append
  workload with `-depth 1 -alloc-target _append` attributed nonzero allocator
  activity to the existing `append -> _append` edge while retaining the ordinary
  graph authority.
- P4B remains ACTIVE pending final focused tests, documentation/overlay delivery,
  and user `make validate` plus targeted-allocation exercise.
- Final assistant P4B focused evidence: `go test -race -count=20
  ./engine/observe ./engine/semantics/evaluator` PASS; the two `_apply`
  callgraph/allocation-callback tests PASS for 20 race-enabled repetitions;
  compile-only checks PASS for runner/profile command/substrate. The full
  substrate suite is not claimed in the facade because the disposable flock
  stub intentionally cannot satisfy lock-contention tests.
- Comparative list-append witness: ordinary depth-1 and targeted `_append`
  runs both produced 283 nodes, 5 direct edges, and 15,001 function->runtime
  crossings. The targeted run alone added `append -> _append` allocator
  attribution (about 1.25 MiB / 15k mallocs in this run), confirming optional
  measurement does not create or alter graph call authority. Exact allocator
  deltas are intentionally not a golden value.
- Exact next action: deliver P4B overlay. User runs `make validate`, confirms
  ordinary level-zero/depth-one behavior remains intact, and exercises
  `-depth 1 -alloc-target _append extra/profiling/03-list-append.ai` for a
  nonzero `append -> _append` targeted allocation row. P4B is not GATED until
  that user evidence passes.

## 2026-08-23 — Profiling Network P4B gated; P5A coverage model reconciled

- User authoritative gate PASS for P4B: repository validation completed with
  2222/2222 Aiki tests, enginesmoke coverage 32 productions/10 inputs, behavior
  smoke 48/48, and enginesmoke structural check 10 inputs. Ordinary and targeted
  15,000-append runs both produced 283 nodes, 5 direct edges, edge_overflow 0,
  and 15,001 function->runtime crossings. Targeted `_append` attribution added
  only the allocation dimension (`append -> _append`, nonzero bytes/mallocs),
  and flat-mode `-alloc-target` was correctly rejected. P4B is GATED; the
  profiling tranche P1-P4 is complete.
- P5A inspected the residual runtime coverage path end to end. The old dynamic
  fact is one `Evaluator.Eval` entry recorded by `CoverHit(file,line)`. Because
  module import and spawned execution use the same evaluator callback, those
  executions can participate when the coverage instrumented evaluator is in use.
- The old summary denominator is not a static coverable universe. It includes
  every physical line of each file that has at least one runtime hit, excludes
  files that never receive a hit, and therefore counts comments/blank/
  punctuation-only lines in observed files while making wholly unobserved files
  invisible.
- Existing semantic-work observations are insufficient for exact runtime
  coverage because arithmetic/call/etc. do not fire for every Eval entry. The
  one genuine missing dynamic fact is `execution.eval` at a source site.
- Added an optional evaluator `EvalProbe` nerve and network-owned
  `observe.EvalCapture`. It records `execution.eval` as scoped network events;
  the evaluator-side hook owns no accounting state and is nil-gated when unused.
  P5A does not wire the test command to this nerve, so current coverage behavior
  remains unchanged until P5B.
- Added `engine/coverage` as the static anatomy authority. A static coverable
  site is a source-backed non-`TERMINAL` AST node; line coverage is a rollup of
  distinct lines containing such sites. Static sites carry file, lexical
  function, module/library, and semantic-layer coordinates and do not require
  runtime NodeIDs for unexecuted code. `observe.ModuleFromFile` is now the shared
  module-coordinate derivation used by dynamic graph and static coverage views.
- Grammar-production coverage in `enginesmoke` remains separate structural
  coverage and is not a runtime execution-accounting concern.
- Assistant Go-1.23 facade evidence: `go test -race ./engine/observe
  ./engine/coverage ./engine/semantics/evaluator` PASS; observe+coverage also
  passed 20 race-enabled repetitions, and evaluator passed 5 race-enabled full
  package repetitions. Unavailable readline/flock dependencies were replaced by
  disposable API stubs solely in the facade, per the operative working method.
- P5A remains ACTIVE pending overlay delivery and user `make validate`. Exact
  next action after gate: P5B wires `aiki test -cover` to static anatomy plus
  network `execution.eval` observations, removes `Counters`/`CoverHit`, and
  exposes the agreed coverage rollups without creating another dynamic
  accountant.

## 2026-08-23 — Profiling Network P5A gated; P5B coverage migration active

- User authoritative gate PASS for P5A: repository validation completed with
  2222/2222 Aiki tests, enginesmoke coverage 32 productions/10 inputs, behavior
  smoke 48/48, and enginesmoke structural check 10 inputs. The legacy coverage
  command also ran successfully and supplied the pre-migration repository-wide
  witness (57.2%, 14237/24902 physical lines). P5A is GATED.
- P5B removes the residual evaluator coverage accountant. `aiki test -cover` now
  shares one network-backed `EvalCapture` across test executions, builds static
  parsed anatomy separately, and derives coverage by comparing static executable
  lines with network `execution.eval` observations. `Counters`/`CoverHit` and the
  `RunWithCounters*` coverage path are removed.
- Intentional denominator change: the legacy denominator counted every physical
  line in any file that happened to receive a hit; the replacement denominator
  counts distinct parsed executable lines and can include wholly unexecuted
  source selected statically. Example witness: `lib/list` preserves 163 hit lines
  while changing from 163/257 (63.4%) legacy physical-line coverage to 163/174
  (93.7%) executable-line coverage. This is an intentional model correction, not
  lost execution observation.
- Repository-scope policy was corrected during P5B after review: `engine/coverage`
  remains portable and contains no Aiki-specific `surface/experiment/example`
  taxonomy. Generic coverage facts are file/function/module/layer/site plus
  hit/total. The `aiki test` command alone maps repository paths to report
  populations (`lib/` supported, `experiments/` experiments,
  `extra/samples|examples/` examples, remainder auxiliary). This path policy is
  replaceable for another codebase and does not alter nervous-system identity.
- Experiments and examples remain coverable/reportable evidence but do not define
  the supported-library headline. Repository-wide summary also retains an
  all-executable-Aiki population.
- Assistant Go-1.23 facade evidence after the policy correction: `go test -race
  ./engine/coverage ./engine/observe ./engine/semantics/evaluator
  ./cmd/subcommands/dev/test` PASS. A command-level `lib/list` witness passed
  53/53 tests and reported supported/list coverage 163/174 (93.7%).
- P5B remains ACTIVE pending final repository-wide facade exercise, overlay
  packaging, and authoritative user `make validate`/coverage exercises.

- Final P5B local facade evidence after separating repository policy from the
  portable coverage model: `go test -race ./cmd/subcommands/dev/test
  ./engine/coverage ./engine/observe ./engine/semantics/evaluator` PASS. Command
  witnesses for `lib/list` passed 53/53 tests and produced file/function/module/
  layer/scope views from the same static anatomy + network hits. The supported
  library result is 163/174 executable lines (93.7%). Experiment 002 passed
  216/216 tests and reported its experiment population separately while also
  showing imported supported-library dependencies. A repository-wide facade
  coverage run was attempted but exceeded the assistant execution timeout after
  progressing through the experiment tests; this is not claimed as a full gate.
- Exact next action: deliver P5B overlay. User applies it, removes
  `engine/semantics/evaluator/counters.go`, runs `make validate`, then exercises
  `aiki test -cover ./...` plus selected `-coverview` rollups. P5B remains ACTIVE
  until that authoritative evidence passes.

## 2026-08-23 — P5B hot-path correction after repository coverage slowdown

- The first P5B handoff was not gated. During the user `aiki test -cover ./...`
  exercise, coverage became noticeably slower as the run progressed. Treating
  this as evidence rather than waiting for completion exposed a design flaw in
  the initial dynamic coverage nerve.
- Initial P5B `EvalCapture` performed source-site construction plus a mutex/map
  identity lookup on every `Evaluator.Eval`, followed by insertion/lookup in the
  generic scoped-event edge table. As the shared repository-wide capture grew,
  that put growing identity/table work on the hottest evaluator path. This
  violated the profiling-network rule that steady-state observation use compact
  identity and bounded preallocated storage.
- Corrected the design rather than layering a workaround over it. `syntax.Node`
  now carries only a generic atomic profiling `NodeBinding` cache
  `(registry token, NodeID)`. On first encounter, `EvalCapture` resolves and
  registers the source-site node and stores that binding. Every subsequent Eval
  hit uses the cached integer ID and increments dense, preallocated network-owned
  node-hit storage. No coverage counts live on the AST object.
- `Network` now explicitly supports dense node hits as a primitive observation
  form alongside edges, events, and measures. Coverage uses node hits because
  the execution fact is occurrence at an already-identified AST site; the
  previous `execution.eval` scoped-event declaration/storage is superseded.
- The steady-state evaluator path no longer constructs `SemanticSite`, takes the
  EvalCapture mutex, performs a Go map lookup, or probes the generic scoped-event
  table. The slow path occurs only when an AST object lacks a valid binding for
  the active registry.
- Assistant Go-1.23 facade evidence after correction: `go test -race
  ./engine/observe ./engine/coverage ./engine/semantics/evaluator
  ./cmd/subcommands/dev/test` PASS. `testing.AllocsPerRun` for a cached Eval hit
  is zero. A disposable 10,000,000-hit witness split into two 5,000,000-hit
  halves measured 39.79 ms then 39.92 ms, showing no growth with accumulated hit
  count in the dense path.
- P5B remains ACTIVE. Exact next action: deliver the P5B hot-path fix overlay on
  top of the user's current ungated P5B tree. User reruns `make validate` and
  `aiki test -cover ./...`; acceptance specifically requires that repository-wide
  coverage no longer exhibits progressive slowdown, then checks scope/module/
  layer/function views before P5B may be called GATED.

## 2026-08-23 — P5B coverage lifetime correction after rebuilt-binary capacity failure

- User rebuilt `aiki` after the P5B hot-path correction and reran the authoritative repository-wide coverage witness. Ordinary `aiki test ./...` passed 2222/2222 tests in 33.440s. The rebuilt `aiki test -cover ./...` then failed after progressing into Experiment 005 with `panic: profiling node hit outside configured node-hit capacity` from `Network.HitNode` via `EvalCapture.BindAndHit`.
- This establishes a separate correctness defect from the earlier hot-path slowdown: one fixed-capacity coverage network was incorrectly shared across all independent test-program executions. Repository-wide coverage accumulated unrelated AST-site identities until the network exhausted its node-hit capacity.
- Corrected the lifetime boundary rather than increasing capacity. Each test program now receives its own bounded `Network`/`EvalCapture`, matching the fresh runtime already created per test file. After a test execution completes, its immutable `EvalSiteCount` observations are appended to analysis-side coverage input; the network itself is not shared across unrelated programs.
- This preserves the architectural contract: there is still one dynamic nervous system per execution, and coverage analysis merges completed observations. No second runtime accountant or repository-global dynamic counter was introduced.
- Focused Go-1.23 facade compile/unit evidence for the modified test command passes. P5B remains ACTIVE pending user rebuild, `make validate`, and a successful repository-wide `aiki test -cover ./...` witness without capacity failure or progressive slowdown.


## 2026-08-23 — Profiling-network tranche completed after single-authority audit

- User reported final `make validate` PASS after P5B hot-path and lifetime
  corrections. The authoritative repository-wide witness passed 2222/2222 tests;
  ordinary `aiki test ./...` took 32.341s and `aiki test -cover ./...` took
  45.721s, with the coverage run completing without progressive slowdown or
  node-hit capacity failure.
- Before closing the tranche, performed a source-level hygiene audit for legacy
  accountants, duplicate dynamic truth, state-owning adapters, and stale
  migration vocabulary. Production search found no live `CoverHit`, evaluator
  profiling `Counters`, `RunWithCounters*`, or old semantic/number/call/list/env
  accounting subsystem.
- Confirmed `observe.Network` is the only mutable Aiki execution-accounting
  substrate. `ProfileProbe`, `SemanticCapture`, and `EvalCapture` route facts
  into it; registries/bindings cache identity only; measurement/count structs are
  snapshot/report DTOs; coverage merges immutable per-execution observations
  only after each nervous-system lifetime ends.
- Remaining `Counters` in `engine/semantics/value.FixedStore` is unrelated store
  representation state. Historical mentions in session history and completed
  proposals are retained as migration evidence.
- Removed closeout naming debris: evaluator profiling tests/helper names and
  runner semantic-profile tests no longer use the obsolete `Counters` vocabulary;
  corrected an attribution comment that incorrectly referred to coverage.
- Experiment 002's small run-to-run coverage cardinality variation was traced to
  its intentionally asynchronous operator controller (`spawn` plus interrupt at
  an instruction boundary), not accepted as unexplained accounting variance.
- Proposal `profiling-network.md` marked COMPLETED and moved from
  `proposals/active` to `proposals/completed`. The final architecture has one
  dynamic nervous system; coverage combines static parsed anatomy with dynamic
  observations from that system.

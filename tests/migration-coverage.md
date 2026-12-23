# Migration coverage: upstream suite → cc-router

Every assertion site in dotfiles' `scripts/test-cc-harness-agents.sh` and where
it lives now. Source: dotfiles `5eecae2` (blob `5526f4f1666d`), the bash
implementation's suite at the equivalence baseline (first mapped at `f429346`;
the deltas are summarized below).

Counts are **assertion call sites**, not executed assertions: loops and
`assert_secret_safe` (three checks) expand at run time. The routing suite here
runs 492 assertions (`tests/run`), the wrapper suite 184.

| Disposition | Sites |
|---|---|
| ported verbatim | 255 |
| ported, amended after the cutover (Codex minor discovery) | 7 |
| moved with the wrapper (`tests/test-claude-wrapper.sh`) | 48 |
| stays in dotfiles (.zshrc wiring, listening.zsh) | 8 |
| ported with a harness adaptation (noted per row) | 18 |
| retargeted after the kimi row was removed (noted per row) | 7 |
| replaced by an equivalent behavioural check | 7 |
| retired (curl-specific, justified per row) | 2 |
| **total** | **352** |

**How the harness changed.** The bash helper shelled out to curl and nc, which
PATH fakes intercepted; the Go binary does HTTPS and TCP itself. A loopback
test gateway (`tests/gateway`) now plays the server, and `run_capture`
translates the upstream `FAKE_CURL_*` / `FAKE_NC_*` knobs into test-gateway state,
so the call sites and assertion bodies stay as they were. Remote-route runs use
`tests/testdriver` (production code trusting only the test gateway CA — certificate
verification stays on); the production binary's own remote path is covered by
`tests/contract_test.go`.

**Added beyond upstream** (previously untested): credential verdicts and
newest-usable selection (`TestCredVerdict`, `TestCheckCredsNewestUsableWins`),
marker edge cases, TLS untrusted/hostname, timeouts, chunked body cap, proxy
precedence, true PID replacement, exit and signal propagation, exact argv,
bare vs. namespaced ids, symlink relocation, the `models.tsv` override, the
config file, usage and `HOME` handling.

**Implementation-specific checks retired**: curl argv (`--header @-`, flags) —
there is no curl; missing `jq`/`curl`/`nc` branches — the binary has no such
runtime dependencies.

**Delta `f429346` → `de7a736`** (dotfiles #44, Codex tier routing without
the retired Spark model): a tenth table column `fable`
(`ANTHROPIC_DEFAULT_FABLE_MODEL`), one Codex ladder in all four codex rows at a
shared 372000 ceiling, and an override ceiling capped at the row's. Ported:
the exported-ladder loop, the catalog-only gpt-6 ids that move no rung, the
missing-family and shared-haiku-rung cases, the unmeasured gpt-6 windows, the
override cap, and resolve-model refusing retired or not-yet-carried ids. The
shared-tier resolve case upstream drives through a rewritten copy of the script;
here it is a user `models.tsv` (adapted).

**Delta `de7a736` → `5eecae2`** (dotfiles #45, gpt-6-sol/luna as the Codex
Sol/Luna rungs): data — sol/luna primaries and the opus/haiku rungs move to
gpt-6, their floor-tested 372000 joins the verified windows; behaviour — the
retained list keeps the superseded gpt-5.6-sol/luna resumable on their own id
(resolve-model: primary > tier > retained > family, a retained id whose row is
gone is refused before the family fallback), and a retained pin swaps only the
primary and the rungs equal to it. The stale-retained case upstream rewrites
the retained list in a copy of the script; the list is policy in the binary,
so here a user `models.tsv` drops the row instead (adapted). Every upstream
site is mapped.

**After the cutover: the kimi row is gone** (cc-router, 2026-10-02 — the Kimi
subscription ended, so the route cannot work). No case is retired: every kimi
case tested a mechanism that still exists, so each was retargeted to a row that
still exercises it (rows marked *retargeted*). The kimi verified windows stay:
they describe the models, not the packaged row, so a user `models.tsv` that
keeps a kimi row keeps its real ceiling. `kimi-k3`/`kimi-k3-256k` joined the
existing resolve-model refusal loop (same call site, +2 runtime assertions): a
historical kimi session is refused, which the resume bridge turns into the
Anthropic default with a notice — no retained entry.

**Changed here after the cutover** (cc-router, 2026-10-02, Codex minor
discovery): within the verified major 6 every Codex role takes the newest
offered `gpt-6[.n]-<role>` and inherits 372000; an override moves only the
rungs in the replaced primary's class, and the other roles keep discovering.
Rows marked *amended* below assert the new behaviour; the codex discovery,
resume and resolve-model cases were added.

**The wrapper moved** (cc-router, 2026-10-16, from dotfiles `e560b4d`):
`share/claude.zsh` and the resume bridge `cmd/cc-harness-resume/` came across
with their suites. The wrapper sites of dotfiles' `test-cc-harness-agents.sh`
(rows marked *moved*) run in `tests/test-claude-wrapper.sh`; `.zshrc` wiring,
`listening.zsh` and the statusline parity stay in dotfiles. The flags now come
from `cc-harness-agents names`, so the per-row selector check became a loop over
the effective table, plus cases for a user table adding and dropping a flag,
unknown options passing through, and a missing helper.
`scripts/test-cc-harness-resume.py` came across whole as
`tests/test-cc-harness-resume.py` (38 tests; harness adapted to the package
layout and a hermetic `HOME`), plus the not-served decision: a recorded model
the gateway dropped fails the resume naming `--proxy <agent>` and `--noproxy`
(through the wrapper and the shim; both ways forward start), a route
failure stays an error with its layer and status, and neither an explicit flag
nor `--local` nor a native session asks the remote route. `names` and `serves`
have their own cases in the routing suite.

**Parsing moved below the wrapper** (cc-router, restore-routed-sessions): the
flag parsing, conflicts and the resume restore left `share/claude.zsh` for
`cc-harness-agents launch`, which the wrapper and the new executable shim both
call. The moved sites keep their assertions; what changed is the harness. The
wrapper and resume suites no longer fake the helper: they run the real
`launch` (as `tests/testdriver`) against the test gateway and read the routing
a fake Claude received (`CC_ROUTER_AGENT`, `CLIPROXY_ROUTE`) where they used to
read the helper's argv. Two cases changed meaning: a plain launch now passes
through the helper (it must — the shim has no other path), so "never reaches
the helper" became "never routes and reaches Claude unchanged"; and a missing
helper is now refused instead of launching unparsed. Added: the shim (direct
launch, no lingering process, exit status, link resolution, recursion and
missing-launcher refusals), the `CC_ROUTER_AGENT` marker in both routes, and
the session-record cases in `tests/test-cc-harness-resume.py` (`SidecarTests`),
including the render-order case (a late writer of an older render loses).

**Routing by value** (cc-router, issue #17 as redesigned with Robert,
2026-10-19): `claude --proxy <agent|model>` and `--local <agent|model>` replace
the per-row `--<agent>` flags and the boolean `--local`, `--noproxy` is the
explicit native choice, and the `--fable/--opus/--sonnet/--haiku` shorthands
are deprecated but stay native (`--opus` never takes the opus row). The moved
wrapper rows keep their assertions in today's spelling (`--proxy sol` for
`--sol`, `--local sol` for `--local --sol`); the per-row loop now runs
`--proxy <row>`; the shorthand rows also assert the notice. Added: both value
forms, missing, empty and unknown values, a model id pinned on the agent
serving it, the deprecated spellings still routing with a notice (a prompt
after a bare `--local` stays a prompt), `--noproxy` (conflicts, with
`--model`, a resumed routed session on the account default, the routing recipe
dropped inside a routed session), and in the resume suite: Anthropic ids
resuming natively without a record, the opus row restored only from its
record, and a record on a vanished row resuming a `claude-*` id natively.

**Claude minor discovery** (cc-router, 2026-12-23): the opus row discovers like
the Codex rows — within major 5 each family takes its newest offered
`claude-<family>-5[-<n>]` and inherits 1000000. No upstream site changed. Added:
the Claude discovery, pin and fallback cases, resolve-model refusing a
superseded and a not-yet-listed minor, and `--proxy` pinning a minor newer than
the table; the wrapper and resume catalogs now serve superseded ids too.

| Upstream line | Assertion | Here |
|---|---|---|
| 318 | remote list succeeds | ported verbatim |
| 319 | remote list probes exactly once | ported verbatim |
| 320 | remote list marks a returned model available | ported verbatim |
| 321 | remote list marks a missing model unavailable | retargeted: grok without its composer haiku rung (was kimi without kimi-k2.7-code) |
| 322 | remote list emits every table row | ported verbatim |
| 323 | a captured listing carries no header line | ported verbatim |
| 338 | the wrapper has a --$agent selector | replaced: every row `names` prints is a consumed flag (tests/test-claude-wrapper.sh); the statusline half of the parity check stays in dotfiles |
| 340 | the wrapper has a --$agent selector | replaced: every row `names` prints is a consumed flag (tests/test-claude-wrapper.sh); the statusline half of the parity check stays in dotfiles |
| 366 | an explicit header is accepted | ported verbatim |
| 367 | the header names all four columns | ported verbatim |
| 368 | the header leaves every agent row intact | ported verbatim |
| 371 | every available column starts at one shared offset | ported verbatim |
| 372 | short names are padded to the widest row | ported verbatim |
| 379 | an explicit no-header is accepted | ported verbatim |
| 380 | no-header keeps the local listing at one line per agent | ported verbatim |
| 386 | an unknown list flag is a usage error | ported verbatim |
| 387 | usage documents the header flags | ported verbatim |
| 402 | the default captured listing succeeds | ported verbatim |
| 403 | the default captured listing starts with an agent row | ported verbatim |
| 404 | remote probe uses the fixed models URL | replaced: the test gateway asserts `GET /c/<case>/v1/models` on the configured gateway |
| 405 | remote probe disables redirects | replaced: redirect case (302 reported, target never requested) in the suite + TestProbeClassifiesFailures |
| 406 | remote probe caps the response body at 1 MiB | replaced: 1 MiB body-cap case in the suite + TestProbeClassifiesFailures (incl. chunked) |
| 407 | remote probe restricts the protocol to HTTPS | replaced: plaintext URL refused with exit 3 and no request (suite) + TestSettingValidation |
| 408 | remote probe tells curl to read headers from stdin | retired: curl-specific transport (`--header @-`); the Go probe builds headers in memory and spawns no process. Security intent kept by the test gateway header assertions and TestProductionRemoteRoute (no secret in diagnostics) |
| 409 | remote probe sends bearer authentication | ported (reads the test gateway request log) |
| 410 | remote probe sends the Access client ID | ported (test-gateway log; header name canonicalized by the server) |
| 411 | remote probe sends the Access client secret | ported (test-gateway log; header name canonicalized by the server) |
| 412 | curl argv hides probe secrets | retired: there is no curl argv; no child process exists in the probe |
| 413 | remote probe never enables redirect following | replaced: redirect case (never followed) |
| 414 | remote list stderr hides secrets | ported verbatim |
| 426 | explicit profile override succeeds | ported verbatim |
| 427 | explicit profile resolves its API key indirectly | ported verbatim |
| 428 | explicit profile resolves its Access ID indirectly | ported verbatim |
| 429 | explicit profile secret is absent from stderr | ported verbatim |
| 445 | remote exec succeeds | ported verbatim |
| 446 | remote exec probes exactly once | ported verbatim |
| 447 | remote exec exports the fixed HTTPS base URL | ported; asserts the configured test-gateway URL instead of the personal host |
| 448 | remote exec exports the selected API key | ported verbatim |
| 449 | remote exec identifies the route | ported verbatim |
| 450 | remote exec preserves NO_PROXY | ported verbatim |
| 451 | remote exec preserves no_proxy | ported verbatim |
| 452 | remote header merge preserves order and canonicalizes Access headers | ported verbatim |
| 453 | remote header merge removes inherited Access ID | ported verbatim |
| 454 | remote header merge removes inherited Access secret | ported verbatim |
| 455 | remote exec clears provider selectors | ported verbatim |
| 456 | remote exec clears the gateway selector | ported verbatim |
| 457 | remote exec clears the Anthropic Google selector | ported verbatim |
| 458 | remote exec exports the primary model | ported verbatim |
| 459 | remote exec preserves target argv | ported verbatim |
| 460 | remote exec stderr hides secrets | ported verbatim |
| 483 | remote headers reject $header_case input | ported verbatim |
| 484 | remote header $header_case error hides secrets | ported verbatim |
| 493 | local list succeeds | ported verbatim |
| 494 | local list uses only the reachability probe | ported verbatim |
| 495 | local list keeps provider availability checks | amended: asserted on terra (sol now carries the last-known label) |
| 506 | local exec succeeds | ported verbatim |
| 507 | local exec uses only the reachability probe | ported verbatim |
| 508 | local exec exports the loopback gateway | ported; asserts the test gateway port instead of the fixed 8317 |
| 509 | local exec exports the local token | ported verbatim |
| 510 | local exec identifies the route | ported verbatim |
| 511 | loopback bypass is added only locally | ported verbatim |
| 512 | local lowercase bypass matches the merged list | ported verbatim |
| 513 | local exec preserves non-Access custom headers | ported verbatim |
| 514 | local exec removes every inherited Access ID | ported verbatim |
| 515 | local exec removes every inherited Access secret | ported verbatim |
| 516 | local exec clears the gateway selector | ported verbatim |
| 517 | local exec clears the Anthropic Google selector | ported verbatim |
| 524 | local exec rejects an unreachable loopback gateway | ported verbatim |
| 525 | local reachability error names the local gateway | ported; asserts the test gateway port instead of the fixed 8317 |
| 526 | local reachability failure never invokes curl | ported verbatim |
| 542 | local headers reject $header_case input | ported verbatim |
| 553 | local list still exits 0 without a fallback marker | ported verbatim |
| 554 | a missing marker still lists every row | ported verbatim |
| 555 | a missing marker marks every row unavailable | ported verbatim |
| 556 | a blocked local listing still labels the last-known model | ported verbatim |
| 557 | and stays at four columns | ported verbatim |
| 558 | the missing marker note names the fix | ported; generic default hint (personal `--mars-stopped` flag is configuration now, see TestConfigFile) |
| 566 | local exec refuses without a fallback marker | ported verbatim |
| 567 | the exec refusal names the fix | ported; generic default hint |
| 575 | local exec refuses an expired fallback marker | ported verbatim |
| 576 | the expired marker is named as expired | ported verbatim |
| 577 | the expired marker names the fix | ported; generic default hint |
| 585 | local list reports an expired marker per row | ported verbatim |
| 594 | local exec refuses a corrupt fallback marker | ported verbatim |
| 595 | a corrupt marker is reported as unusable | ported verbatim |
| 604 | the marker gate precedes the token and gateway probes | ported verbatim |
| 605 | the marker reason wins over the token reason | ported verbatim |
| 606 | the token probe never ran | ported verbatim |
| 607 | the gateway probe never ran | ported verbatim |
| 616 | a prepared fallback still requires the gateway token | ported verbatim |
| 617 | the token probe runs once the marker is valid | ported verbatim |
| 638 | remote probe failure exits 1 ($expected) | ported verbatim |
| 639 | remote probe classifies $expected | ported verbatim |
| 640 | failed remote exec still probes exactly once ($expected) | ported; request count observed by the test gateway — 0 for the two transport failures (the request never arrives; for TLS the secrets never reach the peer) |
| 641 | remote $expected error hides secrets | ported verbatim |
| 653 | remote exec rejects a missing requested model | ported verbatim |
| 654 | missing-model error names only the model | ported verbatim |
| 655 | missing-model stderr hides secrets | ported verbatim |
| 666 | remote list completes when a tier model is missing | ported verbatim |
| 670 | remote list validates the shared haiku rung (${agent_model%%:*}) | ported verbatim |
| 672 | missing Codex tier does not affect unrelated rows | ported verbatim |
| 673 | missing-tier stderr hides secrets | ported verbatim |
| 690 | remote list succeeds with a full catalog | ported verbatim |
| 691 | a complete catalog makes astra available | ported verbatim |
| 711 | $agent execs against a catalog without spark | ported verbatim |
| 712 | $agent exports its own primary | ported verbatim |
| 713 | $agent exports the shared Astra/Sol/Terra/Luna ladder | ported verbatim |
| 714 | $agent exports the smallest rung's window | ported verbatim |
| 715 | $agent execs without a note (nothing selected, nothing assumed) | ported verbatim |
| 732 | a catalog with gpt-6 variants still execs sol | ported verbatim |
| 733 | catalog-only variants move no codex rung | amended: variants and a 7.x move no codex rung (gpt-6.1-sol now does) |
| 734 | catalog-only variants leave the ceiling alone | amended: variants and a 7.x leave the ceiling alone |
| 749 | a pinned superseded sol still execs while served | ported verbatim |
| 750 | the superseded pin is not upgraded | ported verbatim |
| 753 | a retained pin swaps the primary and keeps the other rungs | ported verbatim |
| 754 | the superseded pin keeps its measured window | ported verbatim |
| 755 | and nothing about it is unknown | ported verbatim |
| 766 | a pinned superseded sol the route dropped is unavailable | ported verbatim |
| 767 | and the dropped id is named, not remapped | ported verbatim |
| 781 | a missing Terra family makes even astra unavailable | ported verbatim |
| 782 | the missing family is named | ported verbatim |
| 796 | remote list completes when astra is absent from the catalog | ported verbatim |
| 797 | an absent astra primary marks its row unavailable | ported verbatim |
| 798 | an absent astra takes the sol row's fable rung with it | ported verbatim |
| 799 | an absent astra leaves unrelated rows alone | ported verbatim |
| 808 | invalid profile syntax is a capability error | ported verbatim |
| 809 | invalid profile syntax has a safe diagnostic | ported verbatim |
| 819 | control characters in remote secrets are rejected | ported verbatim |
| 820 | control-character error is generic | ported verbatim |
| 821 | secret-validation stderr hides secrets | ported verbatim |
| 831 | empty remote credentials are rejected | ported verbatim |
| 832 | empty-credential error is generic | ported verbatim |
| 833 | empty-credential stderr hides other secrets | ported verbatim |
| 897 | zsh wrapper routes foreign models remotely by default | moved with the wrapper: tests/test-claude-wrapper.sh |
| 898 | zsh remote prefix omits --local | moved with the wrapper: tests/test-claude-wrapper.sh |
| 899 | zsh remote route preserves prompt argv | moved with the wrapper: tests/test-claude-wrapper.sh |
| 902 | zsh wrapper accepts --local with a foreign model | moved with the wrapper: tests/test-claude-wrapper.sh |
| 903 | zsh local prefix delegates route selection to helper | moved with the wrapper: tests/test-claude-wrapper.sh |
| 906 | zsh wrapper treats --local after bare -- as passthrough | moved with the wrapper: tests/test-claude-wrapper.sh |
| 907 | passthrough --local does not select local routing | moved with the wrapper: tests/test-claude-wrapper.sh |
| 908 | passthrough --local reaches Claude argv | moved with the wrapper: tests/test-claude-wrapper.sh |
| 911 | zsh wrapper rejects --local without a foreign model | moved with the wrapper: tests/test-claude-wrapper.sh |
| 912 | zsh wrapper explains bare --local rejection | moved with the wrapper: tests/test-claude-wrapper.sh |
| 915 | zsh wrapper keeps native-model conflict detection | moved with the wrapper: tests/test-claude-wrapper.sh |
| 916 | zsh wrapper reports native-model conflict | moved with the wrapper: tests/test-claude-wrapper.sh |
| 919 | zsh wrapper keeps foreign-model conflict detection | moved with the wrapper: tests/test-claude-wrapper.sh |
| 920 | zsh wrapper reports foreign-model conflict | moved with the wrapper: tests/test-claude-wrapper.sh |
| 931 | zsh wrapper accepts --astra | moved with the wrapper: tests/test-claude-wrapper.sh (generalized from --astra to a loop over every `names` row) |
| 932 | --astra hands the row name straight to the helper | moved with the wrapper: tests/test-claude-wrapper.sh (generalized from --astra to a loop over every `names` row) |
| 933 | the selector is consumed, never leaked into Claude argv | moved with the wrapper: tests/test-claude-wrapper.sh (generalized from --astra to a loop over every `names` row) |
| 934 | --astra preserves the prompt argv | moved with the wrapper: tests/test-claude-wrapper.sh (generalized from --astra to a loop over every `names` row) |
| 940 | a plain launch still succeeds | moved with the wrapper: tests/test-claude-wrapper.sh |
| 941 | a plain launch never reaches the routing helper | moved with the wrapper: tests/test-claude-wrapper.sh |
| 949 | zsh wrapper accepts --$native_case | moved with the wrapper: tests/test-claude-wrapper.sh (the shorthand is deprecated now and keeps its native meaning) |
| 951 | --$native_case expands to a native --model | moved with the wrapper: tests/test-claude-wrapper.sh (the shorthand is deprecated now and keeps its native meaning) |
| 953 | the shorthand itself never reaches Claude argv | moved with the wrapper: tests/test-claude-wrapper.sh (the shorthand is deprecated now and keeps its native meaning) |
| 954 | --$native_case is native, so it never routes | moved with the wrapper: tests/test-claude-wrapper.sh (the shorthand is deprecated now and keeps its native meaning) |
| 958 | a native shorthand conflicts with a foreign flag | moved with the wrapper: tests/test-claude-wrapper.sh (the shorthand is deprecated now and keeps its native meaning) |
| 961 | the conflict names the shorthand, not --model | moved with the wrapper: tests/test-claude-wrapper.sh (the shorthand is deprecated now and keeps its native meaning) |
| 962 | a shorthand conflict never blames a bare --model | moved with the wrapper: tests/test-claude-wrapper.sh (the shorthand is deprecated now and keeps its native meaning) |
| 965 | a bare --model still conflicts with a foreign flag | moved with the wrapper: tests/test-claude-wrapper.sh |
| 966 | a bare --model is still named as itself | moved with the wrapper: tests/test-claude-wrapper.sh |
| 969 | a native shorthand conflicts with an explicit --model | moved with the wrapper: tests/test-claude-wrapper.sh (the shorthand is deprecated now and keeps its native meaning) |
| 970 | the shorthand/--model conflict is reported | moved with the wrapper: tests/test-claude-wrapper.sh (the shorthand is deprecated now and keeps its native meaning) |
| 973 | the conflict is caught in either order | moved with the wrapper: tests/test-claude-wrapper.sh |
| 976 | two different native shorthands conflict | moved with the wrapper: tests/test-claude-wrapper.sh (the shorthand is deprecated now and keeps its native meaning) |
| 977 | the native/native conflict is reported | moved with the wrapper: tests/test-claude-wrapper.sh (the shorthand is deprecated now and keeps its native meaning) |
| 980 | repeating the same native shorthand is not a conflict | moved with the wrapper: tests/test-claude-wrapper.sh (the shorthand is deprecated now and keeps its native meaning) |
| 981 | a repeated shorthand is only expanded once | moved with the wrapper: tests/test-claude-wrapper.sh (the shorthand is deprecated now and keeps its native meaning) |
| 984 | a literal --opus after bare -- is passthrough | moved with the wrapper: tests/test-claude-wrapper.sh (the shorthand is deprecated now and keeps its native meaning) |
| 985 | passthrough --opus reaches Claude argv | moved with the wrapper: tests/test-claude-wrapper.sh (the shorthand is deprecated now and keeps its native meaning) |
| 997 | zsh wrapper script path succeeds | moved with the wrapper: tests/test-claude-wrapper.sh |
| 999 | zsh wrapper pins the production system script path | moved with the wrapper: tests/test-claude-wrapper.sh |
| 1001 | zsh wrapper pins the production system script path | moved with the wrapper: tests/test-claude-wrapper.sh |
| 1003 | isolated resume test uses its deterministic script fake | moved with the wrapper: tests/test-claude-wrapper.sh |
| 1005 | zsh wrapper never executes PATH script | moved with the wrapper: tests/test-claude-wrapper.sh |
| 1007 | zsh wrapper never executes PATH script | moved with the wrapper: tests/test-claude-wrapper.sh |
| 1009 | resume history preserves yolo, local route, and model | moved with the wrapper: tests/test-claude-wrapper.sh |
| 1033 | $zsh_function_rel exists | stays in dotfiles: .zshrc wiring / listening.zsh |
| 1035 | .zshrc sources $zsh_function_rel | stays in dotfiles: .zshrc wiring / listening.zsh |
| 1037 | .zshrc sources $zsh_function_rel | stays in dotfiles: .zshrc wiring / listening.zsh |
| 1043 | .zshrc no longer defines $zsh_function_name() itself | stays in dotfiles: .zshrc wiring / listening.zsh |
| 1045 | .zshrc no longer defines $zsh_function_name() itself | stays in dotfiles: .zshrc wiring / listening.zsh |
| 1056 | the function files load in a bare zsh | moved with the wrapper: tests/test-claude-wrapper.sh (claude.zsh only) |
| 1057 | listening.zsh defines listening | stays in dotfiles: .zshrc wiring / listening.zsh |
| 1058 | claude.zsh defines claude | moved with the wrapper: tests/test-claude-wrapper.sh (claude.zsh only) |
| 1059 | sourcing the function files stays silent | moved with the wrapper: tests/test-claude-wrapper.sh (claude.zsh only) |
| 1065 | listening rejects more than one argument | stays in dotfiles: .zshrc wiring / listening.zsh |
| 1066 | listening explains its usage | stays in dotfiles: .zshrc wiring / listening.zsh |
| 1111 | discovery over the live catalog succeeds | ported verbatim |
| 1112 | the live catalog selects grok-4.6, its newest candidate, with no note | ported verbatim |
| 1113 | no 4.20 variant is ever selected | ported verbatim |
| 1114 | reasoning and non-reasoning variants stay out of the selection | ported verbatim |
| 1115 | multi-agent variants stay out of the selection | ported verbatim |
| 1116 | a superseded major version is never selected | ported verbatim |
| 1126 | exec over the live catalog succeeds | ported verbatim |
| 1127 | the live ladder puts the newest model on the primary | ported verbatim |
| 1128 | the live ladder puts the newest model on the opus tier | ported verbatim |
| 1129 | the live ladder puts the predecessor on the sonnet tier | ported verbatim |
| 1130 | the haiku tier stays on composer | ported verbatim |
| 1140 | exec with a single canonical model succeeds | ported verbatim |
| 1141 | a lone canonical model is the primary | ported verbatim |
| 1142 | the sonnet tier mirrors the primary when nothing older exists | ported verbatim |
| 1152 | an override sets the primary | ported verbatim |
| 1153 | an override sets the opus tier | ported verbatim |
| 1154 | an override collapses the sonnet tier onto the same model | ported verbatim |
| 1155 | an override still leaves the haiku tier alone | ported verbatim |
| 1165 | a future 4.x is selected unedited, with candidates and the assumed window named | ported verbatim |
| 1167 | a selection note keeps the row at four columns | ported verbatim |
| 1174 | exec with a future release succeeds | ported verbatim |
| 1175 | exec exports exactly the model list reported for the same catalog | ported verbatim |
| 1176 | the subagent model follows the selection | ported verbatim |
| 1177 | the opus tier follows the selection | ported verbatim |
| 1178 | the sonnet tier takes the rung below the new primary | ported verbatim |
| 1179 | a tier pointed elsewhere never follows the selection | ported verbatim |
| 1180 | a future release is given its predecessor's window | ported verbatim |
| 1181 | the selection note never leaks into the target argv | ported verbatim |
| 1182 | exec names the automatic selection on stderr | ported verbatim |
| 1183 | exec names the assumption on stderr, every run | ported verbatim |
| 1184 | the selection note carries no secret | ported verbatim |
| 1193 | 5.0 outranks every 4.x | ported verbatim |
| 1194 | 4.20 outranks 4.9 by component, not by decimal value | ported verbatim |
| 1201 | 4.20 is the newest of 4.6, 4.9 and 4.20 | ported verbatim |
| 1202 | candidates are listed newest first | ported verbatim |
| 1215 | bare majors, other majors, patch ids, variants and malformed ids are never selected | ported verbatim |
| 1216 | and none of them is reported as a candidate | ported verbatim |
| 1226 | an overlong version component does not abort the listing | ported verbatim |
| 1227 | an overlong version component is not a candidate | ported verbatim |
| 1235 | a zero-padded minor does not abort the listing | ported verbatim |
| 1236 | a zero-padded minor compares as a decimal number | ported verbatim |
| 1255 | two unknown releases: the newest is selected | ported verbatim |
| 1256 | an assumption never chains from another assumption | ported verbatim |
| 1257 | a rung with the same assumed window holds the ceiling | ported verbatim |
| 1266 | a smaller catalog limit is respected, not overridden by the assumption | ported verbatim |
| 1267 | an explicit limit is not reported as an assumption | ported verbatim |
| 1268 | a larger rung still holds the smaller ceiling | ported verbatim |
| 1277 | the first release of a new major is selected | ported verbatim |
| 1278 | and gets at least the window of the newest verified 4.x | ported verbatim |
| 1279 | named as an assumption across the major boundary too | ported verbatim |
| 1280 | the verified 4.x rung holds the assumed ceiling | ported verbatim |
| 1290 | a release below every verified one has no predecessor to assume from | ported verbatim |
| 1298 | a variant never inherits a canonical release's window | ported verbatim |
| 1306 | grok-4.7 is selected from the catalog | ported verbatim |
| 1307 | with a documented window, not an assumed one | ported verbatim |
| 1318 | a release with catalog metadata is selected | ported verbatim |
| 1319 | catalog metadata supplies the ceiling | ported verbatim |
| 1320 | a rung that holds the announced ceiling is kept | ported verbatim |
| 1321 | a known window is not called unknown | ported verbatim |
| 1322 | an advertised ceiling is named as advertised | ported verbatim |
| 1333 | context_length $float_ctx does not fail the probe | ported verbatim |
| 1334 | an integral $float_ctx is read as 300000, never inflated to the cap | ported verbatim |
| 1335 | context_length $float_ctx never reaches a shell comparison raw | ported verbatim |
| 1344 | an advertised window is clamped to the largest measured one | ported verbatim |
| 1355 | a measured window outranks catalog metadata | ported verbatim |
| 1365 | the primary's window is announced | ported verbatim |
| 1366 | a rung with a smaller window is skipped rather than overflowed | ported verbatim |
| 1379 | context_length $bad_ctx does not fail the probe | ported verbatim |
| 1380 | context_length $bad_ctx leaves the window unknown | ported verbatim |
| 1392 | a separator-bearing id does not displace the real candidate | ported verbatim |
| 1393 | a separator-bearing id cannot forge another id's window | ported verbatim |
| 1401 | a variant's advertised window is never believed | ported verbatim |
| 1409 | an agent without discovery never reads catalog metadata | retargeted: sol pinned to the unmeasured gpt-5.5 (was kimi-k2.7-code) |
| 1420 | a valid catalog below the last-known model selects its newest candidate | ported verbatim |
| 1428 | exec follows a catalog below the last-known model | ported verbatim |
| 1429 | exec exports what the catalog offers, not the stale last-known model | ported verbatim |
| 1430 | the rung below follows downwards too | ported verbatim |
| 1431 | a measured older release keeps its measured window | ported verbatim |
| 1441 | no eligible candidate: unavailable, nothing substituted, fallback labelled | ported verbatim |
| 1449 | exec refuses when the catalog offers no candidate | ported verbatim |
| 1450 | nothing is exec'd on a last-known model the route does not offer | ported verbatim |
| 1451 | the refusal names the fallback for what it is | ported verbatim |
| 1460 | an unavailable catalog labels the last-known model | ported verbatim |
| 1461 | a row without discovery carries no fallback label | amended: terra (primary outside the pattern); sol is labelled |
| 1462 | the label is not sprayed over rows that never discover | amended: asserted on terra |
| 1469 | an unparsable catalog is stale, not empty | ported verbatim |
| 1476 | exec never runs on a stale catalog | ported verbatim |
| 1477 | no model is exported without a catalog on the remote route | ported verbatim |
| 1486 | a missing haiku tier keeps the row unavailable after discovery | ported verbatim |
| 1496 | a pin the catalog lacks is reported missing, never swapped for the latest | ported verbatim |
| 1506 | a session recorded on grok-4.6 resumes on grok-4.6 while 4.7 is offered | ported verbatim |
| 1507 | and keeps the ladder it was started with | ported verbatim |
| 1508 | and its measured window | ported verbatim |
| 1516 | a session recorded on an auto-selected release resumes on that exact release | ported verbatim |
| 1520 | a restored non-table release collapses the sonnet rung, as every override does | ported verbatim |
| 1521 | and leaves the haiku rung alone | ported verbatim |
| 1522 | with the same assumed ceiling a fresh start gets | ported verbatim |
| 1523 | and the assumption is named on a resume too | ported verbatim |
| 1527 | resolve-model routes a future release to grok | ported verbatim |
| 1529 | resolve-model normalises a future build id | ported verbatim |
| 1545 | the local route lists the last-known model and says so | ported verbatim |
| 1546 | the local route fetches no catalog | ported verbatim |
| 1547 | the native grok CLI is never consulted locally | ported verbatim |
| 1561 | a native CLI that lists a newer model does not move the remote route | ported verbatim |
| 1562 | the native grok CLI is never consulted remotely | ported verbatim |
| 1563 | discovery still costs exactly one request | ported verbatim |
| 1572 | an override wins over the catalog and says so | ported verbatim |
| 1582 | an override to a variant model still execs | ported verbatim |
| 1583 | an override reaches the environment verbatim | ported verbatim |
| 1584 | an unverified override gets the conservative ceiling | ported verbatim |
| 1585 | the unknown ceiling is stated on stderr | ported verbatim |
| 1594 | a malformed override is reported | ported verbatim |
| 1595 | a malformed override leaves the pin in place | ported verbatim |
| 1604 | local exec with an override succeeds | ported verbatim |
| 1605 | the local route honours an explicit override | ported verbatim |
| 1606 | a verified override keeps its real ceiling on the local route | ported verbatim |
| 1613 | the local route lists the deterministic pinned model | ported verbatim |
| 1624 | a tier override execs | retargeted: sol pinned to its terra rung (was kimi-k3-256k) |
| 1625 | the tier override reaches the environment | retargeted: sol pinned to its terra rung (was kimi-k3-256k) |
| 1626 | a verified tier keeps its own real ceiling | retargeted: gpt-5.6-terra at 372000 (was kimi-k3-256k at 262144) |
| 1627 | a model the table declares is never called unverified | ported verbatim |
| 1637 | pinning the primary stays quiet | retargeted: sol pinned to gpt-6-sol (was kimi-k3) |
| 1650 | pinning the astra primary execs | ported verbatim |
| 1651 | the resumed primary is the pinned one | ported verbatim |
| 1652 | pinning the primary leaves every rung on the table value | ported verbatim |
| 1653 | pinning the primary keeps the row ceiling | ported verbatim |
| 1663 | an override to another model still wins | ported verbatim |
| 1664 | the tracking rung collapses onto a real override | amended: the Terra rung is another class and stays |
| 1665 | a rung equal to the replaced primary follows the override | ported verbatim |
| 1668 | a rung pointed elsewhere is never rewritten | ported verbatim |
| 1669 | the override looks its own window up | ported verbatim |
| 1681 | a smaller tier never inherits the row ceiling | ported verbatim |
| 1692 | gpt-5.5 gets the conservative ceiling | ported verbatim |
| 1693 | and its unknown ceiling is stated | ported verbatim |
| 1694 | and nothing is assumed from a gpt-5.6 predecessor | ported verbatim |
| 1704 | a pinned gpt-6-luna keeps its floor-tested budget | ported verbatim |
| 1705 | and its budget is not reported unknown | ported verbatim |
| 1716 | an explicit astra override still selects astra | ported verbatim |
| 1717 | and leaves the smaller Luna rung reachable | ported verbatim |
| 1718 | so its ceiling is capped at the row's, not astra's 900000 | ported verbatim |
| 1719 | and the cap is stated | ported verbatim |
| 1726 | resolve-model resolves a primary | ported verbatim |
| 1727 | a shared-tier agent is named by its primary | ported verbatim |
| 1731 | resolve-model resolves a tier model | retargeted: grok-composer-2.5-fast, a rung that is no row's primary (was kimi-k3-256k) |
| 1738 | resolve-model accepts the astra primary | ported verbatim |
| 1739 | resolve-model maps the astra primary to its row | ported verbatim |
| 1741 | the shared haiku rung resolves to luna's row | ported verbatim |
| 1749 | resolve-model keeps ${retained#*:} resumable | ported verbatim |
| 1750 | ${retained#*:} resolves to its former row, unrenamed | ported verbatim |
| 1759 | resolve-model refuses $gone rather than remapping it | amended: gpt-7-sol and a variant replace gpt-6-terra/gpt-6.1-sol, which now resolve |
| 1783 | a non-primary rung shared by same-route rows resolves | ported; the shared-tier table is a user `models.tsv` instead of a rewritten copy of the script |
| 1784 | to the first claimant, keeping the tier id | ported; the shared-tier table is a user `models.tsv` instead of a rewritten copy of the script |
| 1786 | a rung claimed by rows on different routes is refused | ported; the shared-tier table is a user `models.tsv` instead of a rewritten copy of the script |
| 1787 | and the refusal says why | ported; the shared-tier table is a user `models.tsv` instead of a rewritten copy of the script |
| 1804 | a retained id naming a removed row is refused | ported; the retained list is policy in the binary, so a user `models.tsv` drops the row instead of a rewritten copy of the script |
| 1808 | a stale retained id is not handed to a single-owner family | ported; the retained list is policy in the binary, so a user `models.tsv` drops the row instead of a rewritten copy of the script |
| 1809 | and the refusal names the missing row | ported; the retained list is policy in the binary, so a user `models.tsv` drops the row instead of a rewritten copy of the script |
| 1811 | while a retained id with a live row still resolves | ported; the retained list is policy in the binary, so a user `models.tsv` drops the row instead of a rewritten copy of the script |
| 1815 | an xAI build id normalises to the proxy alias | ported verbatim |
| 1819 | an unknown id routes when one agent claims the prefix | ported verbatim |
| 1823 | an unknown gpt id is refused rather than guessed | ported verbatim |
| 1824 | the refusal says why | ported verbatim |
| 1828 | a native model has no agent profile | ported verbatim |

# Quota suite: `scripts/test-cliproxy-quota.sh` → Go tests

Every assertion site of dotfiles' quota suite and where it lives now. Source:
dotfiles `cabd354` (blob `cba03da`, last changed in `cd28767`). The suite ran
the bash helpers (`cliproxy-quota-source.sh`, `{codex,grok,kimi}-quota.sh`)
against a PATH-faked curl; the Go port is `cc-harness-agents statusline` and
its detached `--refresh`, tested with `httptest` servers in
`internal/agents/statusline_test.go` (`TestStatusline*`, `TestQuota*`,
`TestParse*Usage`) and the production binary in `tests/contract_test.go`
(`TestStatuslineDetachesItsRefresh`). Offline throughout.

| Disposition | Sites |
|---|---|
| ported | 44 |
| ported, amended (noted per row) | 10 |
| covered by an existing test of shared code | 5 |
| replaced by an equivalent behavioural check | 8 |
| retired (curl/bash-specific, justified per row) | 11 |
| not ported, pending a kimi row | 5 |
| **total** | **83** |

**What changed in shape.** The cache moved to
`${XDG_CACHE_HOME:-~/.cache}/cc-router/quota/<cred>-<route>.json` and is one
format for both routes (`quota` plus `source_epoch`). The usage URL is
configuration (`CC_ROUTER_USAGE_URL`, default the gateway) instead of a
constant. The provider is the table row's `cred`, not a helper per model glob.
The lock is an `flock`, released by the kernel when its holder exits, so the
stale-lock recovery (mkdir lock, owner token, recovery mutex, 120 s age) has
nothing left to do. A rejected credential (`401`/`403`) or an unserved
provider (`404`) backs off 30 minutes instead of 60 s: CLIProxyAPI bans an
address after five failed authentications in 30 minutes. Envelope and account
fields the aggregation does not read are ignored rather than refused (the
companion may grow a field without blanking the bars); the consumed ones —
provider, status, `fetched_at`, `rate_limits`, the two windows — stay strict.
A manual `--refresh` exits `1` with a diagnostic; the render path is the one
that always exits `0`.

| Line | Assertion | Disposition |
|---|---|---|
| 329 | fresh remote cache exits successfully | ported (`TestStatuslineFreshCacheIsShownWithoutRefresh`) |
| 330 | fresh remote cache is printed | ported; text segment and `--json` |
| 331 | fresh remote cache does not invoke curl | ported: no refresh is spawned |
| 352 | GNU stat fallback recognizes a fresh cache | retired: no `stat` binary, the mtime comes from `os.Lstat` |
| 353 | GNU stat fallback avoids an unnecessary refresh | retired, as 352 |
| 361 | remote route ignores a fresh local cache | ported (`TestStatuslineHidesWhatItCannotTrust`, "other route") |
| 364 | remote route writes a distinct companion cache | ported (`TestQuotaRemoteRefresh`: `<cred>-remote.json`) |
| 373 | stale remote cache is returned before refresh | ported (`TestStatuslineStaleCacheIsShownAndRefreshed`) |
| 376 | stale remote cache starts one detached refresh | ported: exactly one spawn with `statusline --refresh <route> <cred>` |
| 377 | detached refresh atomically replaces the cache | ported (`TestQuotaRemoteRefresh`; temp file + rename in `writeAtomic`) |
| 387 | cache older than 30 minutes is not printed | ported ("source too old") |
| 388 | expired cache still starts a detached refresh | ported |
| 398 | orphan cache metadata cannot extend an expired published snapshot | amended: there is no `.source-time` sidecar to orphan; an orphan temp file is ignored (`TestStatuslineIgnoresAnOrphanTempFile`) |
| 399 | crash-state test remains inside failure backoff | ported |
| 400 | orphan temp cache never replaces the published quota | ported |
| 408 | `$helper` remote refresh exits successfully | ported for codex, xai and a kimi test row (`TestQuotaRemoteRefresh`) |
| 409 | `$helper` remote refresh invokes curl once | ported: one request |
| 410 | `$helper` uses its fixed companion URL | amended: `<CC_ROUTER_USAGE_URL>/usage/v1/<cred>`; the default is the gateway (`TestQuotaUsageURLDefaultsToTheGateway`) |
| 411 | ignores user curl configuration | retired: there is no curl |
| 412 | uses an explicit GET request | retired: `http.MethodGet` in code, no flag to assert |
| 413 | caps the response body | replaced: an oversized body fails the refresh ("oversize") |
| 414 | uses the 1 MiB limit | replaced: the oversize diagnostic names 1048576 bytes |
| 415 | disables redirects | replaced: a `302` fails the refresh ("redirect") |
| 416 | never follows redirects | replaced, as 415 |
| 417 | never disables TLS verification | replaced: an untrusted CA fails the refresh ("TLS") |
| 418 | restricts curl to HTTPS | replaced: an `http://` usage URL is refused before any request (`TestQuotaNeverSendsAKeylessRequest`) |
| 419 | reads headers from stdin | retired: headers are set on the request in memory; no subprocess sees them |
| 420 | sends bearer auth on stdin | amended: sent as the `Authorization` header (`TestQuotaRemoteRefresh`) |
| 421 | sends Access ID on stdin | amended, as 420 (`CF-Access-Client-Id`) |
| 422 | sends Access secret on stdin | amended, as 420 (`CF-Access-Client-Secret`) |
| 423 | keeps remote secrets out of argv and output | ported: cache, stdout and stderr (`assertSecretSafe`) |
| 424 | preserves NO_PROXY | covered: the shared client's proxy precedence (`TestProbeProxy`) |
| 425 | preserves no_proxy | covered, as 424 |
| 426 | removes the API key from curl environment | retired: no curl subprocess; the detached refresh is this binary and needs the key |
| 427 | removes the Access ID from curl environment | retired, as 426 |
| 428 | removes the Access secret from curl environment | retired, as 426 |
| 434 | remote refresh succeeds with inherited shell tracing | retired: no shell, nothing to trace |
| 435 | remote refresh disables tracing before copying secrets | retired, as 434 |
| 442 | `$label` failure is non-fatal to the statusline helper | amended: the render always exits 0; a manual `--refresh` exits 1 with the diagnostic (`TestQuotaRemoteFailuresAreSafe`) |
| 443 | `$label` failure does not write a cache | ported (network, TLS, redirect, oversize, 401/403/404/502, JSON, schema, wrong provider) |
| 444 | `$label` failure writes a backoff marker | amended: the marker holds the retry time — 60 s, 30 min after 401/403/404 |
| 445 | `$label` failure does not leak secrets | ported |
| 456 | unsafe profile syntax is rejected before curl | covered: the shared profile parser (`TestLegacyProfile`) |
| 457 | profile data is never executed | covered, as 456: the file is parsed as data, never sourced |
| 458 | profile parser errors do not leak secrets | ported: the "bad profile" case names `CLIPROXY_PROFILE` only |
| 465 | explicit profile override bypasses the profile file | covered: `CLIPROXY_PROFILE` precedence (`TestConfigPrecedence`); every quota test runs on it with no file |
| 466 | explicit profile override resolves indirect credentials | ported: `CLIPROXY_API_KEY_TEST` et al. in every remote test |
| 486 | `$secret_case` credential is rejected before curl | ported, empty and control-character key plus an empty Access secret (`TestQuotaNeverSendsAKeylessRequest`) |
| 487 | `$secret_case` credential does not create a cache | ported |
| 488 | `$secret_case` credential rejection does not leak secrets | ported; the diagnostic names the variable |
| 500 | aggregation selects the highest valid account per window | ported (`TestParseRemoteUsage`) |
| 505 | missing windows remain absent from statusline JSON | ported |
| 511 | companion data older than 30 minutes is not cached | ported ("old data", on codex instead of kimi) |
| 512 | old companion data enters failure backoff | ported |
| 518 | far-future companion data is not cached | ported ("future data") |
| 519 | far-future companion data enters failure backoff | ported |
| 526 | live refresh lock prevents a duplicate request | ported (`TestQuotaRefreshLock`) |
| 534 | old lock with a live owner is not stolen | replaced: a held `flock` is never taken, whatever its age |
| 541 | stale refresh lock is recovered | amended: the lock file a dead holder leaves is no obstacle |
| 542 | recovered lock permits a cache write | ported |
| 568 | two parallel stale recoverers perform exactly one fetch | ported |
| 569 | parallel stale recovery publishes exactly one cache snapshot | ported |
| 571 | parallel stale recovery cleans both lock directories | retired: the lock file persists by design; there are no lock directories |
| 580 | initial failed refresh invokes curl | ported (`TestQuotaSuccessClearsTheFailureMarker`) |
| 585 | fresh failure marker suppresses repaint refreshes | ported (`TestStatuslineFailureMarkerBacksOff`, with expiry and a capped retry time) |
| 587 | successful refresh clears the failure marker | ported |
| 588 | successful refresh after backoff writes the cache | ported |
| 599 | remote failure backoff does not block local refresh | ported (`TestStatuslineIgnoresAnOrphanTempFile`, last step) |
| 600 | local refresh uses its independent cache namespace | ported (`TestQuotaLocalCodex`: `<cred>-local.json`, no remote cache) |
| 609 | local Codex retains native fallback and parser | ported (`TestQuotaLocalCodex`) |
| 610 | local Codex uses the native endpoint | ported (`TestLocalUsageEndpoints`) |
| 611 | local Codex never uses the remote endpoint | amended: the test's gateway URL is unreachable, so only the local source can answer |
| 620 | local Grok retains native fallback and parser | ported (`TestQuotaLocalGrok`) |
| 621 | local Grok uses the native endpoint | ported (`TestLocalUsageEndpoints`) |
| 622 | local Grok never uses the remote endpoint | amended, as 611 |
| 630 | local Kimi retains CLIProxy auth and both parsers | not ported, pending a kimi row: `GET https://api.kimi.com/coding/v1/usages` with the newest non-disabled `kimi-*.json` `access_token`; the first `limits[]` entry whose `window` is `TIME_UNIT_MINUTE`/`300` gives `five_hour` from its `detail`, `usage` gives `seven_day`; each is `floor(used*100/limit)` clamped to 0–100 from string counts, only for a positive limit, `resetTime` ISO → epoch; no window at all is a failure |
| 631 | local Kimi uses the native endpoint | not ported, pending a kimi row |
| 632 | local Kimi never uses the remote endpoint | not ported, pending a kimi row |
| 638 | local Kimi does not add a native CLI fallback | not ported, pending a kimi row: its `usageSource` gets no `native` login |
| 639 | native-only Kimi credentials do not create a cache | not ported, pending a kimi row |
| 648 | empty remote cache returns no synchronous output | ported ("none": the marker alone) |
| 650 | statusline invocation returns before sleeping curl | replaced: `TestSpawnDetachedDoesNotWait` and the production render in `TestStatuslineDetachesItsRefresh` |
| 656 | sleeping curl still runs only once in the background | ported: the production render's detached refresh runs and leaves its marker (`TestStatuslineDetachesItsRefresh`) |

A kimi row's remote quota needs no code (`TestQuotaRemoteRefresh` runs a kimi
test row); its local quota is one `localUsage` entry plus the parser specified
in row 630.

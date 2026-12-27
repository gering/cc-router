> Archived 2026-12-27 · PR #24 (merged @ 9f43ad3) · task/claude-model-discovery

# Discover the newest Claude 5.x model per family

## Goal
Ordered by Oskar (CTO) with Robert's go, 2026-12-23. The `opus` row is pinned to
fixed minors (`claude-opus-5-5`, `claude-fable-5-1`, `claude-sonnet-5-5`,
`claude-haiku-5-5`), so every Anthropic minor needs a table edit. Claude joins the
automatic discovery xai and codex already have: each rung takes the newest
`claude-(opus|sonnet|haiku|fable)-5-<minor>` the route's catalog offers.

## Requirements
- [ ] `internal/agents/selection.go`: a `claude` entry in `discovery`, keyed by the
      row's `cred`. The pattern is an allow-list for major 5 with canonical ids only;
      a new major stays a deliberate edit, as for the other families.
- [ ] Each family (fable, opus, sonnet, haiku) resolves on its own to its newest
      offered member; minors may differ across rungs.
- [ ] Window: 1000000 for major 5 through `majorContext`, the codex mechanism: a new
      minor inherits it, the note says so, smaller catalog metadata wins.
- [ ] Fallback: with no catalog, an unavailable one, or one without a candidate, the
      `share/models.tsv` ids stand, with the existing "last-known" notes.
- [ ] `verifiedContext` and `share/models.tsv` move to the current models (opus 5.6;
      the others as the live catalog shows). Add an id only if the route serves it.
      `verifiedContext` means measured or provider-documented: check the window in the
      provider docs, do not assume it. Superseded entries stay so resume pins keep
      their window. Update the comments in both files that describe the claude row.
- [ ] Docs that describe discovery or the claude row (README, `docs/`) match.

## Known trap
The release parser reads one dotted segment: `splitRelease("claude-opus-5-5")` gives
version `5`, tail `-5`, so `class` is `claude-opus-*-5` and 5-5 and 5-6 land in
different classes; `versionNewer` sees them as equal. A pattern alone therefore
changes nothing. Teach the parser Claude's dashed minor in one place, without
changing the results for grok, gpt and kimi ids. Watch:
- a bare `claude-opus-5` is the `.0` release, in the same class as `claude-opus-5-5`;
- dated snapshots (`claude-haiku-5-5-20261001`, `claude-opus-5-20260101`) must never
  read as a minor or win a selection;
- 5-10 is newer than 5-9.

Also check the callers in `table.go` (`resolve-model`, `discovered`). Contract tests
pin that an Anthropic id is never inferred onto the opus agent (`resolve-model
claude-opus-5-5` exits 1; only a session record or an explicit `--proxy` routes it).
That must hold for newly discovered ids too, while an explicit
`--proxy claude-opus-5-7` keeps routing to the opus row.

## Tests
- [ ] opus-5-6 beats opus-5-5; opus-5-7 wins with no code change; 5-10 beats 5-9;
      the same for the other three families.
- [ ] Fallback to `models.tsv`: no catalog, stale catalog, catalog without candidate.
- [ ] Dated ids, a 6.x major and foreign variants are not selected.
- [ ] Pins (`CC_HARNESS_MODEL_OPUS`) and recorded resume models still beat discovery.
- [ ] Class/version cases for all families; existing grok/codex expectations unchanged.
- [ ] Contract suite in `tests/` updated where the opus row changes, with
      `tests/migration-coverage.md`.

## Constraints
- No changes under `.github/workflows` (Oskar owns them).
- Do not merge. Report the PR as ready to merge once CI is green and it is reviewed.
- PR body: `Closes #<n>` if the PR fully implements an issue, `Refs #<n>` if partly.
  No issue exists for this task at kickoff, so name none unless one appears.
- Tests stay offline. Never send keyless or bad-key requests to the gateway: it bans
  the IP for 30 minutes after 5 failed auths. The built binary's `list` with the
  configured environment is the live check for the catalog; keys never go into output.
- `make check` is the gate. staticcheck, shellcheck and shfmt are not on dev-1's PATH;
  if they cannot be had, say which parts only CI ran.

## Acceptance
- `cc-harness-agents list` against the live gateway shows the newest served Opus 5.x
  for `cc-harness:opus`, and the listing stays four TSV columns.
- CI green, PR open against `gering/cc-router`, reviewed, not merged.

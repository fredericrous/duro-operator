---
status: done
branch: prog/follow-ups/f445-duro-operator-live-checkout-gitignore-behind
repos: [duro-operator]
adrs: []
ticket: decisions:follow-ups/f445-duro-operator-live-checkout-gitignore-behind
plan-id: p-01MB5E1JAK10R4GJ16XRNQ3HMK
---
# Ignore cover.filtered.out

## Review panel
👉 **Decide:** none — approve if the ignore line belongs on main.
📍 duro-operator · 2 phases · 1 merge candidate · 280 words · next: Phase 1. Panel: backend (sonnet-5-6), codex.
**Verdicts:** 1 approve; codex approve-with-changes, 2 carried; words 241 → 280 (×1.16).
**Changed by review:** Phase 2 fetches, checks the branch and records the diff before the restore.

## Picture
```
make test-coverage-meaningful
  -> cover.out            ignored
  -> cover.filtered.out   untracked today, ignored after
```
The target writes two files; this plan ignores the second.

## Goal
The live checkout of duro-operator holds one uncommitted line, `cover.filtered.out` in `.gitignore`, and is 32 commits behind origin/main. The line is meant for main: the Makefile's `test-coverage-meaningful` target writes that file (added by `0b634d7`, 2026-04-19), and authelia-oidc-operator and ddns-updater-operator already ignore it. Land it, then bring the live checkout to origin/main.

## Non-goals
The wider ignore list the sibling operators carry (`*.out`, `coverage.html`, editor files).

## Code review
- duro-operator: none — no reviewed file type
- decisions: none — only the ticket's Resolution text, no reviewed file type

## Behaviour
After `make test-coverage-meaningful` runs, `git status` no longer lists `cover.filtered.out`.

## Phases
- [x] Phase 1 — add the line `cover.filtered.out` to `.gitignore`, with this plan `docs/plans/2026-12-31-ignore-cover-filtered-out.md`; one pull request, merged on green. Two generated refreshes ride along: `.adr/packs/decisions.pack` (`greentopo add`, the vendored copy was behind) and the greengate block of `AGENTS.md` (`greengate agents-md`).
- After the merge, tracked by the ticket and not by this file (Phase 2) — in the live checkout (its `.gitignore`; the result goes in `docs/programmes/follow-ups/f445-duro-operator-live-checkout-gitignore-behind.md` of decisions), once the merge is on origin/main: run `git fetch origin`, then check that the current branch is `main`, that `git diff HEAD` is still only that one line and that origin/main's `.gitignore` equals the working copy, that the index is empty, that there are no untracked files and that HEAD is an ancestor of origin/main; then record the `git diff HEAD` output verbatim in the ticket's Resolution, and only after that `git restore .gitignore` and `git merge --ff-only origin/main`. Any other difference stops the step.

## Verification
- Phase 1: `git check-ignore -v cover.filtered.out` → exit 1 before, names `.gitignore:3` after. Actual: exit 1 with no output before; `.gitignore:3:cover.filtered.out` and exit 0 after.
- Phase 1, the real target: `make -o test test-coverage-meaningful` on a real `cover.out` → `cover.filtered.out` (7874 bytes) written, `git status --short` empty. The `test` prerequisite itself failed here: the controller suite binds the fixed port 8080, in use on this host (`bind: address already in use`). This change does not touch it.
- Phase 2: `git status -sb` in the live checkout → clean, not behind, HEAD equal to origin/main. Recorded in the ticket's Resolution, since it follows the merge.

## Implementation review
- implementation-review (opus): approve-with-changes; 4 findings, all plan text, fixed here: observed results, Phase 1 ticked, both refreshes named, the restore's extra checks. `deliberate:` the plan closes with this branch, because the live-checkout step has no commit here (66k, 29 s).

## Full reviews (reference)
- backend round 1 (sonnet): approve-with-changes, 20k, 30 s. #1 medium, record the diff before the restore; #2 low, fetch and check the branch first; #3 low, a Code review line for decisions. All accepted and applied.
- backend round 2 (sonnet): approve, 14k, 11 s. All three resolved.
- codex: approve-with-changes. #1 medium, Phase 2 also needs an empty index, no untracked files and HEAD an ancestor of origin/main before the restore, and equal commit ids after; #2 medium, name the pack refresh in the pull request's scope. Both carried into implementation.

<!-- panel: repos=duro-operator adds= reviewers=backend body-sha=971340040c4c -->

---
canonical: decisions:docs/plans/2026-12-13-ci-runs-uncovered-test-steps.md
phases: [3]
ticket: decisions:follow-ups/f184-ci-skips-different-command-steps
canonical-plan-id: p-01M9Q0JGSKQCJ2V4N5BFG3YEV7
status: done
---
Part of [CI runs uncovered test steps](https://github.com/fredericrous/decisions/blob/main/docs/plans/2026-12-13-ci-runs-uncovered-test-steps.md).

This repository's phase drops the `if: ${{ !contains(fromJSON(steps.attest.outputs.gates), '<gate>') }}`
lines greengate's tree-parity check flags: those steps run another command
than the laptop gate, so no attestation covers them.

## Code review

- duro-operator: backend, platform (CI workflow `if:` lines, no code)

## Verification

Observed 2026-12-13 in the worktree, before the push:

- `greengate run tree-parity --all-files`: 4 `!` lines on origin/main (main.yml:77, pr.yml:144, :154, release.yml:63) → 0 after.
- `git diff origin/main -- .github/workflows`: 4 deletions, 0 additions, all `if: ${{ !contains(…, 'pre-push-go-test') }}`.
- `make test-unit`: exit 0. `go test ./... -coverprofile=… -covermode=atomic -race` with an absolute envtest assets path: exit 0, every package ok (controllers 74.6%; a first run with a relative path failed in BeforeSuite, a harness error). `make test-integration`: exit 0.
- `git status --short` after the local runs: empty (a stray `coverage.out` from the first run removed).
- Baseline: last PR Validation run 250 s (unit-test step 87 s, it ran), Main Branch 183 s (Run tests 56 s), last Release 156 s with `Run tests` skipped. Jobs set no `timeout-minutes` on the test job (360-minute default).
- Rebased onto #33 (go 1.26.12) and re-run: `make test-unit`, `-race` with envtest and `make test-integration` (Ginkgo 3 of 3) all exit 0.
- The PR merges after duro-operator#33 (go 1.26.12): govulncheck failed main's go 1.26.11 stdlib.

## Implementation review

- implementation-review (opus): approve-with-changes; Verification recorded here and in the canonical plan, phase ticked in the decisions PR (phase 7); the stale attestation comment is deliberate: the step's cleanup is a Non-goal (57k, 36 s); delta after the rebase: approve-with-changes, this wording fixed (49k, 23 s).
- backend (sonnet): approve-with-changes; the missing `timeout-minutes` and the coverage step's noise on a build failure are deliberate: they predate this change, filed as a follow-up (41k, 16 s); delta: approve-with-changes, same deferrals (33k, 10 s).
- platform (sonnet): approve-with-changes; the hard-coded envtest version, the missing `timeout-minutes` and `make test || true` are deliberate for the same reason (38k, 20 s); delta: approve (37k, 10 s).

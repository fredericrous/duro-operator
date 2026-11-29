---
canonical: decisions:docs/plans/2026-11-29-greenspotter-ci-pins-0-21.md
phases: [1]
status: done
branch: prog/follow-ups/f137-greenspotter-ci-pins-0-21
repos: [duro-operator]
---
# Move the greenspotter CI pin to 0.21.0

Pointer to the canonical plan in the decisions repository (programme
follow-ups, ticket f137). This repository's phase: `GREENSPOTTER` and
`GREENSPOTTER_SHA256` in `.github/workflows/adr.yaml` move to v0.21.0 and its
SHA256SUMS row.

## Code review
- duro-operator: backend, platform (CI workflow pin and checksum, no code)

## Pre-push result
Observed 2026-11-29: the v0.21.0 SHA256SUMS row for the x86_64 linux tarball
equals `2d3c64d7773a321b8dae93094ae4d6e3242ced7a8362c66a9307caf2cb28927e`;
`shasum -a 256 -c` prints OK on the downloaded tarball; it unpacks to
`greenspotter-0.21.0-x86_64-unknown-linux-gnu/`; `greenspotter --version`
prints `greenspotter 0.21.0`; `greenspotter check` 0.21.0 exits 0 in all three
trees. The PR runs' and `main` runs' conclusions are in the ticket Resolution.

## Implementation review
- implementation-review, backend and platform (opus): approve; the findings were the recorded result above and the ticked canonical phase.

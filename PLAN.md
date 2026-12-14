# Plan: 1mb-hq

## Goal

A terminal board that shows what waits on you across your projects and coding agents, and lets you answer it,
reading only files already on your computer. It ships with the methodical skill, whose files it reads.

## Out of scope

- A hosted or web version, accounts, or sending data anywhere.
- Windows, for now.
- Typing into an agent's session: the board brings the session's tab forward and you answer there.

## Facts

Mark each fact V for verified, R for reported or U for unknown, and include its source.

- V: the board builds and its tests pass on macOS with Go 1.26 (`go test ./...`, 2026-12-13).
- V: the release command builds macOS and Linux archives for arm64 and amd64, the same bytes from the same commit
  (`go run ./cmd/release`, two trial runs compared, 2026-12-05).
- V: macOS quarantines a downloaded binary that is not notarized (README, Install).
- V: the first local read of a week of Claude Code and Codex records takes 15 to 20 seconds on a computer with many
  sessions; the projects show before it ends (measured 2026-12-05).
- U: the board is built for Linux but has not been run there yet.

## Steps

Mark gates **(ask)**; use `todo`, `doing`, `done YYYY-MM-DD`, `blocked: reason` or `dropped: D-00N` for status.

| # | Step | Done when | Status |
|---|---|---|---|
| 1 | The repo's own project files | the skill's checker passes on the repo with `--strict` (D-006) | done 2026-12-13 |
| 2 | A review before the first release | a code review and a first run from a clean clone, each finding fixed with a test | done 2026-12-13 |
| 3 | Signed and notarized macOS archives | `go run ./cmd/release -sign` writes archives only when Apple's notary service accepts the binaries, and a downloaded archive runs with no warning (D-007) | done 2026-12-13 |
| 4 | Release v0.1.0 **(ask)** | the tag, and a GitHub release with the archives and `SHA256SUMS` | done 2026-12-13 |

## Risks

- Claude Code's and Codex's files are not public interfaces, so an update to either can change them. A change needs
  a new sample in that reader's tests and a fix (steps after 4, as they come).
- Notarization needs the maintainer's Apple Developer account; without it a release falls back to the quarantine
  note in the README (step 3).

## Questions for the person

- None open.

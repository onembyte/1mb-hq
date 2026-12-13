# Decisions

Number decisions and never edit them away; a changed decision is a new entry that supersedes the old one.

## D-001: The name is 1mb-hq, and the command is hq

- Who and when: the maintainer, 2026-12-04
- What: the repo and the release archives are named 1mb-hq; the command it installs is `hq`.
- Why: a short command for something opened many times a day; the repo name is free on GitHub.
- Rejected: the working name hq-tui, which says how it is built rather than what it is.
- Supersedes: none

## D-002: The board reads this computer's files by default

- Who and when: the maintainer, 2026-12-05
- What: with no settings the board reads the projects under the folder it starts in (or `-roots`) and Claude Code's
  and Codex's own files. A board server is optional, with `-url` or `HQ_URL`.
- Why: it works for anyone on the first run, with nothing to install or host.
- Rejected: requiring a server, which only its first user had.
- Supersedes: none

## D-003: An answer is appended to the project's DECISIONS.md

- Who and when: the maintainer, 2026-12-04
- What: answering a waiting step adds the next numbered decision to that project's `DECISIONS.md`, signed with git's
  `user.name`. It is the board's only write, and it never rewrites the file.
- Why: the agent finds the answer in the project's own files, where the methodical skill tells it to look.
- Rejected: a database or a file of the board's own, which the agent would not read.
- Supersedes: none

## D-004: Dependencies are the standard library and Charm only

- Who and when: the maintainer, 2026-12-04
- What: Go's standard library and Charm's Bubble Tea, Lip Gloss and Bubbles (v2). Anything else asks first.
- Why: a small tree that one person can read and keep current.
- Rejected: a general TUI framework or helper libraries.
- Supersedes: none

## D-005: The board is under MIT; the skill keeps its own licence

- Who and when: the maintainer, 2026-12-05
- What: `LICENSE.md` puts the board under the MIT License. `skill/methodical/` keeps CC BY 4.0 for its text, CC0 1.0
  for its templates and MIT for its scripts. Release archives carry the notices of everything built in.
- Why: the skill came with those terms, chosen so its text and templates can be reused freely.
- Rejected: one licence for the whole repo, which would change the skill's terms.
- Supersedes: none

## D-006: The repo keeps its own project files

- Who and when: the maintainer, 2026-12-13
- What: the repo is an active methodical project, with `project.yaml`, `AGENTS.md`, `PLAN.md`, `DECISIONS.md`,
  `BUILD-LOG.md` and `MEMORY.md` written for contributors. Each person's own agent notes (`CLAUDE.md`) stay
  untracked.
- Why: the repo shows the skill at work on the tool that reads it.
- Rejected: shipping the skill without being a methodical project.
- Supersedes: none

## D-007: The macOS binaries are signed and notarized

- Who and when: the maintainer, 2026-12-13
- What: the release signs the macOS binaries with a Developer ID and sends them to Apple's notary service, and writes
  no archive unless Apple accepts them.
- Why: a downloaded binary then runs without macOS's warning or a quarantine command.
- Rejected: unsigned binaries with instructions to clear the quarantine.
- Supersedes: none

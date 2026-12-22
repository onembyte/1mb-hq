# Agent rules: 1mb-hq

These are the project's own rules, and they come before general habits. People and agents who contribute follow
them alike.

## Start of a run

Read `MEMORY.md`, `PLAN.md` and the last entries of `BUILD-LOG.md`, and check `git status`.
Take the first step not done; ask the maintainer at a gate.

## Tests

Run `go test ./...`; see a test fail before writing the code it covers. The tests need no network: nothing binds a
socket, and HTTP goes through a fake transport.

## How the code is laid out

- `internal/board`: the feed's types and the view data. Pure: no I/O, and the time comes in.
- `internal/local`: reads this computer's projects and agent records, the default source.
- `internal/source`: reads a board server over HTTP; an `http.Client` comes in.
- `internal/methodical`: reads the skill's files (the step table in `PLAN.md`, `project.yaml`, `DECISIONS.md`) and
  writes an answer as the next decision.
- `internal/claudecode`, `internal/codex`, `internal/gitstate`, `internal/budget`: one reader each.
- `internal/terminal`: brings a session's Terminal tab to the front, or opens the claude.ai page of one without a
  terminal; it never types into a session.
- `internal/ui`: presentation, the Bubble Tea model and the Lip Gloss styles.
- `internal/shot`: draws a frame as SVG for the README's pictures.
- `internal/site`: draws the website in `docs/` from `site/`; `go test ./internal/site -update` rebuilds it.
- `cmd/hq` wires them; `cmd/release` and `internal/release` build the release archives.

## Rules

- Dependencies: the Go standard library and Charm's Bubble Tea, Lip Gloss and Bubbles (v2) only. Adding another
  asks the maintainer first.
- The look: lay a view out across the full width first, then fold it for narrow terminals; nothing centred. No icons,
  emoji or symbol glyphs: a word says it. Soft, muted colours, from the violet palette in `internal/ui`. Box-drawing
  borders and bar marks are fine.
- The board reads. It writes one thing, an answer appended to a project's `DECISIONS.md`, and never rewrites that
  file. It moves one thing: a project's old Claude Code sessions, to the Trash, from `d` in that project's details and
  only after the person types the word delete (D-020). It sends nothing anywhere and opens no port.
- A session's prompts and replies reach the screen only in Search and its reader (D-020): read from this computer's
  own files and held in memory, never written to disk, a log, a cache or a crash message, never sent to a board server.
  Tool input and output, thinking and system text never reach the screen.
- Tests of `d` run on a made-up home folder with a fake Trash, never on a real one.
- Nothing of anyone's ships. Fixtures and pictures use invented projects and people. `internal/shipped` fails on a
  home folder other than `someone`'s, a private network address or an e-mail address. A maintainer adds their own
  words with `HQ_PRIVATE_WORDS` (a file of words) and `HQ_PRIVATE_ROOTS` (folders of projects), both kept outside the
  repo.
- After changing a view, redraw the README's pictures: `go test ./internal/ui -run TestScreens -update`.
- `skill/methodical/` is the published copy of the methodical skill; never edit it here. A new release of the skill
  replaces the folder whole, in a commit of its own.
- Your own agent notes (`CLAUDE.md`) are ignored by git: keep them on your disk and import this file from them.

## Needs a yes

- Deleting anything, or moving or renaming data.
- Anything that leaves the machine: a push, a tag, a release, a message or an upload.
- Changing credentials, permissions or version history.
- A new dependency, or a GitHub Actions workflow.
- Signing or notarizing a release, which uses the maintainer's Apple credentials.

## Off limits

- `skill/methodical/`, except a whole new release of the skill.
- Signing identities and notary credentials live in the maintainer's keychain; never read, copy or print them.

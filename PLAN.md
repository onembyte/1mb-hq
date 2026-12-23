# Plan: 1mb-hq

## Goal

A terminal board that shows what waits on you across your projects and coding agents, and lets you answer it,
reading only files already on your computer. It ships with the methodical skill, whose files it reads.

## Out of scope

- A hosted or web version, accounts, or sending data anywhere.
- Windows, for now.
- Typing into an agent's session: the board brings the session's tab forward and you answer there.
- Telemetry of any kind in `hq`, analytics on the website, paid promotion, and posting the same text to several
  communities.
- homebrew/core and awesome-go, until the project meets their bars (stars and age).

## Facts

Mark each fact V for verified, R for reported or U for unknown, and include its source.

- V: the board builds and its tests pass on macOS with Go 1.26 (`go test ./...`, 2026-12-13).
- V: the release command builds macOS and Linux archives for arm64 and amd64, the same bytes from the same commit
  (`go run ./cmd/release`, two trial runs compared, 2026-12-05).
- V: macOS quarantines a downloaded binary that is not notarized (README, Install).
- V: the first local read of a week of Claude Code and Codex records takes 15 to 20 seconds on a computer with many
  sessions; the projects show before it ends (measured 2026-12-05).
- U: the board is built for Linux but has not been run there yet.
- V: pkg.go.dev reads the licence as UNKNOWN and hides the documentation, and GitHub calls it "Other", because
  `LICENSE.md` opens with a note on the repo's two parts before the MIT text (pkg.go.dev and `gh repo view`,
  2026-12-14).
- V: a Homebrew formula cannot be named `1mb-hq`: Homebrew turns the name into the class `1mbHq`, which Ruby
  refuses. A cask's name can start with a digit, and Homebrew 7 casks install on Linux too (Homebrew 7.0.12 source,
  2026-12-14).
- V: homebrew/core has a formula called `hq` that installs its own `bin/hq` (`brew info hq`, 2026-12-14).
- V: GitHub's repository search finds the board by its name only; it is absent for "claude code tui" and
  "claude-code codex dashboard", since the description names neither tool and there are no topics
  (`gh search repos`, 2026-12-14).

## Steps

Mark gates **(ask)**; use `todo`, `doing`, `done YYYY-MM-DD`, `blocked: reason` or `dropped: D-00N` for status.

| # | Step | Done when | Status |
|---|---|---|---|
| 1 | The repo's own project files | the skill's checker passes on the repo with `--strict` (D-006) | done 2026-12-13 |
| 2 | A review before the first release | a code review and a first run from a clean clone, each finding fixed with a test | done 2026-12-13 |
| 3 | Signed and notarized macOS archives | `go run ./cmd/release -sign` writes archives only when Apple's notary service accepts the binaries, and a downloaded archive runs with no warning (D-007) | done 2026-12-13 |
| 4 | Release v0.1.0 **(ask)** | the tag, and a GitHub release with the archives and `SHA256SUMS` | done 2026-12-13 |
| 5 | A baseline of how people find and install the board | the maintainer's private report holds the release checks, the metadata, the search results and the traffic, dated | done 2026-12-14 |
| 6 | The licence reads as MIT | `TestLicences` holds `LICENSE.md` to the MIT text alone and the README to the skill's terms (D-008) | done 2026-12-14 |
| 7 | A README a stranger understands at a glance | the first screen says what the board is, shows it, and gives the install commands and what it reads; a test checks that every flag the README names is one `hq` has | done 2026-12-14 |
| 8 | A tour, a social card and a GIF | `TestScreens` also draws `docs/screens/tour.svg`; `bin/images` draws the 1280x640 card and the GIF from the board's pictures (D-011) | done 2026-12-14 |
| 9 | A Homebrew cask from the release's own sums | `go run ./cmd/release -cask v0.1.0` prints a cask whose sums are the release's; on macOS arm64 a local copy of the tap passes `brew audit`, installs it, runs `hq -version` and uninstalls it, leaving Homebrew's trust list as it was (D-009) | done 2026-12-14 |
| 10 | The website, in `docs/` | `TestSite` checks every page's links, canonical address, sitemap entry and images; screenshots at 1920, 1440 and 390 pixels looked at (D-010) | done 2026-12-14 |
| 11 | The launch kit: the public part in `docs/launch/`, the posts kept privately (D-013) | the directory entries, a Show HN, one Reddit post, a DEV article and short replies, each claim checked against the code or the docs | done 2026-12-14 |
| 12 | Publish the repo and its metadata **(ask)** | `master` pushed; the description and topics set; Pages serves `docs/` at `onembyte.github.io/1mb-hq/` and the homepage points there; pkg.go.dev and GitHub name MIT | done 2026-12-22: Pages gave way to the site's own host (step 16); GitHub and pkg.go.dev name MIT from v0.1.1; the social card uploaded by the maintainer |
| 13 | The cask in the tap **(ask)** | `brew install onembyte/tap/1mb-hq` installs the release on a clean Homebrew and `hq -version` prints it | done 2026-12-14 |
| 14 | Search engines and directories **(ask)** | each submission's address or receipt and each result recorded by the maintainer; Search Console and Bing verified by the maintainer | todo |
| 15 | Launch posts **(ask)** | each post published by the maintainer, its address recorded | todo |
| 16 | The website on its own host, `1mb-hq.francomichetti.com`, on Cloudflare (D-014) | `TestTheSiteHasAHostOfItsOwn`, `robots.txt` and `_headers` tested; every page answers 200 there with the policy header, the tour still moves, and the repo, the cask and the README name the host | done 2026-12-14 |
| 17 | `o` in Sessions opens the selected session in a terminal of its own (D-015) | tests: `o` jumps to the selected session in either mode and says what happened at any width, a late answer for another session never shows, a Codex session is found by the process that holds its thread lock, a Codex session without a terminal says so without asking Claude Code; the bar names `o open`; the pictures redrawn | dropped 2026-12-14: the maintainer meant Projects, step 18 (D-016) |
| 18 | `o` in Projects starts Claude Code or Codex in the project's folder, in a new Terminal window (D-016) | tests: the folder travels from the local reader to the view; `o` asks, `c` starts Claude Code and `x` Codex with that folder, `esc` cancels and other keys wait; a project without a folder says so; a late answer for another project never shows; in the search box `o` is a letter; the folder reaches AppleScript as an argument and the program is one of two fixed names; the bar names `o open`; the pictures redrawn | done 2026-12-14 |
| 19 | `o` in Sessions brings the selected session forward where it runs, beside `o` in Projects (D-017) | step 17's tests back and passing: `o` jumps to the selected session in the list and in its questions at 160 and 80 columns, an error says its sentence, a late answer for another session never shows, a board without a jump or a session does nothing; the bar names `o open` and gives way as step 17 did; Projects' `o` unchanged; the pictures, the site and the guides redrawn | done 2026-12-20 |
| 20 | Release v0.1.1 **(ask)** | `TestTheInstallPathsNameHomebrew`: the README and the install page name the tap's cask; the tag, and a GitHub release with signed and notarized archives and `SHA256SUMS`; the cask and the website name v0.1.1; pkg.go.dev reads the licence as MIT | done 2026-12-22 |
| 21 | `o` on a session that `claude remote-control` runs opens its claude.ai page (D-019) | tests: such a session opens at the address in its own record, whether or not Claude Code lists it; `claude attach` is still used when there is an id; a record of another process or an odd id gives no address; a page that cannot open is named; one real session opened | done 2026-12-22 |
| 22 | Prompt and reply text, read on this computer (D-020) | tests: a reader in `internal/claudecode` gives a transcript's prompts and replies only (no tool input or output, no thinking, no system text), reading a file again only when its size or modified time changed; invented fixtures; nothing written to disk | done 2026-12-22: the fold is `claudecode.TextFold`, the reader `local.Texts` (it reads files, so it lives with the other readers) |
| 23 | Search on `s` (D-020) | tests: a Search view over an in-memory index built in the background; results with title, project, date and a snippet; the text never reaches a feed, a log, a cache on disk or a crash message; the footer names `s search`; time to the first result and memory measured on a real home folder | done 2026-12-22: on the maintainer's computer (150 sessions, 4.8 GB of transcripts, 15.9 MB of prompt and reply text) the first result shows after 0.1 s, the whole first read takes 16.6 s and 14 s of CPU under load, the index holds 23.6 MB, and a query takes 0.2 to 20 ms |
| 24 | The reader (D-020) | tests: Enter on a result opens its conversation, prompts and replies only, paged, dropped when closed | done 2026-12-22: it opens at the message the snippet came from, marks the query's words, and wraps once per width (85 ms for a 2.3 MB conversation, a frame under 1 ms) |
| 25 | `o` resumes from Search and the reader (D-020) | tests with a fake terminal: a running session is brought forward where it runs and never opened twice; otherwise `claude --resume` runs in a new Terminal window in its folder; a missing folder is said | done 2026-12-22: decided at the moment `o` is pressed from Claude Code's own session records, so a running session is brought forward and never opened twice; in Search `o` resumes after up or down, and is a letter of the query otherwise |
| 26 | `d` in a project's details moves its old sessions to the Trash (D-020) | tests on a made-up home folder with a fake Trash: the list (not running, not used for 8 days) with sizes and the total; only the word delete and Enter confirm; running and age checked again then; no path outside Claude Code's projects folder, never `file-history` or the project's folder; no flag; the footer names `d` there | done 2026-12-22: only Claude Code session transcripts (an id in its form) and their folders of the same name are listed, every path checked inside its projects folder after links; each session goes to the Trash in its own `trash` call, so one failure leaves the rest; the bar names only the keys that act in each state |
| 27 | The README, the website and the launch kit say what Search shows and what `d` does (D-020) **(ask)** | `TestSite` and the README tests pass; the privacy page's "This website" names the host that serves it since step 16, not GitHub Pages; the README says `/` finds projects (the key's word is find since step 23, so the bar never names search twice); the personal-data check passes; pushed and released only on the maintainer's yes | todo; the maintainer holds every push until Search and `d` work on their computer (2026-12-22) |
| 28 | `hq update` gets the newest version (D-021) | tests: each install runs its own tool and stops at the first failure; an archive is told where to go; in a made-up clone with a local remote, new commits are taken and the board rebuilt, while unpushed commits, commits on both sides, an edit in the way and a missing remote change nothing; a real run in the maintainer's clone | done 2026-12-22 |
| 29 | Opening without waiting on a server read in turn | `TestFetchAsksForTheBoardAndItsCardsAtOnce`: with a server source, the board and its session cards are asked for at once | done 2026-12-23 |
| 30 | Release v0.2.0 **(ask)** | steps 21 to 29 in a tag, a GitHub release with signed and notarized archives and `SHA256SUMS`; the cask and the website name v0.2.0 | todo; the maintainer asked for it on 2026-12-23 |

## Risks

- Claude Code's and Codex's files are not public interfaces, so an update to either can change them. A change needs
  a new sample in that reader's tests and a fix (steps after 4, as they come).
- Notarization needs the maintainer's Apple Developer account; without it a release falls back to the quarantine
  note in the README (step 3).
- A public claim drifts from the code: the README, the site and the launch kit name flags, files and platforms that
  a release can change. Tests pin the flags and the links (steps 7 and 10); each release checks the rest.
- Homebrew's tap trust list changes when a cask is installed to test it (step 9): back it up first, restore it after.

## Questions for the person

- None open.

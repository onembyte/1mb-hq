# Build log

This log is append-only: add one entry per run, newest last, and add corrections below the entry they correct.

The board was built before this log began. Its state then: the six views (Overview, Sessions, Tasks, Agents,
Projects, Usage) with live updates; answering a waiting step; the local source with no settings; the README with
pictures drawn by a test; the licences; `hq -version`; and the release command.

## 2026-12-13, step 1: The repo's own project files

- Ran: wrote `project.yaml`, `AGENTS.md`, `PLAN.md`, `DECISIONS.md`, `BUILD-LOG.md` and `MEMORY.md` from the skill's
  templates; ignored `CLAUDE.md` and the maintainer's other working notes; `go test ./...`.
- Evidence: `TestTheRepoIsAMethodicalProject` runs the skill's checker with `--strict` on a copy laid out as
  `<category>/<name>` and passes; `TestWorkingNotesStayOff` passes; every package passes.
- Decisions: D-006.
- Next: step 2, a review before the first release.

## 2026-12-13, step 2: A review before the first release, first part: what ships

- Ran: an independent read of every tracked file, as a stranger would, for anything personal or private; a trial
  release build, with its archives' metadata and every binary's text scanned for home folders, network addresses,
  e-mail addresses and the maintainer's private words; `go test ./...`; `bash bin/test_hq.sh`.
- Evidence: no secrets, e-mail addresses, real network addresses or home folders anywhere, and the pictures were
  clean. The read found comments citing another repo's plan and decisions, test data that looked copied from a real
  computer, and one bug: the jump to a session's tab worked only for a server that names this computer "mac". All
  fixed: `TestNothingPointsIntoPrivatePlans` now fails on such references, the test data is invented, and `-host`
  (or `HQ_HOST`) names this computer, else its own host name is used. The archives carry no owner names, and the
  binaries hold none of the words.
- Decisions: none.
- Next: the second part of step 2, a code review and a first run from a clean clone.

## 2026-12-13, step 2: A review before the first release, second part: the code and a first run

- Ran: a code review of the board; a read of its one write, the answer appended to `DECISIONS.md`; a clone into an
  empty folder, `go install ./cmd/hq`, and `hq -version` and `hq -frame` with an empty home, in an empty folder and
  in a folder with one invented project.
- Evidence: the write is sound: the project is matched only among those found under the roots, the step is checked
  again at send time, the entry is appended in one write, and line breaks in an answer cannot forge a heading. The
  review's one finding was a server setup that names this computer "mac", which `-host` covers. The first run found
  three things, all fixed with tests: an empty folder showed blank boxes (it now says what a project is and names
  `-roots`, or that nothing waits on you); `-frame` always said `live` (it now says `local` on this computer's
  files); the tabs were shortened below 140 columns even where the full names fit (they now shorten only when the row
  does not fit).
- Decisions: none.
- Next: step 3, signed and notarized macOS archives.

## 2026-12-13, step 3: Signed and notarized macOS archives

- Ran: `go run ./cmd/release -sign` (tests first, with stand-ins for `codesign` and `notarytool`), then a trial
  release `v0.1.0-rc.3` with the maintainer's Developer ID Application identity and notary profile.
- Evidence: Apple's notary service answered "Accepted" in 103 seconds. Both macOS binaries carry the Developer ID
  signature, the hardened runtime, a secure timestamp and the identifier `io.github.onembyte.1mb-hq`, and
  `codesign --check-notarization` finds Apple's ticket online. A copy marked as downloaded by a browser ran with no
  warning, and `spctl` called it a notarized Developer ID binary. The Linux binaries are unsigned. `SHA256SUMS`
  checks. The signature is the only place the binaries name the maintainer and the team; the licence names the
  maintainer.
- Decisions: none.
- Next: step 4, the v0.1.0 release.

## 2026-12-13, step 4: Release v0.1.0

- Ran: the tag `v0.1.0` on `1951675`; `go run ./cmd/release -version v0.1.0 -sign`; a push of the commit and the tag;
  a GitHub release with the four archives and `SHA256SUMS`.
- Evidence: Apple accepted the macOS binaries; a copy marked as downloaded by a browser ran with no warning and
  `spctl` called it a notarized Developer ID binary; every binary's build info names `1951675` with no local changes;
  the archives downloaded again from the release match `SHA256SUMS`.
- Decisions: the maintainer's go-ahead to release.
- Next: none in this plan.


## 2026-12-14, step 5: A baseline of how people find and install the board

- Ran: `gh repo view` and `gh release download v0.1.0`; `shasum -a 256 -c SHA256SUMS`; `codesign --verify --strict`
  and `spctl -a -t open --context context:primary-signature` on the macOS binaries, one with a quarantine flag;
  `hq -frame` against one invented project with an empty home; pkg.go.dev, `onembyte.github.io` and the Pages API
  over HTTPS; seven web searches and four `gh search repos` queries; the traffic API.
- Evidence: the four archives match `SHA256SUMS`; both macOS binaries are valid, and the arm64 one is accepted as a
  notarized Developer ID binary and runs while quarantined (`hq v0.1.0 (1951675076b5)`). `spctl --type execute`
  rejects any bare binary as "not an app", so it is the wrong check for a command. pkg.go.dev reads the licence as
  UNKNOWN and hides the documentation; GitHub calls it "Other". No topics, homepage or Pages site. The board is absent
  from every web search and from GitHub's search for anything but its name. A Homebrew formula cannot be named
  `1mb-hq`, and homebrew/core has an `hq`. The searches and traffic are in the maintainer's private notes.
- Decisions: D-008 to D-011.
- Next: step 6, the licence.

## 2026-12-14, step 6: The licence reads as MIT

- Ran: `TestLicences` rewritten first and seen failing ("LICENSE.md has more than a title before the copyright line",
  "the README's licence section lacks `skill/methodical/LICENSE.md`"); then `LICENSE.md` cut to the MIT License and
  the note on the skill's licence moved to the README; `go test ./...` with the maintainer's private words;
  `go vet ./...`; `git diff --check`.
- Evidence: every package passes; the test holds `LICENSE.md` to a title, the copyright line and the MIT text word
  for word. pkg.go.dev and GitHub read it again only after the push (step 12).
- Decisions: D-008.
- Next: step 7, the README.

## 2026-12-14, step 7: A README a stranger understands at a glance

- Ran: `TestTheDocsNameOnlyRealFlags`, `TestTheReadmeNamesEveryFlag` and `TestFlagPatterns` written first; a fake
  `hq -colour` and `-bogus` added to a copy of the README made the first fail ("hq has no -colour", "-bogus is not a
  flag of hq or of the release command"); then the README's opening rewritten; `go test ./...` with the maintainer's
  private words; `gofmt -l`; `git diff --check`.
- Evidence: every package passes. The first screen now says what the board is and that it is local, shows the
  Overview, then Install (Go, or a release archive with its sums), Why use it, and what it is not. The claims were
  checked in the code: the jump uses macOS Terminal (`internal/terminal`), `git` and `lsof` are the only commands it
  calls (`internal/gitstate`, `cmd/hq/local.go`), and the skill tells the agent to look in `DECISIONS.md` before a
  gate. The README no longer says the board runs on Linux, only that the Linux builds have not been run there yet.
- Decisions: none.
- Next: step 8, the tour, card and GIF.

## 2026-12-14, step 9: A Homebrew cask from the release's own sums

- Ran: the tests first (`internal/release/cask_test.go`, `cmd/release/cask_test.go`, a fake transport, no network),
  seen failing as undefined; the code written by Codex (gpt-6.1-sol, 79,854 tokens) in a throwaway worktree from
  that brief and reviewed here; `go run ./cmd/release -cask v0.1.0` against the published release; on macOS arm64,
  a copy of the tap under another name: `brew style`, `brew audit --cask --strict`, `--online`, `brew install`,
  `hq -version`, `brew fetch --os=all --arch=all`, `brew uninstall`, `brew untap`, with `~/.homebrew/trust.json`
  backed up before and copied back after.
- Evidence: the cask's four digests are the release's `SHA256SUMS`. The first audit refused `conflicts_with
  formula:` (Homebrew 7 takes only `:cask`), so the test dropped it first and the template after (D-012). Then
  `brew style` found no offences and the strict audit passed; online, only the homepage failed (404 until Pages
  serves the site, step 12). `brew install onembyte/hqtest/1mb-hq`, untrusted, installed it, linked
  `/opt/homebrew/bin/hq` and printed `hq v0.1.0 (1951675076b5)`; Homebrew marked it quarantined and `spctl` accepted
  it as a notarized Developer ID binary. The fetch checked all four archives' digests. Afterwards trust.json's
  SHA-256 is the same as before (`05f6ab72…`), the test tap is gone and `bin/hq` with it. Linux installs are not run.
- Decisions: D-009, D-012.
- Next: step 8, the tour, card and GIF.

## 2026-12-14, step 8, first part: the tour

- Ran: `internal/shot/tour_test.go` written first and seen failing (undefined `Tour`); `Tour` written by Codex
  (gpt-6.1-sol) with the cask, reviewed here; `TestScreens` then asked for `docs/screens/tour.svg` and failed
  ("tour.svg is out of date") until `go test ./internal/ui -run TestScreens -update`; headless Chrome screenshots of
  the tour at 0.5, 4 and 10 seconds of virtual time.
- Evidence: the six existing pictures are byte for byte the same after the refactor (`git status` shows only
  `tour.svg` new); the tour holds Overview, Sessions, Tasks, the confirmation bar, Usage and Projects, three seconds
  each (148 KB), and the 4-second shot shows Sessions. Where motion is reduced it stays on the Overview.
- Decisions: D-011.
- Next: the website (step 10), then the social card and the GIF, which are drawn from the site's card page.

## 2026-12-14, steps 8, 10 and 11: the card and the GIF, the website, the launch kit

- Ran: `internal/site/site_test.go` written first (every page's head, canonical address, Open Graph card, one H1 and
  no skipped level, links and files that resolve, no script but the JSON-LD, the sitemap, the palette), then
  `images_test.go` and `icon_test.go`, each seen failing; the builder, `site/` and the pages written by Codex
  (gpt-6.1-sol, 261,566 tokens) in a throwaway worktree from a brief with the facts and the layout rules, reviewed
  here; `bin/images`; `go test ./internal/site -update`; the Chrome harness at 1920, 1440, 390 and 320 pixels, dark
  and light, and full-height screenshots; the metadata checker. The launch kit drafted by a second Codex session
  (gpt-6.1-sol) from a brief with each target's rules as read today.
- Evidence: 10 pages, a sitemap of 9, `.nojekyll`, `favicon.svg`; no sideways scroll at 390 or 320 on the home,
  install, a guide and a comparison; nothing centred at 1440 or 1920. The first look put the install command in a
  4-column cell, where the module path broke in two; it now sits under the headline on columns 1 to 8, on one line,
  and scrolls inside its box on a phone. The card is 1280x640 (87 KB), the GIF six frames of three seconds at 1280
  wide (263 KB). The metadata checker's only error was the missing icon, now the word `hq`; the 404 page has no
  canonical or card on purpose (`noindex`). Rules read for Show HN, Product Hunt, DEV and the GitHub lists; Reddit and
  Terminal Trove refuse automated reads, so those drafts say so. Not verified: keyboard focus order and 200% zoom
  were not run; the site is not live, so nothing was checked on its address.
- Decisions: D-010, D-011, D-013.
- Next: the gates, steps 12 to 15.

## 2026-12-14, steps 12 (most of it) and 13: the repo published with its site, and the cask in the tap

- Ran, on the maintainer's yes: the full suite with the maintainer's private words, then `git push origin master`
  (`c181aa9..80b1529`); Pages turned on from `master` `/docs`; `gh repo edit` for the homepage, the description from
  `docs/launch/README.md` and 18 topics; the tap's commit pushed to `onembyte/homebrew-tap` (`f9af21d..5cd2c31`) and
  its description changed to name both tools; `curl` on every page; `brew audit --cask --online --strict` on the
  published cask, with `~/.homebrew/trust.json` backed up and copied back.
- Evidence: the first Pages build of `80b1529` reports `built`; every page, the sitemap, the card, the GIF, the icon
  and the tour answer 200 at `https://onembyte.github.io/1mb-hq/`, and an unknown path gets the site's 404 page. The
  cask on GitHub hashes the same as the one audited and installed in step 9; the online audit, which failed only on
  the homepage before, now reports nothing. The trust list hashes as before.
- Not done: GitHub now names the licence MIT, but pkg.go.dev still shows UNKNOWN; the social card is uploaded by the owner in the repo's settings (`docs/social-preview.png`); pkg.go.dev
  still reads v0.1.0's old licence file until a new tag.
- Next: steps 14 and 15, each with the maintainer's yes.

## 2026-12-14, a fix to the tour: one frame at its first instant

- Ran: a screenshot of the home page for the maintainer's portfolio showed the overview and the projects view over
  each other. `tour_timing_test.go`, which plays the tour's CSS, reproduced it (at the start frames 0 and 5 show,
  for six frames) before the change.
- Evidence: the share of each frame is rounded up (16.667% for six), so the last frame, exactly one share into its
  cycle at the start, still showed there; browsers pass that point within microseconds, but a still rendering stops
  on it. Every frame now starts a hundredth of its hold early; the test checks the start, the middle of every turn
  and a millisecond either side of every change, for 2, 3, 6 and 7 frames.

## 2026-12-14, step 16: the website on its own host

- Ran: after the maintainer's `wrangler login`, `npx wrangler deploy` (4.172.1) from a clean checkout of `44d56b8`;
  `curl` on every page and file at `https://1mb-hq.francomichetti.com/`; headless Chrome on the live home page; the
  push of `master`; `gh repo edit --homepage`; the cask generated again and pushed to the tap (`9788980`), then
  `brew audit --cask --online --strict` with `~/.homebrew/trust.json` backed up and copied back.
- Evidence: 22 files uploaded, the custom domain attached. Every page, the sitemap, `robots.txt`, the card, the GIF,
  the icon and the tour answer 200; an unknown path gets the site's 404 page; `launch/` and `.nojekyll` are not
  served. Pages carry the strict policy and the other headers; `screens/*.svg` carry their own. The live page loads
  its styles, and the tour had moved to the Sessions view, alone. The online audit reports nothing; the trust list
  hashes as before. The maintainer's portfolio shows the site as its third live tile.
- Left: the GitHub Pages copy at the old address still serves, its pages pointing to the new host.
- Then, on the maintainer's yes: GitHub Pages turned off (`gh api -X DELETE repos/onembyte/1mb-hq/pages`); the old
  address answers 404 and the Cloudflare site 200. `docs/.nojekyll`, which only GitHub Pages read, is now unused.

## 2026-12-14, step 17: `o` opens a session where it runs

- Ran: the failing tests first (`internal/ui/open_test.go`; the jump, the Codex locks, the local reader and the
  wiring moved to a session value and a pid), then the code, written by Codex (`gpt-6.1-sol`) in a throwaway worktree
  from those tests and reviewed here. Here: which key gives way on a narrow bar (`a answer` in the list, `o open` in
  the questions), since an earlier test keeps the arrows named at 80 columns. The pictures, the site and `demo.gif`
  redrawn; the README, the Claude Code and Codex guides and the privacy page name `o`, and the privacy page now
  lists `ps` and `claude agents --json`, which the jump has always run.
- Evidence: `go test ./...` with the maintainer's private words, `go vet`, `gofmt` and `git diff --check` all clean.
  `o` jumps to the selected session in the list and in its questions, at 160 and 80 columns; a late answer for
  another session never shows; a board without a jump, or with no session, does nothing. A Codex thread carries the
  pid that holds its lock; one without a terminal is named without asking Claude Code.
- Not verified: `o` pressed in the real board on this computer, since it brings a Terminal tab forward on the
  maintainer's screen; no Codex thread was open to try.

## 2026-12-14, step 18: `o` in Projects starts a session in the project's folder

- Ran: the maintainer meant Projects, not Sessions, so step 17's key came out before any push (D-016); the parts it
  left are kept. Then the failing tests first (`internal/ui/projects_open_test.go`, `internal/board/folder_test.go`
  and new cases for the local reader, the terminal and the wiring), the code by Codex (`gpt-6.1-sol`) in a throwaway
  worktree, reviewed here; here too, a long project name gives way in the choice so the keys stay. The new AppleScript
  compiled with `osacompile` (nothing run). The pictures, the site and `demo.gif` redrawn; the README, the guides and
  the privacy page describe `o`, and the README no longer says the board never starts an agent.
- Evidence: `go test ./...` with the maintainer's private words, `go vet`, `gofmt` and `git diff --check` clean. The
  Sessions view and its picture are identical to before step 17.
- Not verified: `o` then `c` or `x` in the real board, which opens a Terminal window and starts an agent on the
  maintainer's screen; left for the maintainer to try.

## 2026-12-20, step 19: `o` in Sessions as well

- Ran: the maintainer asked for `o` in Sessions again (D-017), beside `o` in Projects. Step 17's tests came back first
  (`internal/ui/open_test.go` as it was, and the two Sessions frame cases) and failed; then step 17's key, its sentence
  row and its bar came back as they were, written here, since step 18 had kept the jump itself. The pictures, the
  site and `demo.gif` redrawn; the README and the Claude Code and Codex guides name `o` in both views. The privacy page
  already names what the jump runs.
- Evidence: `go test ./...` with the maintainer's private words, `go vet`, `gofmt` and `git diff --check` clean.
  Projects' `o` tests unchanged and passing.
- Not verified: `o` pressed in the real board, which brings a Terminal tab forward on the maintainer's screen; left
  for the maintainer to try. Not pushed: the repo is three commits ahead of GitHub (steps 17 to 19), and a push needs
  the maintainer's yes.

## 2026-12-22, step 20: before v0.1.1

- Ran: steps 17 to 19 pushed and the website deployed again, with the maintainer's yes; the new lines searched for
  the maintainer's private words, paths and addresses first. Then `TestTheInstallPathsNameHomebrew`, failing, and the
  README and the install page with `brew install onembyte/tap/1mb-hq`, the cask step 13 published; the README's
  archive example names 0.1.1, since the release archive carries the README.
- Evidence: `go test ./...` with the maintainer's private words, `gofmt` and `git diff --check` clean.
- Next: the maintainer signs and notarizes v0.1.1 (`go run ./cmd/release -version v0.1.1 -sign`); then the release,
  the cask, the website's `Release` and pkg.go.dev.

## 2026-12-22, step 20: the copy no longer says the board starts no agent

- Ran: step 18 left the home page, both comparison pages and the launch kit saying the board starts no agent. First
  `TestTheDocsNeverSayItStartsNoAgent`, failing on those four files; then the wording: it never types into a session,
  and `o` on a project starts Claude Code or Codex in a new Terminal window where the agent runs on its own. The kit's
  list of what the board runs names `ps`, `claude agents --json` and `osascript`, as the privacy page does. The site
  rebuilt; the home and Herdr pages looked at, at 390 and 1440 pixels.
- Evidence: `go test ./...` with the maintainer's private words, `gofmt` and `git diff --check` clean; no sideways
  scroll on either page at either width.
- Next: ships with v0.1.1, since v0.1.0 itself starts no agent.

## 2026-12-22, step 20: what `o` says without the macOS Terminal

- Ran: the archives and the cask install on Linux, where `o` on a project ran `osascript`, found none, and told the
  person that macOS may need a permission. Failing tests first (`TestStartWithoutTheTerminalAppSaysSo` and
  `TestJumpWithoutTheTerminalAppSaysSo`, with the error `os/exec` gives for a missing program), then the fix: without
  `osascript` the board says it opens and finds Terminal windows on macOS only; `pts/3`, `tty1` and Linux's single
  question mark from `ps` are understood; a session without a process says "this computer", not "this Mac". The
  README's sentence on projects from a board server follows what the board does since the server names their folder
  (D-018).
- Evidence: `go test ./...` with the maintainer's private words, `gofmt`, `go vet` for macOS and for Linux, and
  `git diff --check` clean.
- Not verified: the board run on Linux. The sentences are tested with a fake `ps`, not Linux's own.
- Next: the maintainer signs and notarizes v0.1.1, as above.

## 2026-12-22, step 20: v0.1.1 released

- Ran: the maintainer tagged `97255c3` and ran `go run ./cmd/release -version v0.1.1 -sign`. Here: the binaries'
  build info, `codesign -dv` and `spctl` on both macOS binaries with a browser's quarantine flag; the website's
  `Release` moved to v0.1.1 (its test failed on the new tag first); `master` and the tag pushed; the GitHub release
  with the four archives and `SHA256SUMS`, downloaded again and checked; the website deployed; the cask from
  `go run ./cmd/release -cask v0.1.1`, through `brew style`, `brew audit --cask --strict --online`, `brew install`
  and `hq -version` from a copy of the tap, then pushed to `onembyte/homebrew-tap`; the Go proxy asked for v0.1.1.
- Evidence: every binary names `97255c3` with no local changes; both macOS binaries are accepted as notarized
  Developer ID binaries and print `hq v0.1.1 (97255c3e4546)` while quarantined; the downloaded archives match
  `SHA256SUMS`; the strict audit passed; pkg.go.dev reads v0.1.1 as MIT and shows its documentation. Homebrew's trust
  list is as it was. The commit after the tag (`cc99f73`, `o` on Linux) waits for the next release.
- Not verified: the cask on Linux; pkg.go.dev's unversioned page still showed v0.1.0 minutes after.

## 2026-12-22, step 21: `o` opens a session without a terminal on claude.ai

- Ran: tests first, then the fix: `terminal.Jumper` takes the page of a pid, `claudecode.RemotePage` reads it from the
  session's own record, `cmd/hq` joins them for both sources. The README, the Claude Code guide, the privacy page, the
  launch kit and `AGENTS.md` say it; D-019 records it. `go vet ./...` and `go test ./...`.
- Evidence: all packages pass; on the maintainer's computer the jump for a real session run by `claude remote-control`
  ran `ps`, `claude agents --json` and `open` with its claude.ai address, and `open` succeeded.
- Not verified: Linux, where there is no `open`, so the sentence gives the address (tested with a fake).

## 2026-12-22: search, resume and cleanup planned (D-020)

- Ran: the maintainer's answer recorded as D-020; the two rules in `AGENTS.md` it changes rewritten; steps 22 to 27
  added to `PLAN.md`. No code yet.
- Evidence: the design was measured on the maintainer's computer first: the prompt and reply text of 145 sessions is
  about 60 MB, small enough to hold in memory without a database; the system's `trash` command is there and puts
  files where Finder can put them back.
- Not verified: Linux, which has no `trash` command; step 26 decides what `d` says there.

## 2026-12-22, step 21: pushed, and the website deployed

- Ran, on the maintainer's yes for each: `git push` of `1b2a7d9` alone; `npx wrangler deploy` (4.172.1) from a clean
  checkout of it; every page and file compared with `docs/`.
- Evidence: two files uploaded, the privacy page and the Claude Code guide, and both show the new lines; every address
  answers 200, an unknown path and `launch/` 404. The version before was `4f6f5c55`, this one is `e2da2f48`.
- Found: Cloudflare adds its bot-detection script to the end of every HTML page; the site's content policy allows no
  script, so browsers refuse it. The privacy page still says GitHub Pages serves the website (Cloudflare does since
  step 16). Both left for the maintainer.

## 2026-12-22, step 28: `hq update`

- Ran: tests first, then `cmd/hq/update.go` and the clone's part in `bin/hq`; the README, the install and privacy pages
  and `hq -h` name it; D-021 records it. `go vet ./...` and `go test ./...`.
- Evidence: all packages pass; the launcher's tests run the real `bin/hq` with real `git` on a made-up clone and a
  local remote. In the maintainer's clone, three commits ahead of its remote, `hq update` left the commits alone,
  rebuilt the board and named it.
- Not verified: `brew upgrade` and `go install` for real, since no release has the command yet; both are tested with a
  fake runner.

## 2026-12-22, step 22: prompt and reply text, read on this computer

- Ran: Codex gpt-6.1-sol wrote the tests first, then `internal/claudecode/text.go` (`TextFold`: prompts and replies
  only) and `internal/local/texts.go` (`Texts`: one `Tail` of its own, files read again only when their size or
  modified time changed, a deleted session's fold forgotten). In review two fixes, tests first: reminder spans are
  removed before a prompt is checked for a machine tag, so a reminder ahead of the person's own text no longer drops
  the prompt; `Result` returns a copy, so a result already handed out does not change when later lines join a reply.
  `go vet ./...`, `go test ./...` and the personal-data check.
- Evidence: all packages pass; the fixtures mark every tool input and output, thinking, reminder, machine-tagged,
  meta, compact, sidechain and error text, and none reaches a result. In the 40 newest real transcripts no prompt
  starts with a reminder, so the first fix guards a case not seen yet.
- Not verified: a full read of the maintainer's transcripts (about 4.8 GB). It was started and stopped while the
  computer's load average stood near 290, so it gave no number; step 23 measures it.

## 2026-12-22, step 23: Search on `s`

- Ran: Codex gpt-6.1-sol wrote the tests first, then the code (182,001 tokens): a byte check that skips transcript
  lines the fold could not use before they are parsed; `local.Index`, which reads nothing until the first Search, then
  reads in the background newest first and later only what changed; the Search screen and `s search` in every bar;
  the wiring in the local source only. Two review changes, tests first: a refresh after the first read no longer shows
  as reading (it flashed "0 of 150" and restarted the screen's polling every 30 s); the project filter's key is now
  `/ find`, since `/ search` and `s search` stood side by side on the Projects bar. `go vet ./...`, `go test ./...`,
  `go test -race ./internal/local/ ./internal/ui/`, the personal-data check; the README's pictures redrawn.
- Evidence, measured on the maintainer's computer (150 sessions, 4.8 GB of transcripts, 15.9 MB of prompts and
  replies) at a load average near 37: the first result after 0.1 s; the whole first read 16.6 s, 14 s of CPU (55 s
  without the byte check); the index 23.6 MB of heap; a query 0.2 ms for a common word to 20 ms for a word found
  nowhere, fast enough to run on the screen's own goroutine. The byte check left the same sessions and messages as
  the full parse.
- Not verified: the screen in a real terminal by hand; the race tests twice ran past Go's 10-minute limit while the
  computer's load average stood near 175, and a stack dump showed a runnable screen-drawing test starved of CPU, not
  a lock; run alone they pass in 41 s.

## 2026-12-22, step 24: the reader

- Ran: Codex gpt-6.1-sol wrote the tests first, then the code (153,754 tokens): `Index.Conversation`, which hands out
  a copy of the messages and never starts a read; the reader, opened by Enter on a Search result, with `You` and
  `Claude` headers, kept line breaks and indentation, words cut only when longer than the screen, the query's words
  marked in the palette's soft sand, and Esc back to Search as it was, the reader's copy dropped. `go vet ./...`,
  `go test ./...`, `go test -race ./internal/local/ ./internal/ui/`, the personal-data check.
- Evidence: all pass. Opening an invented 2.3 MB conversation (the size of the largest real one) takes 85 ms and a
  frame under 1 ms; a test counts that it wraps once and again only when the width changes. A frame drawn from an
  invented conversation was read in review.
- Not verified: the reader in a real terminal by hand. A result near the end of a conversation opens on the last page,
  so its message is not always the first line (scrolling stops at the last page).

## 2026-12-22, step 25: `o` resumes from Search and the reader

- Ran: Codex gpt-6.1-sol wrote the tests first, then the code (123,885 tokens): each result and conversation carries
  the folder its transcript records; `terminal.Jumper.Resume` opens a new Terminal window running `claude --resume`
  with the folder and id passed as arguments (an id not in Claude Code's form is refused); the resume `cmd/hq` builds
  reads Claude Code's session records when `o` is pressed and brings a running session forward instead, says when no
  folder was recorded or the folder is gone, and otherwise resumes; `o` in the reader, and in Search after up or down.
  One review change, test first: in Search `o` is typed into the query whenever it cannot resume (it was swallowed
  when no resume function was set). `go vet ./...`, `go test ./...`, the race tests, the personal-data check.
- Evidence: all pass; every test runs `osascript` through a fake and checks its exact arguments.
- Not verified: a real resume in Terminal by hand.

## 2026-12-22, step 26: `d` moves a project's old sessions to the Trash

- Ran: Codex gpt-6.1-sol wrote the tests first, then the code (181,650 tokens): `local.Cleanup` lists a project's
  Claude Code sessions that are not running and unused for 8 days, by the folder each transcript records and the
  nearest project for it, oldest first, with sizes; `Move` checks every id again (still a session of this project, not
  running, still 8 days unused) and calls the Trash once per session with exactly its transcript and its folder, each
  path inside Claude Code's projects folder after following links. `cmd/hq` runs `/usr/bin/trash` with the paths as
  arguments and a 60 s timeout, only on this computer; no flag, `-url` or `-frame` has it. The UI's `d` in a project's
  details opens the panel; only the word delete and Enter move. Two review changes, each test first: the result says
  `1 was used or started again, so it stayed.` in the singular, and the panel's bar names only the keys that act in
  its state (Enter only closes once nothing can move). `go vet ./...`, `go test ./...`, the race tests, the
  personal-data check.
- Evidence: all pass; every test uses a made-up home folder and a fake Trash and checks each path it received. A
  read-only list on the maintainer's computer, with a Trash that fails the test if called, matched a count of the
  transcripts older than 8 days by their dates (1 session, 3.4 MB, in one project; 14 sessions, 519 MB, in another) and
  never listed the running session; a folder without `PLAN.md` or `project.yaml` is not a project, so its sessions are
  never listed. Nothing was moved.
- Not verified: a real move to the Trash; the maintainer tries `d` on their computer before any push.

## 2026-12-23, step 29: opening without waiting on a server read in turn

- Ran: test first, `TestFetchAsksForTheBoardAndItsCardsAtOnce` (its fake server answers the board only once the
  cards were asked for, so it failed with the reads in turn); `Fetch` now asks for the cards in a goroutine while it
  reads the board. `TestFetchCardsOptional` no longer depends on the order. `go test -race ./internal/source/`.
- Evidence: on the maintainer's computer the server took 1 to 9 s for the board and 1.5 to 2 s for the cards, each a
  whole rebuild, so the board opened after both in turn. The server's own fix, one shared build, is outside this repo.

## 2026-12-23, step 27: the published words match Search and `d`

- Ran: Codex gpt-6.1-sol rewrote the copy from a brief (153,767 tokens), test first:
  `TestTheDocsNeverSayAnAnswerIsItsOnlyWrite` failed on the old pages. README, the home, privacy, guide and compare
  pages and the launch kit now say what Search shows and keeps (prompts and replies, in memory only), what `o`
  resumes, what `d` moves and what it never touches, and `hq update`; the privacy page and the footer name Cloudflare
  as the host, with the bot-detection script it adds blocked by the page's security policy. Three review changes: the
  compare tables name the release again, the footer says whose script it is, and the cleanup limit reads one way
  only ("moves nothing outside Claude Code's projects folder, and never its `file-history` or the project's own
  folder"). The site rebuilt; `go vet ./...`, `go test ./...` and the personal-data check pass.
- Evidence: the launch kit's descriptions are 50, 150, 50 and 50 words.

## 2026-12-23, step 30: v0.2.0 released

- Ran, on the maintainer's word ("build commit and push a new release"): the tag `v0.2.0` on `faa36be`;
  `go run ./cmd/release -version v0.2.0 -sign`; the website's `Release` moved to v0.2.0 (its test failed on the new
  tag first); `master` and the tag pushed; the GitHub release with the four archives and `SHA256SUMS`, downloaded
  again and checked; the website deployed; the cask from `go run ./cmd/release -cask v0.2.0` through `brew style` and
  `brew audit --cask --strict --online` from a copy of the tap, then pushed to `onembyte/homebrew-tap`; the Go proxy
  and pkg.go.dev asked for v0.2.0.
- Evidence: every binary names `faa36be` with no local changes; both macOS binaries are accepted as notarized
  Developer ID binaries while quarantined, and print `hq v0.2.0 (faa36be5bb39)`; the downloaded archives match
  `SHA256SUMS`, identical to the local one; the live pages equal `docs/` but for the script Cloudflare injects before
  `</body>`, which the page's policy blocks; the audit exited 0; the tap serves version 0.2.0; Homebrew's trust list
  is as it was.
- Not verified: an install of the new cask (the maintainer's installed 0.1.1 shares its name); the cask on Linux;
  Search and `d` by hand on the maintainer's computer.

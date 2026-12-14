# Memory

Keep this short and current, about 30 entries; rewrite or remove an entry once it stops being true.
Use one bullet per entry with a bold date and title, what happened, why with V, R or U and its source, and what to do.

## Failed

## Direction

- **2026-12-05, releases are built locally.** `go run ./cmd/release -version vX.Y.Z` builds every archive on the
  maintainer's computer; there is no CI yet. V: `cmd/release`. Keep a release reproducible from a clean tree.

## Gotchas

- **2026-12-05, Go's licence under Homebrew.** Homebrew keeps Go's `LICENSE` one folder above `GOROOT`, so the
  release looked for it in vain. V: the first trial release. `cmd/release` now looks in both places; keep that.
- **2026-12-05, the first local read is slow.** A week of Claude Code and Codex records took 15 to 20 seconds on a
  busy computer. V: measured on the first run. The board shows the projects first and fills sessions and usage when
  the read ends (`local.Quick`); never make the first frame wait for it.
- **2026-12-05, the pictures are tests.** `TestScreens` fails when a README picture is out of date. V:
  `internal/ui`. Redraw them with `go test ./internal/ui -run TestScreens -update` after changing a view.
- **2026-12-13, the checker wants `<category>/<name>`.** The skill's checker compares `project.yaml`'s name and
  category with the folder and its parent, so a clone named otherwise gets warnings. V: `check.py`. The test copies
  the project files into that layout before it runs the checker.

- **2026-12-14, Homebrew 7 and the cask.** A formula cannot be named `1mb-hq` (its class would be `1mbHq`), so the
  tap carries a cask. Homebrew 7 refuses `conflicts_with formula:` in a cask (only `:cask`). Auditing or untapping
  an untrusted tap is refused until `brew trust`; installing by the full name (`onembyte/tap/1mb-hq`) works and
  trusts that cask on its own. V: step 9, Homebrew 7.0.12. Test a cask in a tap under another name, back up
  `~/.homebrew/trust.json` first and copy it back after.
- **2026-12-14, checking a bare binary's notarization.** `spctl --assess --type execute` rejects any command-line
  binary as "not an app"; use `spctl -a -t open --context context:primary-signature -v hq`, which says
  "source=Notarized Developer ID". V: step 5.

## Preferences

- **2026-12-04, words over symbols.** The interface uses words, not icons or emoji, and soft colours. V: `AGENTS.md`,
  the look. Keep new views the same.

## Pointers

- **2026-12-14, the Homebrew cask.** `go run ./cmd/release -cask vX.Y.Z` prints `Casks/1mb-hq.rb` for
  `onembyte/homebrew-tap` from the published `SHA256SUMS`; the tap also holds another project's formula. V:
  `cmd/release`.

- **2026-12-13, the skill's checker.** `python3 -I skill/methodical/scripts/check.py --project DIR` reports what a
  project is missing. V: `skill/methodical/`.

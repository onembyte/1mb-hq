# The website's look

Not served: `internal/site` builds only `layout.html`, `style.css`, `favicon.svg` and `pages/` into `docs/`.

- Subject: a terminal board that shows what waits on a person across their agents' projects, and writes their
  answer into the project's own files. Audience: developers who run Claude Code or Codex in several projects, reading
  in the evening in a dark editor or terminal. The home page persuades; every other page is read.
- The one move: the board itself, drawn by its own tests, shown at a scale where its text reads, and the three-panel
  strip from a `PLAN.md` row with `(ask)`, to the confirmation bar, to the real `DECISIONS.md` entry the code writes.
- Colour, restrained: the board's own violet palette, dark first (ground `#1a1724`, panel `#241f30`, line `#3a3450`,
  ink `#e6e3ee`, muted `#a39fb3`, title `#c9bfe6`, accent `#b4a7d6`, wait `#d9c09a`), with a light set through
  `prefers-color-scheme`. No gradients or shadows; corners 4 px.
- Type: the system sans for prose, `ui-monospace` for code, labels and the wordmark. No font files.
- Layout: one 12-column grid with a 32 px gutter (18 px on phones); blocks start on lines 1, 4 or 9; nothing is
  centred; prose capped at 70ch on the text itself. The plan per width is the comment at the top of `style.css`.
- No scripts but the home page's JSON-LD, no in-page `#` links, nothing loaded from elsewhere, no icons: a word says it.
  The favicon is the word `hq`.

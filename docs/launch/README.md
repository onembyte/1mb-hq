# 1mb-hq: the words and pictures for listings

The copy for directories, lists and anyone writing about 1mb-hq, kept in one place so every text says the same thing.
The facts at the end are what each text keeps to; a test checks that every flag named here exists.

## Taglines

General tagline:

See what waits on you across Claude Code, Codex, and your projects.

67 characters.

Product Hunt tagline:

Waiting steps and project state for Claude Code and Codex

57 characters, for places that allow 60.

GitHub repository description:

Terminal dashboard for Claude Code and Codex: waiting steps, sessions, plans, git state and limits from local files.

116 characters.

## Descriptions

### 50 words

1mb-hq is a terminal dashboard for Claude Code and Codex: waiting steps, sessions, plans, git state and limits. Confirm answers in DECISIONS.md. Search and resume local Claude Code conversations, held in memory. Move old sessions to the Trash after typing delete and pressing Enter. It never types into a session.

### 150 words

1mb-hq is a terminal dashboard for Claude Code and Codex projects. It reads plans, decisions and agent records to show waiting steps, sessions, progress, git state and usage limits. Confirm an answer and it appends a decision to the project's DECISIONS.md. Press s to search this computer's Claude Code prompts and replies, Enter to read a conversation, and o to resume it. A running session is brought forward, never opened twice. Search text stays in memory; tool input and output, thinking and system text are excluded. In a project's details, d lists Claude Code sessions not running and unused for 8 days. Type delete and press Enter to move their transcripts and folders to the Trash. It never moves the project's folder or file-history or anything outside Claude Code's projects folder. No flag or schedule can do it. hq update uses the installer's tool. The board never types into sessions.

## Directory entries

### rothgar/awesome-tuis

In the AI Agents section, in alphabetical order.

```markdown
- [1mb-hq](https://github.com/onembyte/1mb-hq) The steps waiting on you, Claude Code and Codex sessions, plan progress, git state and usage limits across projects, from local files
```

### pablodz/awesome-ai-tuis

An object for `data/tuis.json`, in `monitoring-companions`.

```json
{
  "repo": "onembyte/1mb-hq",
  "name": "1mb-hq",
  "category": "monitoring-companions",
  "language": "Go",
  "description": "Terminal dashboard for waiting plan steps, Claude Code and Codex sessions, project progress, git state, and usage limits.",
  "features": [
    "Waiting steps",
    "Session overview",
    "Project progress",
    "Git state",
    "Usage limits"
  ]
}
```

The description is 121 characters, under the list's 140.

### charm-and-friends/charm-in-the-wild

In Applications, under AI.

```markdown
- [1mb-hq](https://github.com/onembyte/1mb-hq) - A terminal dashboard for waiting plan steps, project state and Claude Code and Codex sessions. (_built with Bubbles, Bubble Tea and Lip Gloss_)
```

### alvinunreal/awesometui

Through [its contribution form](https://awesometui.com/contribute).

One-line description:

1mb-hq shows waiting plan steps, sessions, project progress, git state, and usage limits for Claude Code and Codex in the terminal.

50-word description:

1mb-hq is a terminal dashboard for Claude Code and Codex: waiting steps, sessions, plans, git state and limits. Confirm answers in DECISIONS.md. Search and resume local Claude Code conversations, held in memory. Move old sessions to the Trash after typing delete and pressing Enter. It never types into a session.

### Terminal Trove

Through [its submission form](https://terminaltrove.com/submit/).

One-line description:

1mb-hq shows waiting plan steps, sessions, project progress, git state, and usage limits for Claude Code and Codex in the terminal.

50-word description:

1mb-hq is a terminal dashboard for Claude Code and Codex: waiting steps, sessions, plans, git state and limits. Confirm answers in DECISIONS.md. Search and resume local Claude Code conversations, held in memory. Move old sessions to the Trash after typing delete and pressing Enter. It never types into a session.

## Pictures

| File | Content | Drawn by |
|---|---|---|
| `docs/screens/tour.svg` | The board's views in turn, animated | `TestScreens` |
| `docs/screens/overview.svg` | Waiting steps, sessions, git work and plan progress | `TestScreens` |
| `docs/screens/confirm.svg` | The bar that confirms an answer before it is written | `TestScreens` |
| `docs/social-preview.png` | The link card, 1280 x 640 | Drawn by `bin/images` |
| `docs/demo.gif` | The tour as a GIF, 1280 x 682, six views, three seconds each | Drawn by `bin/images` |

Every picture is drawn from invented projects and people, by the board's tests and `bin/images`; use these rather than
a capture of a real workspace.

## Facts to keep straight

### Claims the copy may make

- 1mb-hq is a terminal dashboard, one Go binary, under the MIT License, by a solo maintainer. The command is `hq`.
- It is built with Charm's Bubble Tea, Lip Gloss, and Bubbles (v2).
- Across projects under the supplied folders, it shows plan steps marked `(ask)` that wait on a person; live Claude Code sessions and open Codex threads grouped by project, with state, model, tokens, and the tool in use; plan progress and the next step; uncommitted and unpushed git work; both tools' limit windows and reset times; and tokens per day and per project.
- You can approve, disapprove, or write an answer to a waiting step. The board appends the next numbered decision to that project's `DECISIONS.md`, where an agent using the methodical skill looks before crossing the step. It never rewrites the file and appends no answer if the step no longer waits.
- It reads each project's `PLAN.md`, `project.yaml`, `DECISIONS.md`, and git state, plus Claude Code's `~/.claude` and Codex's `~/.codex`.
- `s` searches this computer's Claude Code prompts and replies. Enter on a result reads the conversation. That text reaches the screen only in Search and its reader, held in memory, never written to disk, a feed, a log or a crash message, and never sent to a board server. Tool input and output, thinking and system text are never read into it. Codex's instructions, prompts, replies, tool input and output and error text are still skipped; Search covers Claude Code sessions only.
- `o` from a Search result or the reader brings a running session forward where it runs, never opening it twice. Otherwise it runs `claude --resume` in a new Terminal window in its folder. A missing folder is named. In Search, `o` resumes after up or down selects a result and is a letter in the query otherwise.
- `d` in a project's details lists that project's Claude Code sessions that are not running and unused for 8 days, with sizes, last use and the total. Only typing `delete` and pressing Enter moves each transcript and its folder to the Trash. Running and age are checked again then. It moves nothing outside Claude Code's projects folder, and never its `file-history` or the project's own folder. No flag or schedule can do it.
- It runs `git` for project state and the answer's author, and `lsof` for open Codex threads. To find and open sessions it runs `ps`, `claude agents --json`, and, on macOS, `osascript`; a new Terminal window runs `claude`, `claude attach`, `claude --resume` or `codex`. A session that `claude remote-control` runs opens through `open` with its claude.ai address. A confirmed move of old sessions runs `trash` once per session. `hq update` calls `brew update` then `brew upgrade --cask` for the cask, `go install` for a Go install, or `git` and `go` through `bin/hq update` in a clone.
- In its default mode it needs no account or server, opens no port, and sends nothing. `hq update` uses the network only when run; it never checks for updates on its own. Opening a claude.ai session page asks the browser to load it. Optional `-url` mode reads a board server the person runs over HTTP and sends answers there.
- It never types into a session. It is not a terminal multiplexer and needs no tmux. On macOS, `o` on a session, or enter on its question, brings its Terminal tab forward (a session that `claude remote-control` runs has none, so its claude.ai page opens in the browser), and `o` on a project starts Claude Code or Codex in the project's folder, in a new Terminal window where the agent runs on its own. These work with the macOS Terminal app only.
- Claude Code limit readings need `statusline/save-rate-limits.py` from the repo and Python 3.9 or newer. Codex writes its own readings, so Codex limits need no setup.
- The methodical skill in `skill/methodical/` works with Claude Code and Codex and teaches the agent to keep a project's plan, decisions, and log on disk. Its separate terms are CC BY 4.0 for text, CC0 for templates, and MIT for scripts.
- Install with `go install github.com/onembyte/1mb-hq/cmd/hq@latest`, using Go 1.26 or newer, or use the release archives for macOS and Linux, arm64 and amd64, with `SHA256SUMS`. The macOS binaries are signed and notarized. It has been run on macOS only; the Linux builds come from the same command and tests but have not been run on Linux yet.
- `hq update` uses the tool that installed the board. In a clone, only a fast-forward is taken before rebuilding; it never merges or discards the clone's own commits or edits. A release archive or unknown install is told where to get the new version.
- Use the [repository](https://github.com/onembyte/1mb-hq), [site](https://1mb-hq.francomichetti.com/), and [releases](https://github.com/onembyte/1mb-hq/releases) URLs as given.
- Describe neighbors fairly: Herdr is a runtime that owns your agents' terminals, keeps them running, and restores layouts. Agent Deck runs each agent in its own tmux session, with a list, attach, send, and a web UI. 1mb-hq answers what waits on you and where every project stands, from files.

### Claims the copy must avoid

- Do not give a binary size, speed claim, performance claim, benchmark, user count, company adoption claim, quote, rating, star count, or download count for this project. Do not invent dates or other figures.
- Do not turn the default-mode privacy statement into an unconditional claim about networking. Optional HTTP mode must be identified as optional whenever mentioned.
- Describe Search and confirmed cleanup alongside answers. Do not imply that prompts and replies are excluded from Search or that answering is the board's sole change.
- Do not imply Linux has been run or tested, or claim Windows support.
- Do not claim priority, exclusivity, superiority, or use hype and promotional adjectives.
- Do not call the board an agent launcher, session input tool, terminal manager, or replacement for tmux: `o` opens a new Terminal window and leaves the agent to run there. Do not imply the Terminal integration works in every macOS terminal app or on other platforms.
- Do not say Claude Code's limit readings need no setup, or describe the board's MIT License as covering the skill's text and templates.
- Do not imply it rewrites a decision log or performs a step when you approve it. The agent reads the appended answer before crossing its gate.

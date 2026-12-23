# 1mb-hq: a terminal dashboard for Claude Code and Codex

A local-first terminal dashboard for your coding agents and projects. In one place it shows the steps that wait on
your yes, the Claude Code and Codex sessions running now, how far each project's plan has got, the work not yet
committed or pushed, and how much of your usage limits you have used. You answer a waiting step from the board, and
the agent finds your answer in the project's own files.

It reads files that are already on your computer. The default board needs no account or server, opens no port and
sends nothing.

![The board in turn: the overview of steps waiting on you, live sessions, open tasks, the bar that confirms an approval, the usage limits and the projects](docs/screens/tour.svg)

Every picture here is drawn by the board's own tests, from made-up projects. The website,
<https://1mb-hq.francomichetti.com/>, has the guides.

## Install

With Homebrew:

    brew install onembyte/tap/1mb-hq

With Go 1.26 or later, on macOS or Linux:

    go install github.com/onembyte/1mb-hq/cmd/hq@latest

Go puts `hq` in its bin folder, `$(go env GOPATH)/bin`; add that folder to your `PATH` if it is not there.

Or download the archive for your system from the [latest release](https://github.com/onembyte/1mb-hq/releases/latest)
(macOS and Linux, arm64 and amd64), check it against `SHA256SUMS`, and put `hq` in a folder on your `PATH`:

    shasum -a 256 -c SHA256SUMS --ignore-missing
    tar -xzf 1mb-hq_0.1.1_darwin_arm64.tar.gz

The macOS binaries are signed and notarized by Apple, so they run without a warning. The board has been run on
macOS; the Linux builds come from the same command and tests but have not been run on Linux yet.

Then start it in the folder that holds your projects:

    hq

The board also calls `git`, for each project's uncommitted and unpushed work, and `lsof`, to see which Codex threads
are open. Without them it still runs and leaves those facts out.

## Why use it

- **What waits on you, across every project.** A plan marks a step that needs a person with `(ask)`; when the agent
  reaches it, the board lists it under Waiting on you, beside the sessions, the plans, the unsaved work and the limits.
- **Answer it from the board.** Approve, disapprove or write an answer. The board adds it to the project's
  `DECISIONS.md` as the next numbered decision, where the agent looks before it crosses the step.
- **Claude Code and Codex side by side.** Live sessions grouped by project, with state, model and tokens, and both
  tools' limit windows with their reset times.
- **Search old Claude Code conversations.** `s` finds prompts and replies from this computer's sessions. `enter`
  reads a result and `o` resumes it. The text stays in memory only.
- **You confirm changes.** Answers are appended to a project's `DECISIONS.md`. `d` in a project's details lists old
  Claude Code sessions; only typing `delete` and pressing `enter` moves them to the Trash.
- **Nothing else to run.** One binary: no tmux, no particular terminal, no background service.

It is not a terminal multiplexer and not an agent: it never types into a session. On macOS, `o` on a project starts
Claude Code or Codex in a new Terminal window. `o` on a live session, or `enter` on its question, brings that
session's Terminal tab to the front, and you answer there.

The repo has two parts:

- **The board**, the `hq` command, written in Go with Charm's Bubble Tea, Lip Gloss and Bubbles.
- **The methodical skill**, in `skill/methodical/`. It teaches an agent to keep each project's plan, decisions and
  log on disk, in the files the board reads.

## First run

A project is a folder with a `PLAN.md` or a `project.yaml`. The board finds one in the folder you start in, in any
folder straight inside it (`~/code/shop`), or one level further down by category (`~/code/web/shop`). To look
somewhere else, name the folders:

    hq -roots ~/code,~/work

The projects show at once. Sessions, runs and usage follow a few seconds later, once the board has read the last
seven days of Claude Code and Codex records; until then the status bar says `reading sessions and usage`. The board
reads again every 10 seconds. `r` reads now and `q` quits.

    hq -every 5s          # read every 5 seconds
    hq -frame 160x42      # print one overview frame and exit
    hq -version           # the version and the commit it was built from
    hq update             # get the newest version

`hq update` runs the tool that installed the board: Homebrew, Go, or, in a clone, `git`, which takes new commits only
when they follow your own and then rebuilds. From a release archive it says where the new one is. Nothing looks for
updates on its own.

## What it reads, and what it writes

- Each project's `PLAN.md`, `project.yaml` and `DECISIONS.md`, and its git state.
- Claude Code's and Codex's own files, in `~/.claude` and `~/.codex` (or `CLAUDE_CONFIG_DIR` and `CODEX_HOME`). From a
  session it keeps names, times, models, token counts, the tool in use, and Claude Code's own title and recap.
- Search reads this computer's Claude Code prompts and replies and holds them in memory. They reach the screen only
  in Search and its reader, never a file on disk, a feed, a log or a crash message. They are never sent to a board
  server. Tool input and output, thinking and system text are never read into Search or its reader.
- Codex's instructions, prompts, replies, tool input and output and error text are skipped as its files are read.
  Search covers Claude Code sessions only.
- The default board opens no port and sends nothing. `hq update`, when you run it, uses the network through Homebrew,
  Go or `git`.
- When you confirm an answer to a waiting step, it appends the answer to that project's `DECISIONS.md`.
- `d` in a project's details lists that project's Claude Code sessions that are not running and have not been used
  for 8 days, with their sizes and the total. Type `delete` and press `enter` to move each transcript and its folder
  to the Trash. Running and age are checked again then. It moves nothing outside Claude Code's projects folder, and
  never its `file-history` or the project's own folder. No flag or schedule can do it.

## The views

`left` and `right` move between six views.

**Overview.** Five counts across the top, then the steps waiting on you, the sessions running now, the projects
with uncommitted or unpushed work, and each active plan with its next step.

**Sessions.** The live agent sessions, grouped by project, with the folder, state, model, host and the steps
that wait on you. `o` on a session, or `enter` on its question, brings its Terminal tab to the front, so you answer
it there yourself. The board never types into a session.

![The Sessions view: live sessions by project, and one session's details](docs/screens/sessions.svg)

**Tasks.** Every project with open steps, and the steps themselves.

**Agents.** The Claude Code and Codex runs of the last seven days, with details for each.

**Projects.** Every project with its progress, next step, last commit and unsaved changes. Filter it with `f`, or
find a project with `/`. `o` starts Claude Code or Codex in the selected project's folder, in a new Terminal window.
`d` in its details lists its old Claude Code sessions for a move to the Trash.

![The Projects view: progress, next step, last commit and unsaved changes for each project](docs/screens/projects.svg)

**Usage.** The Claude Code and Codex limit windows with their reset times, tokens per day, and tokens per project.

![The Usage view: limit windows, tokens per day and per project](docs/screens/usage.svg)

**Search.** Press `s` to find prompts and replies from this computer's Claude Code sessions. Results name the title,
project and date, with a snippet. `enter` opens the conversation at the matching message. `o` from a result or the
reader brings a running session forward, never opening it twice; otherwise it runs `claude --resume` in a new Terminal
window in its folder. A missing folder is named. Tool input and output, thinking and system text never appear.

At 140 columns or more, lists and details sit side by side. On a narrower terminal, details replace the list until
you close them.

## Answering a step that waits on you

A plan marks a step that needs a person's yes with `(ask)`:

    | 3 | Deploy to the staging box **(ask)** | the box serves /health | todo |

When it is the plan's next open step, the agent stops there and the board lists the step under Waiting on you.
Press `a`, pick the step with `enter`, and choose Approve, Disapprove or Write an answer. Before you press `y`, the
confirmation bar names the entry it will add:

![Approving a step: the confirmation bar names the decision it will add](docs/screens/confirm.svg)

The board appends your answer to the project's `DECISIONS.md` as the next numbered decision, signed with your git
`user.name`. The methodical skill tells the agent to look there before it crosses the step. An approval covers that
step only. A disapproval means the step is not done. A written answer is your instruction for it. A later answer to
the same step supersedes the earlier one. The board never rewrites the file, and appends no answer if the step no
longer waits on you.

## Keys

| Key | What it does |
|---|---|
| `left` / `right` | the previous or next view, wrapping at both ends |
| `tab` / `shift+tab` | the next or previous view |
| `up` / `down`, or `k` / `j` | select a line, or scroll one |
| `pgdown` / `pgup` | move a page |
| `ctrl+d` / `ctrl+u` | move half a page |
| `enter` | on Agents and Projects, open the selection's details (`enter` or `esc` closes them); on the Overview, open Waiting on you; in Search, read the selected conversation |
| `/` | in Projects, find by category and name |
| `s` | search this computer's Claude Code prompts and replies |
| `o` | open a project or live session; from a Search result or the reader, resume the session |
| `d` | in a project's details, list its old Claude Code sessions for a move to the Trash |
| `a` | open Waiting on you |
| `r` | read again now |
| `q` | quit |

**In Waiting on you:** `up` and `down` select a step, and `enter` opens its choices below its full text. `a`, `d` and
`t` pick Approve, Disapprove and Write an answer directly. The confirmation bar needs `y`; `n` or `esc` cancels.
`esc` or `left` closes the choices, and `left` or `esc` again returns to the view you came from.

**In Sessions:** `enter` moves to the selected session's questions and `up` and `down` select one. `enter` on a plan
step opens it in Waiting on you. `enter` on a chat question shows its quote and brings the session's Terminal tab to
the front; a background session opens in a new Terminal window with `claude attach`; a session that `claude
remote-control` runs has no terminal, so its page on claude.ai opens in your browser; and a session on another
computer or outside Terminal is named instead. macOS may ask once to allow this. `esc` leaves the questions. `o`
opens the selected session where it runs, from the list or its questions, waiting or not: the same jump, in a terminal
of its own while the board stays in its own. A Codex thread is found through the process that holds its lock.

**In Projects:** `f` and `F` step through the filters: All, Needs attention, Your call, Uncommitted, Unpushed and No
manifest. `/` finds projects by category and name as you type; the bar calls it `find`. `enter` keeps the text and
`esc` clears it. Filters and text stay when you visit another view and come back. `o` opens a session on the selected
project, from the list or its details: `c` starts Claude Code and `x` starts Codex in the project's folder, in a new
Terminal window on macOS, and `esc` cancels. The board stays in its own terminal. A project read from a board server
opens too when the server names its folder and that folder is on this computer; if not, the board says so.

`d` in a project's details lists its Claude Code sessions that are not running and unused for 8 days. Only typing
`delete` and pressing `enter` moves their transcripts and folders to the Trash. It never moves the project's own
folder or `file-history`, and no flag or schedule can do it.

**In Search and the reader:** type a query, then use `up` or `down` to select a result. `enter` reads its prompts and
replies; `o` resumes it. Before you select a result, `o` is a letter in the query. In the reader, the scroll keys move
through the conversation, `o` resumes it and `esc` returns to the results. `esc` from Search returns to the board.

## Claude Code's limits

Claude Code hands its status line the account's limit readings and keeps them nowhere else. To see them on the
Usage view, make `statusline/save-rate-limits.py` your status line command, with your own status line after `--`.
In `~/.claude/settings.json`:

    "statusLine": {"type": "command", "command": "python3 /path/to/save-rate-limits.py -- ~/.claude/statusline.sh"}

The script saves the two limit windows to `~/.claude/rate-limits.json` and passes the same input to your own status
line, which shows as before. It never fails or blanks your status line, and it needs only Python 3.9 or newer. Codex
records its own readings; the board needs nothing for them.

## The methodical skill

`skill/methodical/` is an agent skill: a plan in `PLAN.md`, one tested step at a time, decisions in
`DECISIONS.md`, and a stop for a person's yes before anything risky. To use it with Claude Code, copy the folder to
`~/.claude/skills/methodical/`. Its checker reports what a project is missing:

    python3 skill/methodical/scripts/check.py --project ~/code/shop

The board reads any project whose `PLAN.md` uses the skill's step table, whether or not the skill is installed.

## Reading a board server

`-url` (or `HQ_URL`) reads a board server that serves the same feed over HTTP instead of this computer's files. The
board listens to the server's event stream, falls back to reading every 30 seconds while the stream is down, and
sends answers to the server. The status bar says `live` or `offline`. Most people need the default instead.

`-host NAME` (or `HQ_HOST`) tells the board which of the server's hosts is this computer, so `enter` on a session's
question can bring its tab forward.

## From the source

    git clone https://github.com/onembyte/1mb-hq
    cd 1mb-hq
    go run ./cmd/hq
    go test ./...

`bin/hq` runs the board from a clone and rebuilds it when the code has changed; link it into your `PATH` to run `hq`
from any folder. The pictures in this README are drawn by a test; after changing a view, redraw them with
`go test ./internal/ui -run TestScreens -update`.
The website in `docs/` is drawn from `site/` the same way: `go test ./internal/site -update`. `bin/images` then
draws the link card and the GIF from those, with headless Chrome and ffmpeg. `npx wrangler deploy`, from a clean checkout, publishes
`docs/` to the website on Cloudflare (`wrangler.jsonc`).

`go run ./cmd/release -version v0.1.0` builds the release archives for macOS and Linux into `dist/v0.1.0`, with
`SHA256SUMS`, from a committed tree. Each archive holds `hq`, the README, the licence and the notices of everything
built in. The same commit gives the same archives.

`go run ./cmd/release -cask v0.1.0` prints the Homebrew cask for the tap from the published release's own
`SHA256SUMS`; `-sums` reads a local file instead. It publishes nothing.

With `-sign`, on a Mac, the macOS binaries are signed with a Developer ID Application identity from your keychain
and sent to Apple's notary service with a stored `notarytool` profile, `1mb-hq-notary` unless `-notary-profile`
names another. Nothing is written unless Apple accepts them. A signature carries the time it was made, so signed
archives differ from one run to the next.

## Licence

The board, every file outside `skill/methodical/`, is under the MIT License, in `LICENSE.md`. The methodical skill
keeps its own licence, in `skill/methodical/LICENSE.md`: CC BY 4.0 for its text, CC0 1.0 for its templates and the
MIT License for its scripts.

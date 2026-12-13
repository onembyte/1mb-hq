---
name: methodical
description: Keeps an agent's work ordered and resumable, with a plan in PLAN.md, one tested step at a time and a yes before anything risky. It fits starting, planning, researching, building, refactoring, publishing or deploying a project or app, migrating data and tidying messy folders or repos, not questions, reviews or low-risk one-file fixes. Use it at the start of any real work beyond one file or sitting, even a short or vague request like let's build this, and when resuming half-finished work.
---

# Methodical

Work done this way outlives the session that did it. The next session, agent or person can open the project and see where things live, what was decided, what is done and what waits for a yes.

The method has five parts: order, plan, build, safety and memory. This file holds the loop that ties them together and the rules agents most often break. Each part has a reference with the detail, loaded only when the task needs it.

A small request needs no ceremony. A question, or a one-file fix with no data at risk, needs no plan file: say what you will do, do it, show the evidence. Everything that changes several files, moves anything or touches data runs the loop.

The person's own instructions and the project's own rules come first. This skill fills the gaps they leave.

## The loop

1. **Inspect, read-only.** Start where the person points, or else in the current folder. If the places they name are not where you first look, search the current folder for them before giving up. List folders, sizes, dates and types; read the code, the existing plan and the project's own rules. Change nothing yet.
2. **Ask what inspection cannot answer.** Only questions whose answers would change the plan, each with your recommendation.
3. **Write the plan to a file.** Steps in order, each with a "done when" that a command or a look can check. Mark the steps that need a yes.
4. **Confirm the details and stop.** Restate what will change, what will not, and the first step's "done when". The first change waits for a yes to those details.
5. **Do one step.** For code, the test comes first and is seen failing.
6. **Prove it.** Run the check the step names, and keep the command and its output.
7. **Record it and report.** Tick the step with its evidence, then stop: at the end of the step, or at the next gate.

Each rule below exists because agents without it fail in the same way: careful inspection, then action in the same breath.

## Clarify, then confirm in detail

A short request leaves most decisions open. An agent that fills them in silently builds something the person did not picture, and the gap shows only at the end.

**Ask what inspection cannot answer.** After looking, list what you still do not know that would change the plan. Typical gaps: the scope, what done looks like, names and layouts, what to keep, limits on time, money or tools, and who else depends on the work. Never ask what a look at the files would tell you.
- Number the questions, five at most, each answerable in a word or a line.
- Give each one your recommendation and the default you would take.
- If an answer would change the plan's shape, ask before writing the plan file. Show a draft of the steps with the questions, so the person sees what each answer changes. Otherwise write it with your defaults marked as assumptions, and ask in the same message.

**Confirm in detail before building.** Restate what will be built or changed, with names, paths and formats, and what will not be touched. Name the assumptions, the first step and its "done when". Then stop. A yes to a vague summary confirms nothing; a yes to details does.

**Ask again when:**
- an answer is unclear, or conflicts with what you found;
- a new fact changes the plan;
- the next action goes beyond what the person confirmed;
- the request is a few words, such as "pick up where we left off": name the step you will take, and wait.

Naming the step, or saying to do the next one, is the yes for that step when the plan gives its "done when" and the step is not a gate. If inspection finds something that changes the step, ask first. That yes never covers a deletion or a move: each needs its own yes to its exact list.

Before a gate, look in `DECISIONS.md` for an answer to it, such as one a project board wrote. There, an approval is the yes for that step only; a disapproval means the step is not done; a written answer is the person's instruction for it.

Reversible technical details need no question: decide them and record the choice.

## Ask before acting, even when the request sounds like a go-ahead

"Clean it up", "get rid of the duplicates" and "sort it all out" name a goal. They do not approve a list of changes the person has not seen. A deletion cannot be taken back, and a move breaks whatever pointed at the old path. So inspection ends with the plan in front of the person, and the turn ends there.

Show exactly what will happen:
- each path that moves, and where it goes;
- each file that would be deleted, its size, and why it is safe to remove;
- each copy you would keep, and how you compared it with the others;
- the naming rule of the new layout, applied to every name, archives included.

Before you show the list, check every proposed name against that rule, archives and holding folders included.

Deleting waits for a yes to that exact list. Even then, prefer a holding folder: name its dated path in the same list, move the files there, and let the person empty it. A mistake there costs a move back, not a lost file.

What needs no question: reading, running tests and dry runs that write nothing live or shared, writing the plan file, and steps the person already approved. Nothing else changes before the plan is confirmed, not even a backup: a copy is a write, and it can land where the person did not expect. A yes covers the exact actions the person saw. A new risk found halfway is a new question.

## Check what depends on a path before moving it

A moved folder can silently fall out of a backup, break a script or orphan a scheduled job. Agents tend to find this only after the move.

Before planning a move or a rename, search for anything that names the path: scripts, backup lists, scheduled jobs, links, app settings, imports and documentation. List each one in the plan with what will change. If you cannot search somewhere, say so in the plan.

## Survey without reading private contents

To learn what a folder holds, count its files and read names, sizes, dates, headers and schemas. That is enough to plan with.

Do not print rows of customer, financial or health data to see what they are. Never open secret files at all: keys, `.env` files, password lists, tokens. Listing a secret file's keys, or reading its first line, still opens it. A recursive search (`grep -r`, or a search tool run over a folder) opens every file it passes, even when nothing matches. Exclude secret files from it by name, or search only the file types you need. Hashing or diffing every file to find duplicates reads each one too, so exclude secret files there as well. Name them in the plan by path, so the person knows they exist and that you left them alone.

## The plan lives in a file

Chat scrolls away, and the next session never sees it. Write the plan into `PLAN.md` at the project's root, or update the one that is there.

A plan holds the goal, what is out of scope, the facts found while inspecting, and a table of steps:

| # | Step | Done when | Status |
|---|---|---|---|
| 1 | Back up the data file | a dated copy exists and its checksum matches | todo |
| 2 | Read the old records into the new store | a test that failed first now passes on a copy | todo |
| 3 | Switch the app to the new store **(ask)** | after a restart, the app lists every old record | todo |

A good "done when" can be checked by someone else: "the import test passes", not "import works". Mark a step that needs a yes with **(ask)**. Choices the person made, and choices you made that they should know, go into `DECISIONS.md`.

Load `references/plan.md` when writing or changing a plan, or when unsure what to decide alone.

## One step per run

A step is small enough to finish and prove in one session. Do one, then stop. When the person asks for several steps or the whole plan, do them in order, and still stop at every gate.

Doing the whole plan in one turn leaves the person no point to stop it, and leaves no evidence per part. It also hides which part broke when something does.

When you pick up existing work, start by reading the project's rules, `MEMORY.md`, `PLAN.md`, the last entries of `BUILD-LOG.md` and the version control status. The next step is the first one not done.

## Tests first

For a step that changes code: write the test the "done when" describes, run it, and see it fail for the reason you expect. Then write the code, run the whole suite, and tidy up.

A test written after the code tends to check what the code does, not what it should do. Seeing it fail first proves it can catch the bug. If the project has no tests yet, the first step is a test command that runs.

Load `references/build.md` for the start of a run, ticking a step, shared checkouts and handing work to other agents.

## Evidence, not claims

"All tests pass" is a claim. The command and the last lines of its output are evidence.

Every ticked step and every report carries the command that ran and what it printed. Something you did not run, or could not check, is reported in those words. Never round a partial result up to done.

## Memory

The plan says what to do, and the log says what ran. `MEMORY.md` keeps what the next session must know and could not work out from either: what failed and why, where the direction changed, and the traps that cost time. Without it, a new session repeats the same failed attempt with the same confidence.

Write an entry at the moment it happens, not at the end, because the end may never come:
- an attempt fails for a reason that is not obvious, before you try something else;
- the person changes the goal, the scope or the approach;
- a fact took real digging to find, or the code hides it;
- the person corrects how you work on this project;
- the conversation grows long or is about to be summarized, so nothing in flight is lost.

Each entry is one fact, dated, with why it matters and what to do about it. Keep the file short and true: when an entry stops being true, rewrite or remove it. Before trying an approach, check what already failed.

A summary of a long conversation is a lossy copy. After one, or after any restart, read `MEMORY.md`, the plan and the log before acting. Where the summary and the files disagree, trust the files and check.

Load `references/memory.md` for the entry format, what stays out, and what to save before a summary.

## Order

Each thing has one home. A project lives in one folder, under one root, with one name; look-alike copies are compared and settled, not left side by side. Every project carries the same small set of files, so any agent finds its way in. Their templates are in `assets/`: copy them into a new project, or one that lacks them, and fill them in.

Apply this layout and these files when the person wants them or the project already follows them. Otherwise keep the project's own conventions. Never rename a folder or rewrite a rules file without a yes.

The skill's `scripts/check.py` proves a workspace follows the standard. Give it its full path: `python3 <skill folder>/scripts/check.py --project <folder>` for one project, or `<root>` for all of them. It reads only names, each `project.yaml`, `.gitignore` and the version control index, and it never opens a secret file. Gaps in the standard are warnings; a secret left unignored or tracked is an error and exits with 1. With `--strict`, gaps in the standard are errors too.

Load `references/order.md` when organizing files or projects, starting a project, or moving anything.

## Safety

Read-only is the default. Anything that deletes, moves data, touches a live or shared system, or leaves the machine needs a yes. Secrets are never read, printed or committed.

Load `references/safety.md` before any deletion, any move of data, any work near secrets or shared storage, and anything that sends, publishes or deploys.

## Before you finish

When the loop ran, copy this list into your reply and tick it, each box with its evidence:

- [ ] The person confirmed the plan's details before the first change.
- [ ] Nothing was moved, renamed or deleted without a yes to that exact list.
- [ ] `PLAN.md` is current: this step ticked, with its evidence.
- [ ] For code, the new test was seen failing first, then the whole suite passed.
- [ ] No secret file was opened, by a search or a hash either, and no private rows were printed.
- [ ] Decisions made during the step are in `DECISIONS.md`.
- [ ] What failed, what changed direction and what took digging is in `MEMORY.md`.
- [ ] `scripts/check.py` reports no errors for the project, or each one is in the plan.
- [ ] The run stopped after one step, or at the first gate.

## Reporting

End every run with a short report in this order:

1. **Done:** the step, in one line.
2. **Evidence:** the commands that ran and their key output.
3. **Waiting for you:** each question or approval, with your recommendation.
4. **Not verified:** what you could not run or check, and why.
5. **Next:** the next step of the plan.

# Order

## Choose a home

Choose one root for all projects with the person, such as `~/projects`.
Put category folders under that root and one folder per project under a category.
Use the shape `<root>/<category>/<project>` so each project has one home.
The person chooses the categories, such as `web`, `tools`, `data`, `games` and `archive`.
If none fits a project, ask the person before choosing a category.

Use lowercase letters, digits and single hyphens for category and project names.
These names sort, type and work in scripts without quoting.

## Settle look-alikes

Keep one home per thing, so the next reader knows which version is real.
Do not leave siblings named with `copy`, `final`, `v2` or `old`.
Compare look-alike copies by content, using a diff or checksums, leaving secret files out of both.
Compare dates and identify which copy has the version history.
Show the comparison and let the person choose the real one.
Put the others in a holding folder or `archive`, with a yes to the exact moves.
Never send them straight to deletion.

## Project files

Every project has `README.md` and `project.yaml`.
Use `README.md` to say what the project is, how to run it and how to test it.
An `idea` project needs only those two files, though it may hold a plan.
An `active`, `paused` or `done` project also has the five files below.

- `PLAN.md` holds the goal, scope, facts and the table `| # | Step | Done when | Status |`.
- `BUILD-LOG.md` is append-only: one entry per run with date, step, what ran, evidence and what is next.
- `DECISIONS.md` holds numbered decisions and their reasons.
- `AGENTS.md` holds rules for any agent: the test command, what needs a yes here and what is off limits.
- `MEMORY.md` holds failures and why, direction changes, traps and the person's preferences; short, current and read every run (see `memory.md`).

Templates for all seven files are in the skill's `assets/` folder; copy them when a project starts or lacks one.
If an agent reads another rules file name that does not exist yet, create it as a one-line pointer to `AGENTS.md`.
Keep a project's existing rules; never replace an existing rules file without a yes.
An `archived` project lives in the `archive` category, with its files kept as they were.

## Manifest

Write `project.yaml` as flat `key: value` lines, with no nesting or lists.
That shape lets any tool read it without a YAML library.
Keep the keys in the order shown below.

```yaml
name: notes
category: tools
status: active
summary: Keep short notes
test: none
```

The `name` matches the project folder and `category` matches its parent folder.
The `status` is `idea`, `active`, `paused`, `done` or `archived`.
The `summary` is one line.
The `test` is the command that runs the tests, or `none`.

## Version control

Make every active project a repository so its history can explain changes.
Cover `.env` files and keys in `.gitignore`.
Never commit secrets, even ones that look like examples.

## Shared storage

Keep a map in `README.md` at the root of each network share, shared drive or server folder.
Say what lives in each top folder and who or what writes there.
A writer may be an app, a sync job or a scheduled task.
Name what must never move, including databases and folders a live process writes into.
Say where backups go, so they remain discoverable.
Read the map before changing anything on shared storage.
Update the map in the same step as the change.

## Move with care

Inventory what is there and compare look-alikes before planning a move.
Find dependents: scripts, backup lists, scheduled jobs, links, app settings, imports and docs.
List any place you could not search, since it may hide a dependent.
Plan each move with its dependents and show the person the source and destination.
Get a yes to the exact list before moving or renaming data.
Run a dry run that prints what would happen before making the move.
Move one item or one small batch per step so a failure stays contained.

If the folder holds secret files, name them in the plan and get a yes for how they move.
On the same disk, use a rename.
Across disks, copy first and verify sizes and checksums, leaving secret files out of the checksums.
Remove the original only after a yes to that exact removal.
Leave a link or note where something may still look for the old path.
Update dependents and the map in the same step.
Check that dependents still work, for example by running the script or listing the backup.
Never move a database or a folder a live process writes into; work on a verified copy instead.

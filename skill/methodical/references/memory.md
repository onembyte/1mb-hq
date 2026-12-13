# Memory

## Give each file one job

Keep the plan in `PLAN.md` to say what to do.
Keep the log in `BUILD-LOG.md` to say what ran; it is long and append-only.
Keep choices and their reasons permanently in `DECISIONS.md`.
Keep what a newcomer needs now in the memory, `MEMORY.md`, when the other files cannot explain it.
Keep the memory short and current, and read it at the start of every run.
Point to a decision or log entry instead of repeating it, so there is one account to maintain.

## Lay out entries

Use the five sections below in this order, so a reader can scan the right one.
Write one bullet per entry, with a bold date and short title, what happened, why and what to do.
Mark certainty as in `plan.md`: V for verified, R for reported and U for unknown.
Keep evidence beside the mark, so a reader can distinguish a fact from a report or an open question.

```markdown
# Memory

## Failed
- **2026-03-04, the import in one transaction.** It stopped after 30 seconds and rolled back. The host ends
  longer transactions (V: its log says so). Import in batches of 1,000; retry one transaction only if that
  limit changes.

## Direction
- **2026-03-10, a local file instead of a server (D-004).** The person dropped the server to keep costs at
  zero. Steps 6 to 8 of the plan are dropped; nothing that needs a server comes back without a new decision.

## Gotchas
- **2026-03-12, the test runner prints a cache warning.** It is harmless (V: the suite still passes). Ignore it;
  do not try to fix it inside this project.

## Preferences
- **2026-03-05, reports in Spanish.** The person reads reports in Spanish and code comments in English.

## Pointers
- **2026-03-06, the real data.** It lives on the shared drive, not in the project; see the map at its root.
```

## Write at the moment

Write as soon as something happens, because a crash, timeout or summary may end the session first.
When an attempt fails for a reason that is not obvious, write a `Failed` entry before trying anything else.
When the person changes the goal, scope or approach, write a `Direction` entry and follow the direction change steps below.
When a fact took real digging or the code hides it, write a `Gotchas` or `Pointers` entry.
When the person corrects how you work, write a `Preferences` entry in their words where possible.
When the conversation grows long or a summary is near, make the save point below.

## Keep out what belongs elsewhere

Leave out what the code, version history, the plan, the decisions or the log already says; point to it instead.
Leave out secrets and private data, because the rules in `safety.md` apply to the memory too.
Do not write guesses without a certainty mark, because a later reader could take them as facts.
Leave out the story of the session and step states; the plan already shows each step's status.

## Make a save point

Before a summary or the end of a session, save what is in flight for a reader without the conversation.
Save at the end of each step, and again whenever the conversation grows long or a summary is near.
Write the idea being tested, the attempt half done, the open question and the next thing to try.
Remove in-flight entries once settled, so they do not mislead a later reader.

## Resume after a summary or restart

A summary is a lossy copy: it can drop a failure or call a step done when it is not.
Read the memory, the plan and the log before acting after a summary or restart.
Where a summary and the files disagree, trust the files, then check the real state.
Run the tests and read version control status, so the next action rests on evidence.

## Change direction

Record the decision in `DECISIONS.md` and add a `Direction` entry pointing to it, so the reason remains findable.
Mark steps that no longer apply as `dropped: D-00N` in the plan instead of deleting them.
Rewrite or remove memory entries the change made false, so the memory stays true.

## Keep it sharp

Keep about 30 entries or 100 lines at most, so the memory stays quick to read.
When it grows past either limit, remove entries no longer true and merge those that say the same thing.
Keep a `Failed` entry as long as someone could try that thing again, so the failure is not repeated.
Fix a wrong entry as soon as you see it, because it is worse than no entry.

## Check before a fix

Read the memory at the start of every run and check `## Failed` again before trying a fix.
If the same idea is there, retry it only when what made it fail has changed, and say what changed.

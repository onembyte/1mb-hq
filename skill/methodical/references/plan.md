# Plan

Sections: inspect first, mark certainty, clarify and confirm, write the plan, make steps checkable, mark gates, record decisions, choose and revise.

## Inspect first

Inspect read-only before proposing changes, so the plan describes what exists.
List the tree, sizes, dates and types.
Read existing plans and rules, then inspect version control state and recent history.
Find the tests and how they run, and trace what depends on what.
Survey private data by counts and names only; see `safety.md` for the limits.
Record places you could not inspect, since they may contain a dependency.

## Mark certainty

Give each fact a marker so a report is not mistaken for proof.
Use **V** for verified: you read it or ran it yourself.
Use **R** for reported: a document, the person or a comment says it.
Use **U** for unknown: the answer has not been established.
A plan built on a reported fact can fail where nobody looked.
Turn unknowns into the first steps or questions, so they are resolved early.
Keep the source or evidence beside each fact.

## Clarify and confirm

Ask after inspecting, so no question asks what the files already show.
Ask only what would change the plan: the scope, what done looks like, names, what to keep, limits, and who depends on it.
Number the questions, five at most, and give each your recommendation and the default you would take.
Keep later questions for the steps they belong to, so the person is not asked everything at once.
When an answer changes the plan's shape, ask before writing it; otherwise list your defaults under Facts, marked U.

Before the first change, confirm the details in one message:
- what will be built or changed, with names, paths and formats;
- what will not be touched;
- the assumptions still open;
- the first step, its done when, and the gates after it.

Wait for a yes to those details, because a yes to a vague summary confirms nothing.
Ask again when an answer is unclear or conflicts with a fact, when a new fact changes the plan, or when the next action goes past what was confirmed.
Record each answer that settles a choice in `DECISIONS.md`, so it is not asked twice.

## Write the plan

Write the plan in `PLAN.md` at the project root, where the next session can find it.
Under Goal, write one or two sentences in the person's words.
Under Out of scope, name what the work leaves out.
Under Facts, list the marked facts; under Steps, use the table.
List each risk and the step that handles it under Risks.
Put unresolved choices under Questions for the person.

```markdown
# Plan
## Goal
Keep notes after a restart.
## Out of scope
Sharing notes.
## Facts
- U: The storage format is unknown.
## Steps
| # | Step | Done when | Status |
|---|---|---|---|
| 1 | Inspect storage | the format is recorded | todo |
## Risks
- Unknown format: step 1.
## Questions for the person
- Which storage location should stay?
```

Confirm the plan's details with the person, as above, then stop before the first change.
The first change waits for the person's answer, even when the request sounds like a go-ahead.

## Make steps checkable

Make each step small enough for one session, so its result can be checked independently.
Check the riskiest unknown early and put a backup before any change to data.
Make each done when observable, specific and checkable by someone else.

Good: "the suite passes, including `test_notes_survive_restart`".
Bad: "import works".
Good: "a dated copy exists and its checksum matches".
Bad: "backed up".
The good checks name evidence that another reader can inspect.

Use `todo` for a step not started and `doing` for one in progress.
Use `done YYYY-MM-DD` only when the evidence is in the log.
Use `blocked: reason` when a step cannot proceed, and `dropped: D-00N` when a decision removed it; keep it in the table.

## Mark gates

Mark a step **(ask)** when it deletes, moves data or touches a live or shared system.
Also mark it when it installs, spends money or sends anything off the machine.
Stop before a gate and ask the person, showing the exact action and its scope.
A yes covers that step only; a new risk or item needs another question.
Before a gate, read `DECISIONS.md` for an answer to it, such as one a project board wrote.
There, an approval is the yes for that step only; a disapproval means the step is not done; a written answer is the person's instruction for it.
The newest entry for a step supersedes the earlier ones.

## Record decisions

Put numbered entries such as `D-001` in `DECISIONS.md`, so future sessions know why a choice was made.
Record who decided and when, what was chosen, why, and what was rejected.
When a decision changes, add a new entry that supersedes the old one and keep the old entry.
This prevents the next session from reopening a settled question without its reason.

```markdown
## D-001: Store notes locally
- Who and when: the person, 2026-01-10
- What: keep notes in one local file.
- Why: it is easy to back up.
- Rejected: a shared store, because sharing is out of scope.
```

## Choose and revise

Decide reversible technical details alone, such as a helper's name or a test layout.
Record a technical decision if its reason matters later.
Ask about names and layouts the person will live with, and what to keep or remove.
Also ask about costly or irreversible choices and other choices the person has a stake in.
Offer a recommendation and its trade-off with each question, so the person can decide.

When a step shows the plan is wrong, stop and propose the change with its reason.
Record the decision and add a `Direction` entry to the memory (see `memory.md`); seek a yes for any new gate before continuing.
Never rewrite steps already done; append the change and mark its status.

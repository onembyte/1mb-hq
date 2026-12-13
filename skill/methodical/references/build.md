# Build

## Start a run

Read the project's rules (`AGENTS.md`, or the rules file it already uses), `MEMORY.md`, the plan and the last log entries before choosing work.
Inspect version control status and recent history to see what changed between runs.
Run the tests to establish the starting state, and record failures already present.
Take the first step not done, so work follows the plan's order.
If it is a gate, stop and ask the person before acting.

## One step

Do one step per run, then stop and report.
When the person asks for several steps or the whole plan, do them in order, and still stop at every gate.
Each step gives the person a point to stop, steer or check.
A failure stays small and named, so the next run can find it.
Keep work within the step's scope and note anything that needs a later step.

## Test first

For code, write a test from the step's done when before writing the implementation.
Run the test and see it fail for the expected reason.
An import error or a typo does not prove that the test catches the intended behavior.
Fix the test setup and run it again until the expected failure is visible.
Write the least code that makes the test pass.
Run the whole suite, then tidy with the suite green.
Keep the commands and key output as evidence of the sequence.

For data changes, test on a copy or on invented data of the same shape.
For a step without code, such as a move or setting, use the done when check as the test.
Run that check before the change and see it fail, then run it after and see it pass.
If a check cannot safely run before the change, record that limit and ask how to proceed.

## Prove done

Tick a step only when its done when is fully true and its evidence is shown.
A partly done step stays `doing`; write what remains in the log.
A helper's or a tool's summary is not enough to tick a step.
Inspect the result and run the named check yourself, so the evidence supports the tick.
If the check fails, leave the step open and report the failure.

## Record the run

Append one log entry for the run with its date and step.
Include commands and key output, decisions and what is next.
Add memory entries for anything the next session must know, so it can continue with the right context.
Update the step's status in the plan and put evidence for a completed step in the log.
In a repository, make one local commit per step, with a message saying what changed and why.
Stage files by name so unrelated work stays out of the commit.

## Share a checkout

Other agents or people may work in the same folder at the same time.
Check status before committing and stage only your own files.
Changes you did not make are not yours to commit or revert.
Never rewrite a shared log or plan whole: append, or edit only your lines.
If another change affects your step, inspect it and resolve the overlap with the person.

## Hand work off

Decide the approach before handing work to another agent or tool.
Write the failing tests and a brief before the handoff, so the intended result is clear.
Give the goal, files, done when and what not to touch in the brief.
Let the helper work in a separate copy, such as a branch or a worktree.
Read every line of its diff and run the suites yourself.
Its report is not evidence that the step is done.
Record the checks and their output in the log before ticking the step.

## Use checkpoints

Keep slow, paid or outward work for the end of a phase or a gate.
A push, a deploy and a long remote job are examples of checkpoint work.
Build and test locally in between, so failures are found before costly work.
A checkpoint still needs a yes for any action that requires one.

## Stop on failure

When a step fails, stop and record what ran and what failed.
When the reason is not obvious, write a `Failed` entry in the memory before trying anything else, so the cause is not lost.
Keep the command, key output and any remaining work in the log.
Do not retry the same thing blind, because a repeat may hide or worsen the cause.
Investigate the evidence before proposing the next action.
If the cause is in the plan, propose a change as described in `plan.md`.
Keep the failed step open until its done when is fully met.

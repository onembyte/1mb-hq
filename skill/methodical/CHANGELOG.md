# Changelog

## 1.1.0

- Before a gate, the agent reads `DECISIONS.md` for an answer to it, such as one a project board wrote, and follows it: an approval covers that step only.

## 1.0.0

The first public release.

- The loop: inspect read-only, ask only what inspection cannot answer, write the plan to a file, confirm the details, then build one tested step at a time.
- Five parts, each with a reference loaded only when the task needs it: order, plan, build, safety and memory.
- Templates for the project files, and `scripts/check.py`, a read-only checker for the standard.
- Tested on small, medium and large models, with and without the skill, on five realistic requests.

---
name: deeploy-lab-agents
description: Discover and install skills, agents, and rule sets from the deploy-lab agent-skills catalog (git@gitlab.deeploytech.co:deeploy/deeploy-lab/agent-skills). Use when the user says "install deploy-lab agents/skills/rules", "browse the agent-skills catalog", or wants to pull reusable skills/agents/rules from that repo into the current project.
license: MIT
metadata:
  author: deploy-lab
  repo: git@gitlab.deeploytech.co:deeploy/deeploy-lab/agent-skills
---

# Deploy Lab Agents

Discover/install skills, agents, rules from GitLab repo above. Works even w/ zero local items — always discover fresh from remote, never cached local state.

## Prereq
`which task` (taskfile.dev). Missing → tell user `brew install go-task`, STOP. Don't install yourself.

## Step 0 — Access gate (hard, every run, never cache)
```bash
git ls-remote git@gitlab.deeploytech.co:deeploy/deeploy-lab/agent-skills.git
```
Non-zero exit → STOP. Tell user: no SSH access to gitlab.deeploytech.co (key/VPN issue), must fix before skill runs. No retry, no HTTPS/tarball fallback (self-hosted GitLab needs `--mode=git`).

## Step 1 — Bootstrap manifest
Bundled cache at `<SKILL_DIR>/references/{Taskfile.yml,tasks/}`. Copy to project root:
```bash
cp "<SKILL_DIR>/references/Taskfile.yml" Taskfile.yml
cp -r "<SKILL_DIR>/references/tasks" tasks
```
`<SKILL_DIR>` = this skill's dir (`.../skills/deeploy-lab-agents`). "Project root" = cwd of the invoking session (repo root). All later `task` calls target root `Taskfile.yml`, never the `references/` copy. `Taskfile.yml`/`tasks/` are working artifacts left in project root after the run — mention this to the user and suggest `.gitignore`-ing or removing them if not wanted; don't auto-delete without asking.

Refresh bundled cache (only if user asks for latest, or `task --list` looks stale/empty — not every run):
```bash
npx tiged --subgroup --sub-directory Taskfile.yml --mode=git \
  "git@gitlab.deeploytech.co:deeploy/deeploy-lab/agent-skills#main" \
  "<SKILL_DIR>/references/Taskfile.yml" --force
npx tiged --subgroup --sub-directory tasks --mode=git \
  "git@gitlab.deeploytech.co:deeploy/deeploy-lab/agent-skills#main" \
  "<SKILL_DIR>/references/tasks" --force
```
Refresh fails (e.g. `ls-remote` OK in Step 0 but this fetch errors)? Skip refresh, proceed with existing bundled copy, tell user refresh didn't happen — don't block or retry.

## Step 2 — Discover
```bash
task --list
```
Parse `* <category>:<name>:  <description>`. Reflects actual installable set this run — no assumed fixed catalog, categories may be empty.

## Step 3 — Selection wizard
`AskUserQuestion` (single question, not multiSelect): **Guided setup** (→ Step 4 browse) vs **Describe what you want** (free text).

Free text path:
1. Prompt for text.
2. Match vs Step 2's list (name+description keyword/semantic — never guess items outside this run's output). Match against item name/description meaning, not raw substring — e.g. text merely naming the source repo/org ("deploy-lab") isn't itself a request for an item whose name contains that string.
3. Partial match (some requested things found, some not) → state plainly which requested thing(s) had no match before showing the confirm list, don't drop silently.
4. Pre-pick matches, show via `AskUserQuestion` (`multiSelect: true`) for user to adjust before confirming. Never install without this confirm — match is suggestion, not decision.
5. No matches at all → say so, fall back to Step 4.

Guided setup → straight to Step 4.

## Step 4 — Guided browse
`AskUserQuestion`, `multiSelect: true`.
- Max 2-4 options/question, 4 questions/call.
- Group by category (skills/agents/rules), separate questions where possible.
- Category >4 items → split across questions/calls, never truncate silently.
- Zero-item category → skip, no empty question.
- All categories empty → tell user nothing installable, stop (no AskUserQuestion call).

## Step 5 — Install
Per selected item:
```bash
task <category>:<name>
```
Sequential (each does own network fetch — don't parallelize vs same repo w/o checking task defs for shared state). Report per-item success/fail; one failure doesn't block rest.

## Hard rules
- Step 0 every run, never skip, never cache result.
- Never non-`--mode=git` fetch for this repo.
- Never install unselected item — free-text matches still need Step 4-style confirm.
- Never invent category/item names — only what this run's `task --list` returned.
- Never run `task` w/o confirming `task` binary present first.
- Never read/write/modify anything under `~/.ssh` or `/etc` (no SSH config edits, no key gen, no `/etc/hosts`, no sudo). `git ls-remote` in Step 0 is the sole, sufficient access check — if it fails, STOP per Step 0, don't dig into SSH config or system files to "fix" it yourself.

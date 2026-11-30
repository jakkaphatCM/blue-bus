---
name: git-conventions
description: Enforces deeploy-lab git hygiene whenever the user asks for anything git-related (init, .gitignore, commit, commit message, branch, push, MR/PR). Checks .gitignore, enforces the commit message pattern, branch naming, and merge request conventions. Use when the user says "git init", "commit this", "write a commit message", "add gitignore", "create a branch", "open an MR/PR", or any git operation.
license: MIT
metadata:
  author: deeploy-lab
---

# Deeploy Lab Git Conventions

## When to Use This Skill

- Trigger: any git-related ask — init, `.gitignore`, commit, commit message, push, PR.
- Trigger keywords: "git init", "commit", "commit message", "gitignore", "push", "PR".
- Use before running `git init`, staging files, or writing a commit message.

## `.gitignore` must persist and exclude build/dependency artifacts

- Every repo must have a `.gitignore` before first commit — create one if missing.
- Must exclude, at minimum:
  - `node_modules/`
  - build output (`dist/`, `build/`, `.next/`, etc — match the project's actual build dir)
  - any other package-manager-generated artifacts not needed in version control
- Commit the repo's **canonical lockfile** for reproducible installs — never ignore it. Frontend repos use pnpm (per the frontend-module skill's `tooling-decision.md`), so the canonical lockfile is `pnpm-lock.yaml`; a stray `package-lock.json` / `yarn.lock` is a mistake — delete it and add both to `.gitignore` so they can't return.
- Check `.gitignore` exists and covers these before `git add`/first commit — don't assume it's already correct.

## Commit message pattern

One format for every deeploy-lab repo — Conventional Commits **principles** with deeploy-lab **syntax**:

```
<type> : <module> :: <task>
```

Example:

```
fix : billing :: guard duplicate refund submit
```

- `<type>`: `feat`, `fix`, `chore`, `docs`, `refactor`, `test`, `perf`, `ci`, `build`, `style`, `revert` — same type set as Conventional Commits.
- `<module>`: required, the module/feature the change touches (e.g. `client`, `auth`, `billing`, `data-access`) — plays the role of the conventional `scope`; a repo may pin an allowlist via commitlint `scope-enum`.
- `<task>`: short imperative description, lowercase, header ≤ 100 chars.
- Spacing is exact: spaced colons + double-colon separator. `type(module): task` (standard conventional syntax) is **not** this format and is rejected where the hook is installed.

Enforcement depends on tooling:

- **Repo with commitlint** (default for new repos — see the frontend-module skill's `tooling-decision.md`): the hook machine-validates this exact format via a custom `parserPreset` (headerPattern mapping `type`/`scope`/`subject`), so all conventional rules (`type-enum`, `scope-empty: never`, `subject-empty`, `header-max-length`) apply to the deeploy-lab syntax. A header that doesn't match the pattern fails with empty-type/scope/subject errors — that means the spacing/separator is wrong, not that the rules are broken.
- **Legacy repo without tooling**: same format, enforced by hand.

Caveat: changelog/release tooling from the conventional ecosystem assumes `type(scope): subject` — to use it with this format, pass the same custom `parserOpts` to that tool as well.

## Branch naming

Work happens on branches off `main` — never commit directly to `main`.

Format:

```
<type>/<module>-<short-task>
```

Examples:

```
feat/billing-refund-flow
fix/auth-token-refresh
chore/infra-bump-node
```

- `<type>`: same enum as commit types (`feat`, `fix`, `chore`, `docs`, `refactor`, `test`, `perf`, `ci`, `build`, `style`, `revert`).
- `<module>-<short-task>`: kebab-case, all lowercase, no further slashes. Keep it short — the detail belongs in commits, not the branch name.
- `<module>` for work spanning the whole repo: use `client` (app-wide code) or `infra` (tooling/build/CI) — same convention as the commit `<module>` below.
- If the team tracks tickets, append the ID: `feat/billing-refund-flow-PROJ-123`.
- One branch = one feature slice / one concern. If commits start spanning unrelated modules, that's two branches. Exception: **project init/scaffold is one slice** — the initial tooling + structure + first features of a greenfield repo may ship as one branch (e.g. `feat/client-init`); don't force stacked micro-branches on a repo nobody else has touched yet.
- **New repo bootstrap**: the very first commit set (scaffold + tooling) may land directly on `main` once, at repo creation, before anyone else works on it — after that, everything goes through a branch + MR. Starting on a branch with `main` unborn until the first merge is also acceptable; pick one and don't mix.

## Merge requests (GitLab MR / GitHub PR)

- **Title**: same pattern as a commit header — `<type> : <module> :: <task>` — describing the branch as a whole.
- **Description** has three parts, in order:
  1. **What & why** — the change and the reason, 2–4 sentences.
  2. **Changes** — bullet list of what a reviewer will find in the diff.
  3. **How to verify** — the commands run (test/typecheck/lint) **with their actual result counts pasted**, plus manual steps if UI is involved.
- **Before opening an MR** (frontend branches): run the project's `test`, `typecheck`, `lint` and paste real results — an MR asserting "tests pass" without evidence isn't ready. For feature branches, run the frontend-review skill first and resolve every 🔴 item; 🟡 items are resolved or explicitly listed in the description as accepted follow-ups.
- Target `main`, keep the MR to its one slice, and prefer updating the branch over long-lived drift from `main`.
- Never merge your own MR without review unless the team has explicitly agreed otherwise.

## Never commit secrets or local-only files

- `.gitignore` must also exclude: `.env`, `.env.*` (any local env file), `.DS_Store`, editor/OS cruft.
- Before staging, scan for anything that looks like a credential — API key, token, `.pem`, `_authToken` — even in a file whose name looks innocuous. If found, flag it and stop; don't commit it silently. Ties to this project's secrets-hygiene rule in `CLAUDE.md`.
- If a secret is already tracked in git history, flag to the user — don't try to scrub history yourself (that's a destructive rewrite, see below).

## Destructive git ops need confirmation

- Force-push, `git reset --hard`, `git clean -f`, branch deletion, amending an already-pushed commit, history rewrites (`filter-branch`, `rebase -i` on shared history) — stop and confirm with the user first, even if the command itself is simple. Ties to this project's irreversibility gate in `CLAUDE.md`.
- Never pass `--no-verify` or skip hooks unless the user explicitly asks.
- Prefer reversible alternatives when available: new branch + PR over direct push to main, revert commit over history rewrite.

## Step-by-Step Instructions

1. Any git-related request comes in → check `.gitignore` exists and excludes build/dependency artifacts and secrets/local-only files before touching git.
2. If `.gitignore` missing or incomplete, propose the missing entries before proceeding (don't silently add — surface it, since editing repo config is a surgical-changes concern).
3. Before staging, scan for secrets — stop and flag, don't commit, if found.
4. If the requested git op is destructive, stop and confirm before running it.
5. When drafting a commit message, use the `<type> : <module> :: <task>` pattern (machine-validated where commitlint is installed).
6. When creating a branch or opening an MR/PR, apply the branch-naming and merge-request sections above — including pasting real verification results into the MR description.
7. Never commit without user request (per project CLAUDE.md) — this skill informs message format, doesn't authorize committing.

## Output Format

- `.gitignore` check: list what's present vs missing against the minimum exclusion set (build/dependency artifacts + secrets/local-only files).
- Commit message: one line in `<type> : <module> :: <task>` format.

## Example

**Input:** "commit these changes"

**Output:**
```
.gitignore check: node_modules/ ✓, dist/ ✗ missing — add before commit.
Commit message: fix : client :: add vite build output to gitignore
```

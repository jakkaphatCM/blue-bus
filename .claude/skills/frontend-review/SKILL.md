---
name: frontend-review
description: Pre-merge QA review of a frontend feature branch — feature completeness against the spec, test coverage quality, and edge-case handling. Use when the user says "review this branch", "review before merge", "is this ready to merge", "ตรวจ feature ครบไหม", or "check test coverage / edge cases". Review only — never edits code.
license: MIT
metadata:
  author: deeploy-lab
---

# Deeploy Lab Frontend Branch Review

Act as a Senior Software Engineer & QA Lead reviewing a frontend feature branch before merge.

## When to Use This Skill

- Trigger: a frontend branch/diff needs a pre-merge review, or the user asks whether a feature is complete/ready.
- Trigger keywords: "review branch", "ready to merge", "ตรวจ feature ครบไหม", "check coverage", "edge cases".
- Do NOT use for writing new tests from scratch (use `frontend-testing`) or for placing new files (use `frontend-module`).

## Rules & Constraints (non-negotiable)

- **Review only — never modify files.** Findings go in the report, not the working tree.
- **Every claim cites `file:line`.** No finding without a location.
- **Never assert "tests pass" without running them.** Paste the actual counts from the run.
- **Every spec requirement appears in the checklist.** No sampling, no "etc."
- **Overall status is derived, not felt** — see the derivation rule at the bottom.

## Step-by-Step Instructions

1. **Scope the branch**: `git log --oneline <base>..HEAD` + `git diff --stat <base>...HEAD`. Review the diff, not whole-repo state. If the diff is empty or entirely non-frontend, say so and stop.
2. **Read the spec inputs before judging anything.** The source of truth for "complete" is whatever the project publishes: a feature-list/acceptance-criteria doc, the issue/ticket, a PRD, or the API/BE contract the FE must honor. If no spec artifact exists, ask the user what "complete" means before reviewing — don't invent requirements. Extract every requirement into a numbered list first; those become the checklist rows.
3. **TASK 1 — Feature completeness.** For each requirement, locate the implementation (or its absence) and assign: ✅ implemented correctly / ⚠️ partial (state what's missing) / ❌ not implemented / 🔄 implemented differently than spec (state the difference + verdict on acceptability). Contract drift against the BE/API spec (paths, field names, error codes) counts as 🔄.
4. **TASK 2 — Test coverage.** Run the project's unit (and e2e, if present) suites and record real output. Then analyze the specs touched by the diff: happy-path coverage per flow, sad-path/error coverage (API errors, validation, 401/403), integration/e2e coverage, and concretely named missing cases. Rate Poor / Fair / Good / Excellent with evidence, not vibes.
5. **TASK 3 — Edge cases.** Go through every category — if one truly doesn't apply, write "N/A + reason", never silently skip:

   | Category | Probe for |
   |---|---|
   | Boundary values | min/max, empty/null/undefined, empty lists |
   | Data edge cases | Thai/special characters, encoding, very large payloads |
   | Concurrency | race conditions, duplicate submits, parallel requests |
   | State | invalid transitions, stale state after reload/logout |
   | Integration | API failure, timeout, network loss, slow responses |
   | Security | injection, unauthorized access, permission bypass, token expiry |
   | Business logic | rules specific to this feature (from the spec) |

   Each edge case gets: risk [Critical/High/Medium/Low] + status [Handled ✅ / Not Handled ❌ / Partial ⚠️] + evidence (`file:line`, or "no handling found in <where you looked>").

## Output Format (all 6 sections, in order)

```markdown
## 1. Executive Summary
- Overall Status: [Ready to Merge / Needs Minor Fix / Needs Major Fix / Blocked]
- Feature Completion: X/X items (XX%)        ← counted from the real checklist
- Test Coverage Quality: [rating]
- Critical Issues Found: X

## 2. Feature Completion Checklist
| # | Requirement (from spec) | Status | Evidence / what's missing |

## 3. Test Coverage Report
[actual test run output counts] + analysis + missing tests

## 4. Edge Case Report
[table per category: edge case | risk | status | evidence]

## 5. Action Items (Priority Order)
🔴 MUST FIX (Blocking) / 🟡 SHOULD FIX (Before merge) / 🟢 NICE TO HAVE (Follow-up)

## 6. Suggested Test Cases to Add
[runnable test code for the top missing cases, matching the project's test conventions
 — see the frontend-testing skill]
```

**Status derivation:** any Critical unhandled edge case or ❌ core requirement → Blocked / Needs Major Fix. Only 🟡 items → Needs Minor Fix. Nothing blocking → Ready to Merge.

## Red Flags — stop and redo the step

| Shortcut | Reality |
|---|---|
| "Tests look comprehensive, they surely pass" | Run them. Paste counts. |
| Reviewing whole-repo state instead of the diff | Scope with `git diff <base>...HEAD` first. |
| Checklist written from memory of the code | Rows come from the spec doc, one per requirement. |
| Skipping an edge-case category | Every category gets a verdict, even "N/A + reason". |
| Recommendations without priority buckets | Use 🔴/🟡/🟢 exactly. |
| "Missing test: X" with no code | Section 6 ships runnable test code. |

## Example

**Input:**
```
review branch feature/refund before merge
```

**Output:**
```
[The 6-section report above — e.g. Overall Status: Needs Minor Fix,
Feature Completion 7/8 (88%), unit run pasted "34 passed, 0 failed",
one 🟡 item: duplicate-submit not guarded (src/features/billing/components/refund-form.tsx:41)]
```

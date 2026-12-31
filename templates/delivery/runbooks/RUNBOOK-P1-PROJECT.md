# Runbook P1: {{FILL: outcome}}

| Field | Value |
| --- | --- |
| Format | RB/1.0 |
| Version | 1.0 |
| Date | {{FILL: date as YYYY-MM-DD}} |
| Status | DRAFT |
| Wave | {{FILL: name of this piece of work}} |
| Owner | {{FILL: role that answers for it}} |
| Prepared by | {{FILL: who wrote this}} |
| State tracking | [STATE.md](../STATE.md) |
| Build plan | [SPEC.md](../../docs/SPEC.md) |
| Authority | {{FILL: decision that allows this work}} |

> CLEAR

## Purpose

{{FILL: why this work is done}}

## Rules

- {{FILL: what must always hold}}

## Fixed values

| Name | Value or source | Verify |
| --- | --- | --- |
| {{FILL: name}} | {{FILL: value or where it is kept}} | {{FILL: how to check it}} |

## Entry criteria

- {{FILL: what must be true before work starts}}

## Section A: {{FILL: section name}}

Entry: {{FILL: first condition}}

**P1-A01 [MANUAL] {{FILL: step one title}}.**
Owner: {{FILL: role}}
Requires: None
Approval: {{FILL: role that decides, or None: and why}}
Action: {{FILL: what to do}}
Done when: {{FILL: result anyone can see}}
Evidence: {{FILL: where the proof is kept}}
On failure: {{FILL: safe next action}}
X-urit-approval: Policy

**P1-A02 [MANUAL] {{FILL: step two title}}.**
Owner: {{FILL: role}}
Requires: P1-A01
Approval: {{FILL: role that decides, or None: and why}}
Action: {{FILL: what to do}}
Done when: {{FILL: result anyone can see}}
Evidence: {{FILL: where the proof is kept}}
On failure: {{FILL: safe next action}}
X-urit-approval: Policy

Exit: {{FILL: completion condition}}

## Verification

{{FILL: independent check}}

## Recovery

{{FILL: how to return to safety}}

## Close-out

{{FILL: final records}}

## X-urit

Accepting role: {{FILL: role that accepts the finished work}}

## X-Extensions

| Name | Scope | Required | Gate | Purpose |
| --- | --- | --- | --- | --- |
| X-urit-approval | Step | yes | None | Approval route; text; Role followed by a group name, or Policy; no default |
| X-urit | Runbook | yes | None | Accepting role; text; a group name; no default |

## Revision history

| Version | Date | Author | Change | Review reference |
| --- | --- | --- | --- | --- |
| 1.0 | {{FILL: date}} | {{FILL: author}} | First version | {{FILL: review}} |

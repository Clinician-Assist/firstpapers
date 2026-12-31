# Runbook EV1: Open the swap

| Field | Value |
| --- | --- |
| Format | RB/1.0 |
| Version | 1.0 |
| Date | 2026-12-30 |
| Status | DRAFT |
| Wave | Book swap |
| Owner | Event lead |
| Prepared by | Event lead |
| State tracking | [STATE.md](../STATE.md) |
| Build plan | [SPEC.md](../../docs/SPEC.md) |
| Authority | Hall committee |

> CLEAR

## Purpose

Open the hall safely for up to 40 people.

## Rules

- Nobody enters above the limit.

## Fixed values

| Name | Value or source | Verify |
| --- | --- | --- |
| Limit | 40 people | Hall booking |

## Entry criteria

- The hall is booked.

## Section A: Open the hall

Entry: The entry criteria are met.

**EV1-A01 [MANUAL] Set up.**
Owner: Steward
Requires: EV1-A02
Approval: None: nothing opens yet.
Action: Wheel the route and try the 41st entry.
Done when: All tables are reachable and entry stops at 40.
Evidence: Door sheet.
On failure: Keep the door closed.
X-urit-approval: Policy

**EV1-A02 [MANUAL] Open.**
Owner: Event lead
Requires: EV1-A01
Approval: None: the hall committee agreed the date.
Action: Issue tokens.
Done when: Each visitor has a token.
Evidence: Door count.
On failure: Pause entry and recount.
X-urit-approval: Policy

Exit: The door is open and counted.

## Verification

Compare the door count with the tokens.

## Recovery

Close the door and recount.

## Close-out

Record the count in STATE.md.

## X-urit

Accepting role: Event lead

## X-Extensions

| Name | Scope | Required | Gate | Purpose |
| --- | --- | --- | --- | --- |
| X-urit-approval | Step | yes | None | Approval route; text; Role followed by a group name, or Policy; no default |
| X-urit | Runbook | yes | None | Accepting role; text; a group name; no default |

## Revision history

| Version | Date | Author | Change | Review reference |
| --- | --- | --- | --- | --- |
| 1.0 | 2026-12-30 | Event lead | First version | Hall committee |

# Runbook AU1: Internal audit

| Field | Value |
| --- | --- |
| Format | RB/1.0 |
| Version | 1.3 |
| Date | 2026-12-30 |
| Status | DRAFT |
| Wave | Audit |
| Owner | Lead |
| Prepared by | WREN (Claude) |
| State tracking | [STATE.md](../STATE.md) |
| Build plan | [QUALITY-PLAN.md](../../docs/quality/QUALITY-PLAN.md) |
| Authority | Pending: owner, 2026-12-30, record the plan decision |

> CLEAR

## Purpose

Check that the project followed its own quality plan and that the plan works. The management review is not part of this runbook: the quality plan gives its date.

## Rules

- The Auditor is a person who did none of the work being audited.
- The Auditor changes none of the records being audited, and writes and signs the audit report.
- The details of anything that would help an attacker stay in U R It, from finding to correction. The open report and log hold only a reference, a safe summary, its state and the role that owns it.

## Fixed values

| Name | Value or source | Verify |
| --- | --- | --- |
| What is audited | The release named in STATE.md | The release record |

## Entry criteria

- PK1 is complete.
- An Auditor is named in U R It with their training or credential.

## Section A: Audit

Entry: The entry criteria are met.

**AU1-A01 [MANUAL] Audit the release and the quality plan.**
Owner: Auditor
Requires: None
Approval: None: this step reads and reports.
Action: First write down the release version, its commit, its release record and the versions of the plan and procedures; the audit keeps to those. Check against PROCEDURES.md and QUALITY-PLAN.md at the versions in use for the release, and the parts of ISO 9001 that the plan lists. Choose three stories by risk, file safety and the release files among them, and follow each from request to public file. Check document control, qualifications at the time of the work, outside providers and earlier corrective actions.
Done when: AUDIT.md holds what it was checked against, the scope, date, why the Auditor is independent, what was sampled and why, findings and conclusion.
Evidence: AUDIT.md.
On failure: Say what could not be checked and why.
X-urit-approval: Policy

**AU1-A02 [MANUAL] Answer the findings.**
Owner: Lead
Requires: AU1-A01
Approval: None: this step records and fixes.
Action: Put each finding in NONCONFORMITIES.md with an owner and a date, or its reference and safe summary if its details are restricted. Fix what can be fixed now, and record the check of that fix and whether its cause needs work. The rest stay open there until the fix is shown to work, and each management review reads them.
Done when: Every finding has an owner, a date and an action, or a reason for none.
Evidence: NONCONFORMITIES.md.
On failure: Say which finding has no owner.
X-urit-approval: Policy

Exit: Every finding has an owner.

## Verification

Check that each finding has an owner and a date, and that each restricted record named in the report exists.

## Recovery

A record is corrected by a new entry that names the old one.

## Close-out

Write "Audit: done" with its date in STATE.md, and the date of the next audit.

## X-urit

Accepting role: Lead

## X-Extensions

| Name | Scope | Required | Gate | Purpose |
| --- | --- | --- | --- | --- |
| X-urit-approval | Step | yes | None | Approval route; text; Role followed by a group name, or Policy; no default |
| X-urit | Runbook | yes | None | Accepting role; text; a group name; no default |

## Revision history

| Version | Date | Author | Change | Review reference |
| --- | --- | --- | --- | --- |
| 1.0 | 2026-12-30 | WREN (Claude) | First draft | Round 3, RED |
| 1.1 | 2026-12-30 | WREN (Claude) | What it is checked against; follow-up; review inputs; the Auditor writes the report | Round 4, RED |
| 1.2 | 2026-12-30 | WREN (Claude) | Audit only; restricted details | Round 6, GREEN |
| 1.3 | 2026-12-30 | WREN (Claude) | The subject of the audit is fixed at the start | Small points from round 6 |

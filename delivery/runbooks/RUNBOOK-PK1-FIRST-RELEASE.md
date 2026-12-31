# Runbook PK1: First release of firstpapers

| Field | Value |
| --- | --- |
| Format | RB/1.0 |
| Version | 1.6 |
| Date | 2026-12-30 |
| Status | DRAFT |
| Wave | First release |
| Owner | Lead |
| Prepared by | WREN (Claude) |
| State tracking | [STATE.md](../STATE.md) |
| Build plan | [SPEC.md](../../docs/SPEC.md) |
| Authority | Pending: owner, 2026-12-30, record the plan decision |

> CLEAR

## Purpose

Release firstpapers 0.1.0: a small tool that writes a project's document pack and says what is still missing. When this runbook is complete, anyone can download the tool, and the records of the release are complete. The internal audit has its own runbook, AU1.

## Rules

- Roles: Lead, Builder, Reviewer, Writer, Quality Control, Approver. They are defined in docs/ROLES.md and held in U R It.
- Work done by AI says so in the change. A named person answers for it.
- The Approver is a person.
- A change that alters the code names the story it serves.
- A change to the code, the tools, the build settings, the files offered or what counts as passing makes the review, checks and approval void. Writing records does not.
- Builds and checks run in Docker on our own machine, except the Windows tests, which run on Windows itself.
- STATE.md is brought up to date when a step starts, finishes, stops or is refused, and when a candidate is replaced.
- Secrets never enter the repository, the logs or the evidence.

## Fixed values

| Name | Value or source | Verify |
| --- | --- | --- |
| Version to release | 0.1.0 | The tag v0.1.0 |
| Stories | docs/USER-STORIES.md, PK-01 to PK-08 | Every story has a test in docs/TEST-PLAN.md |
| Tools | tools.lock: Go, GoReleaser and Wrangler versions | The versions printed in the build log |
| Files offered | Windows x64 and Linux x64 | docs/SPEC.md |

## Entry criteria

- The repository exists with its licence, the document pack, the templates, the good and bad samples, tools.lock and the first STATE.md.
- The name firstpapers has been checked for earlier use.
- A release operator is named in docs/ROLES.md and has practised the withdrawal in Recovery on a throwaway GitHub release and a test Cloudflare page, once with an interruption.
- The six roles in the rules each have a named person who answers for the work, and their qualification is recorded in U R It. The auditor is not needed until AU1.
- The documents and templates were written by hand, not by firstpapers.

## Section A: Agree the plan

Entry: The entry criteria are met.

**PK1-A01 [MANUAL] Agree the stories, the spec and the quality plan.**
Owner: Lead
Requires: None
Approval: None: this step agrees the plan and changes nothing outside the repository.
Action: Read the brief, stories, spec, quality plan and risks. Remove what the first release does not need. Record what was decided.
Done when: Every story says how we will know it is done, the spec covers every story, and each quality objective has a number.
Evidence: The commit that holds the agreed documents.
On failure: Name the unclear line and send it back to its writer.
X-urit-approval: Policy

Exit: The plan is agreed.

## Section B: Build it

Entry: PK1-A01 is done.

**PK1-B01 [AGENT] Write the new command.**
Owner: Builder
Requires: PK1-A01
Approval: None: this step changes only the repository.
Action: Build "firstpapers new" for PK-01, PK-02, PK-07 and PK-08, with the file safety tests in the spec.
Done when: The tests pass on Linux and Windows.
Evidence: The change and its test results.
On failure: Keep the failing test, name its story, and fix the code.
X-urit-approval: Policy

**PK1-B02 [AGENT] Write the check command.**
Owner: Builder
Requires: PK1-B01
Approval: None: this step changes only the repository.
Action: Build "firstpapers check" for PK-03, PK-04 and PK-05, with the good and bad samples and the community event project in the spec.
Done when: The tests pass, firstpapers reports only true gaps in its own documents, and the event project passes with its audit pending, then fails with one document removed and with one step made to require a step that does not exist.
Evidence: The change, its test results, and its output on its own repository and on the event project.
On failure: Keep the failing test, name its story, and fix the code.
X-urit-approval: Policy

**PK1-B03 [AGENT] Write the guide, the release note and the page.**
Owner: Writer
Requires: PK1-B02
Approval: None: this step changes only the repository.
Action: Write the README, the release note and the download page in plain words, for PK-06. Write the Cloudflare settings and the publish script that PK1-D02 runs, and try the script against test places only.
Done when: A newcomer can install the tool and start a project from the README alone.
Evidence: The change and the page preview.
On failure: Mark the sentence that lost the reader and write it again.
X-urit-approval: Policy

**PK1-B04 [MANUAL] Review the change against the stories and the threats.**
Owner: Reviewer
Requires: PK1-B03
Approval: None: the review is recorded in the change.
Action: Read the change. Try to make the tool write outside its folder or lose a file. Compare each story with its test.
Done when: Every finding is fixed. A finding about file safety or the release files is never waived.
Evidence: The review, its findings and what was done about each.
On failure: Send each finding back with the story or threat it breaks.
X-urit-approval: Policy

Exit: The reviewed change is merged.

## Section C: Check it

Entry: Section B is done.

**PK1-C01 [AGENT] Build the candidate once and run every check on it.**
Owner: Quality Control
Requires: PK1-B04
Approval: None: this step builds and tests on our own machine and publishes nothing.
Action: In a fresh copy of the repository, make the final tag locally and do not push it. Run GoReleaser once without publishing. Run every test, then both commands from the finished files on Linux and Windows. Give the candidate a number and record each check as passed, failed, blocked or does not apply, with the reason for the last two. If the build fails, the checks that needed it are blocked.
Done when: The candidate has a number, a commit and an outcome for every check. A failed check does not stop this step from finishing.
Evidence: The commit, the tool versions, the results, and the files and checksums if the build made them.
On failure: If the checks could not be run at all, say why and give it to the Lead.
X-urit-approval: Policy

**PK1-C02 [AGENT] Settle what the checks found.**
Owner: Builder
Requires: PK1-C01
Approval: None: this step changes only the repository.
Action: If every check that applies passed, none is blocked, and each "does not apply" has a good reason, write "None found". The Windows and Linux checks, the file safety tests, the local tag, the list of files and their checksums always apply. The approval and the public places are checked only in PK1-D02 and PK1-D03. Otherwise, inside this step: follow the correction procedure in PROCEDURES.md (hold, say what is different, correct, check again, ask why when it is worth it), record it in NONCONFORMITIES.md, have the Reviewer review the fix, make a new numbered candidate exactly as in PK1-C01, and have Quality Control run every check again. Keep the results of the earlier ones. Record who corrected and who checked. Repeat until one candidate passes every check that applies, with none blocked.
Done when: One numbered candidate has passed every check that applies, none is blocked, nothing has changed since, and its commit and the checksum of checksums.txt are recorded.
Evidence: The results of the passing candidate, and NONCONFORMITIES.md if anything failed.
On failure: Say which finding cannot be settled and give it to the Lead.
X-urit-approval: Policy

Exit: One candidate has passed every check.

## Section D: Release it

Entry: Section C is done.

**PK1-D01 [MANUAL] Give the release sign-off.**
Owner: Approver
Requires: PK1-C02
Approval: Approver: release version 0.1.0 to the public.
Action: Read the results, the review and the findings. Decide whether these exact files go out.
Done when: A person qualified as Approver has recorded APPROVED for 0.1.0, the commit and the checksum of checksums.txt. A "no" leaves this step open and stops the release.
Evidence: The release record.
On failure: Say what must change and give it to the Lead.
X-urit-approval: Role: Approver

**PK1-D02 [SCRIPT] Publish the approved files.**
Owner: Builder
Requires: PK1-D01
Approval: Given in PK1-D01, for these files only.
Action: Read the approval: APPROVED, by a qualified person, for this version, commit and checksum. Check that the local tag is that commit, that checksums.txt has that checksum, and that the Windows and Linux archives match their lines in it, with none missing or extra. Check that the page is the reviewed version and links to those archives. Stop if anything differs, or if GitHub or Cloudflare already holds this version with other content. Then, for GitHub and for Cloudflare in turn: keep what is already there and identical, add what is missing (the tag, the release, the files, the checksums, the page), and record the result.
Done when: The release is public, and every public archive and checksums.txt match what was approved.
Evidence: The addresses, and the checksums of the public files.
On failure: If a place could not be reached, run this step again with the same approved files. If a public file is wrong, follow Recovery at once. A new version needs a new candidate and a new sign-off.
X-urit-approval: Policy

**PK1-D03 [AGENT] Prove the public download.**
Owner: Quality Control
Requires: PK1-D02
Approval: None: this step only reads the public page.
Action: For each file offered, from GitHub and from Cloudflare: download it and check its checksum. On Windows and on Linux, in a new place each time: run "firstpapers new demo", then "firstpapers check demo", put in the sample answers, and run "firstpapers check demo" again.
Done when: Every checksum matches, and on both computers the endings are 0, 1 and 0 in that order.
Evidence: Each file, where it came from, its checksum, the output and how each command ended.
On failure: If a file is wrong or the tool fails, follow Recovery at once, then record it and tell the Lead. If a place could not be reached, try again.
X-urit-approval: Policy

Exit: The public can use firstpapers 0.1.0.

## Verification

Follow PK1-D03 on a computer that did not build the release.

## Recovery

Whoever finds a wrong public file or a failing tool reports the version and the evidence to the release operator. The operator takes the downloads down from GitHub and Cloudflare, shows "withdrawn" in both, checks both, and tells the Lead. This needs no further approval. If one place cannot be reached, the matter stays open and is tried again until it is done. A bad release is replaced by the next number, with its own candidate and sign-off. A published file is never changed.

## Close-out

The Lead brings STATE.md up to date, and writes one line in AUDIT.md: "Pending: who will do it, by when, audit under AU1 not yet done". If nobody is named, the Lead owns finding someone and sets the date to look at it again. Either way the Lead sets the date of the first management review, which is held on that date whether or not the audit has happened.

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
| 1.0 | 2026-12-30 | WREN (Claude) | First draft | Round 1, RED |
| 1.1 | 2026-12-30 | WREN (Claude) | ISO 9001 roles and records; one build, one approval; findings step; audit | Round 2, RED |
| 1.2 | 2026-12-30 | WREN (Claude) | Quality Control role; repair inside C02; a "no" stops D01; audit moved to AU1 | Round 3, RED |
| 1.3 | 2026-12-30 | WREN (Claude) | Check outcomes; exact file and approval checks; withdraw at once; event project | Round 4, RED |
| 1.4 | 2026-12-30 | WREN (Claude) | Publishing can resume; release operator; clearer end of PK1-C02; review date | Round 5, RED |
| 1.5 | 2026-12-30 | WREN (Claude) | PK1-C02 no longer waits for the approval; what the checksum covers; practised withdrawal | Round 6, GREEN |
| 1.6 | 2026-12-30 | WREN (Claude) | Exact commands in PK1-D03; publish script has a home in PK1-B03 | Small points from round 6; Gemini, GREEN |

# Verification and validation

Run go test -count=1 ./... on Linux in Docker and on Windows directly.
Save commands, host, versions, output, exit status and commit. A skipped safety
test blocks release. Use the same good and bad books in both RB readers.

| Story | Trial | Expected |
| --- | --- | --- |
| PK-01 | TestNew and a fresh core pack | Selected files only, including hidden files |
| PK-02 | TestNonempty and TestConcurrent | Empty and written files survive. Exactly one creator wins |
| PK-03 | TestAnswers, TestPack and TestEvent | Each gap located. Code ignored. Removing a page fails |
| PK-04 | TestBadBooks and TestPack | Missing, later and duplicate IDs, empty book, title and field faults fail |
| PK-05 | TestNew, TestPack and TestOutsideLinkOrJunction | Observe 0, 1, 2 and 3. Access failure wins over missing files |
| PK-06 | PK1-D02 test mode, interrupted retry, public PK1-D03 | Exact approved files at both sites and 0, 1, 0 below |
| PK-07 | TestOutsideLinkOrJunction, TestInterruptedWrite and restricted disk trial | No outside writes. Partial files survive and are named |
| PK-08 | TestNew, TestEvent and TestAnswers | Quality blanks prompt for evidence. Complete deferrals pass |

On each host try a real read-only folder as an ordinary user. Expect 3 with no loss.
Run without network access. Check a pack with an outside file link and a linked
destination. Confirm refusal and compare the outside bytes. Check the repository.
Expect 0 with both Authority entries filled.
Check testdata/event. Expect 0 and an open audit. Copy it twice. Delete docs/SPEC.md
in one copy. Substitute the missing prerequisite sample in the other. Expect 1 each.

For each candidate follow PK1-C01 and C02. Record passed, failed, blocked with why,
or does not apply with why for each check. On each target extract its archive.
Run firstpapers new demo and firstpapers check demo. Expect 0 then 1.
For sample answers replace every fill marker in demo, including the register,
with "Event lead" for people, "2026-12-30" for dates and "Door count recorded"
for other prose. Keep the step labels and Requires. Expect check to return 0.
Repeat from both public sources on independent hosts after approval.
Have a newcomer try the README unaided. Record any point of confusion.

## Host results reported for 9c6e640

All Go tests passed on Linux and directly on Windows with Go 1.27.5.
GoReleaser 2.20.7 built both x64 ZIPs from a clean copy. Both checksums
matched. The packaged Linux tool ran. All five publisher tests passed.
The repository check exited 0.

## PK1-B04 regression checks

Repeat the suite on both hosts and check the repository again after the fixes.

| Story | Test | Expected |
| --- | --- | --- |
| PK-04 | TestManifestAsRunbook | Exit 1 and name pack.json when it is the only listed runbook |
| PK-03 | TestAnswerBoundaries | Ordinary sentences pass. Bare answers under either bullet fail. A complete answer is listed |
| PK-04 | TestUntitledRunbooks | Report two title faults and no duplicate ID |

## Host results reported for 75e29f2

All Go tests passed on Linux and directly on Windows. The repository check
exited 0. Both rebuilt ZIPs matched their checksums. On both hosts the
packaged tool ran new and then check. Each blank pack returned 1 on check
and named the open answers as expected. Independent command review is GREEN.

## PK-06 publisher recheck

Run `python3 scripts/publish.py --test` from the repository root.

- Interrupt the second upload. Retry must remove only its starter by ID,
  keep completed files, finish and make no writes on the next run.
- If the asset completed during preflight, stop before deletion. Reject
  unapproved names and unknown states before making changes.
- Rehearse Windows without HOME. Pass only available approved variables
  to deployment and keep Wrangler metrics off.
- Resolve wrangler.cmd once for version checking and deployment. A missing
  executable must give a clear error before publication.

All 10 offline publisher rehearsals passed with Python 3.12.16. The tests
simulated GitHub, Cloudflare and Windows process settings. No live deployment
or native Windows publisher run was performed here.

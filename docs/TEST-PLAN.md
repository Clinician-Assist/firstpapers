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
Only the two draft Authority cells should fail before the Lead fills them.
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

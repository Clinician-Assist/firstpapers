# firstpapers 0.1.0

2026-12-30. PK1-B04 independent review is in progress on draft PR #1.
No release candidate, approval, deployment, audit or management review recorded.
Pending: owner, 2026-12-30, confirm entry evidence and PK1-A01 in U R It

## PK1-B01 through PK1-B03

ChatGPT drafted the commands, tests, templates, project records, guide,
packaging, static Worker and publisher. Commit 9c6e640 revised the blank
runbook, event runbook and six bad samples for the full RB/1.0 reader.
It also filled both Authority entries, set LF line endings, formatted Go
and pinned the tools used for the host checks.

## Host results reported for 9c6e640

All Go tests passed on Linux and directly on Windows with Go 1.27.5.
GoReleaser 2.20.7 built both x64 ZIPs from a clean copy. Both checksums
matched. The packaged Linux tool ran. All five publisher tests passed.
The repository check exited 0.

## PK1-B04 review and next checks

ChatGPT addressed three command findings with regression tests for PK-03
and PK-04. The checker rejects pack.json as a runbook, distinguishes prose
from status answers under either bullet, and compares only present runbook IDs.

## Host results reported for 75e29f2

All Go tests passed on Linux and directly on Windows. The repository check
exited 0. Both rebuilt ZIPs matched their checksums. On both hosts the
packaged tool ran new and then check. Each blank pack returned 1 on check
and named the open answers as expected. Independent command review is GREEN.

## PK1-B04 publisher follow-up

ChatGPT addressed the three PK-06 findings. Retries recheck interrupted
uploads by ID before cleanup. Deployment accepts Windows environments
without HOME and uses the same resolved Wrangler path as the version check.

All 10 offline publisher rehearsals passed with Python 3.12.16. The tests
simulated GitHub, Cloudflare and Windows process settings. No live deployment
or native Windows publisher run was performed here.

At 52f2960 all 10 rehearsals also passed directly on Windows with Python 3.13.
The independent publisher recheck is GREEN. Keep PR #1 in draft.
Browser preview, newcomer trial and operator drill remain open.

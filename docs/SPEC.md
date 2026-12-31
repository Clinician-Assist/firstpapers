# firstpapers 0.1.0

## PK-01, PK-02, PK-07 and PK-08

Run firstpapers new with one new or empty folder. Core always includes the guide,
brief, stories, specification, test plan, decisions, state, a P1 runbook and pack.json.
Repeat --profile for open (licence, contribution, security and pull request files),
release (threats and GoReleaser) or iso9001 (roles and seven quality records).
Use only the embedded blanks and a fresh register. List each created path.
Refuse a nonempty directory and name an entry. Never overwrite or roll back files.
Refuse a linked target, including a junction. Anchor file access in os.Root.
Create pack.json exclusively first. A second creator must stop there or earlier.
The commands run locally with no network access.

## PK-03 and PK-05

Run firstpapers check with zero or one folder. The default is the current directory.
Both commands accept --profile NAME or --profile=NAME. A check adds requested
profiles to those recorded. The profile lists are compiled into the binary.
Read only their union, pack.json and its listed files.

Pack version "1" uses a JSON object. profiles is a nonempty array of names.
documents is an array of objects with path, ID (key id), version, owner, approver
and date. runbooks is a nonempty array of paths. Use portable folder-relative
paths with forward slashes. Register changes cannot drop profile requirements.
Use UTF-8 text. A missing, empty or invalid register is a fault.

Report file and line for each double-braced FILL marker outside fenced and indented code.
Use one answer per line, field or table cell. For open work write
`Pending: owner, 2027-01-15, waiting for access`. For an exclusion write
`Does not apply: owner, 2027-01-15, no supplier`. Give a real calendar date,
who and why. List these answers without failing them. Reject an incomplete answer.
Report completeness only. Quality and conformity require human judgement.

Return 0 on success, 1 for document faults or a nonempty destination, 2 for usage
including unknown command profiles, 3 for access or I/O failures. Highest wins.

## PK-04

Use RUNBOOK-ID-NAME.md and a heading like `# Runbook P1: Work`.
Mark each step like `**P1-A01 [MANUAL] Do the work.**`. Supply Owner, Requires,
Approval, Action, Done when, Evidence and On failure on separate labelled lines.
Use None or earlier step IDs separated by commas or spaces under Requires.
At least one step per book. Book IDs are unique across the pack. Step IDs are
unique in a book. These are part of RB/1.0. U R It's reader remains the full
check. Compare both readers on the same fixtures.

## PK-06

Offer firstpapers_0.1.0_windows_amd64.zip and firstpapers_0.1.0_linux_amd64.zip
with SHA-256 checksums.txt on GitHub and a static Cloudflare Worker.
Test the exact archives once built. Only a qualified person may approve them.
Use the reviewed page and the same bytes for retries. Withdraw a bad version
from both places and retire its number. See PK1-D01 through Recovery.

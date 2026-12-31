# Release operator guide for 0.1.0

The source of authority is PK1. No candidate has been signed off.
Pending: owner, 2026-12-30, record the candidate number and evidence after section C

## Build once

Use the versions in tools.lock. Record the printed versions and stop on a mismatch.
Use a fresh private clone per numbered candidate. Keep records outside that copy.
In local Docker check a clean tree at the reviewed commit. Create a lightweight
local tag with git tag v0.1.0. Never push it during testing. Run
`goreleaser release --clean --skip=publish` once. Copy only the two ZIPs
and checksums.txt from dist into an empty private staging directory.
Keep all other build outputs separate. Record git rev-parse HEAD and
sha256sum of checksums.txt. Run the test plan on those exact files.
Keep every outcome with the candidate number, even on rejection.

## Rehearse without credentials

From the checkout run `python3 scripts/publish.py --test`.
This uses disposable files and simulated destinations. It cannot approve
or publish anything. Preview site/index.html locally at narrow and wide widths.
Check the three download links with the staged files beside the page.

## After PK1-D01 only

The operator verifies the named human, qualification at signing, time and exact
approval in U R It. Use a trusted read-only export outside the checkout. Keep it
private. The script checks the fields. It cannot authenticate a person or an export.
Do not proceed on a self-written record or an unverified copy.

The JSON object has decision (APPROVED), role (Approver), qualified (true),
person (the signer), time (ISO timestamp with offset), version (0.1.0), commit
(full SHA) and checksums_sha256 (lowercase SHA-256 of the complete list).

Use one operator at a time. Reserve a dedicated firstpapers Worker with static
assets only. Confirm no unrelated assets or routes share it. Supply GH_TOKEN,
CLOUDFLARE_API_TOKEN, CLOUDFLARE_ACCOUNT_ID and FIRSTPAPERS_URL privately.
The last is the expected HTTPS workers.dev origin with a trailing slash.
Use repository contents write and the required Worker read and deployment
permissions. Never print the environment. Keep the staging folder unchanged.

Run from the reviewed root in the pinned Linux environment. Set APPROVAL
and STAGE to the private paths. Save the output in restricted evidence.

```sh
python3 scripts/publish.py --live --verified --approval "$APPROVAL" --files "$STAGE"
```

The script compares public files before writing. It creates a missing tag and
release, adds absent assets and checks all public bytes. A Worker deployment
stages a complete static directory from the same bytes when anything is missing.
On retry, only an approved file still in GitHub's starter state is removed by ID and uploaded again.
Keep the printed addresses and hashes. After a connection failure retry with
the same inputs. On a conflict stop. For an incorrect public file follow
Recovery immediately. Quality Control performs D03 separately.

## Withdrawal drill and recovery

Practise first on disposable targets. Interrupt once and finish both checks.
On a live failure the operator immediately removes the release assets and
marks the retained GitHub release withdrawn. In a fresh directory place
wrangler.toml and only public/index.html copied from site/withdrawn.html.
Deploy with the pinned Wrangler to the same Worker. Remove any cached copies.
Confirm both pages say withdrawn and all six prior download URLs are unavailable.
Tell the Lead and record the checks. Retry any unreachable target until verified.
Keep the tag and withdrawal notice. Never reuse the number.

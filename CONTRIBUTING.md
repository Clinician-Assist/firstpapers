# Contributing

Start with a story in docs/USER-STORIES.md. Explain the change and its risks.
Keep Go dependencies in the standard library. Write original templates under
templates and keep the worked example separate. Keep personal records private.

Use a branch and include [skip ci] in each commit title. Run gofmt on changed
Go files and go test -count=1 ./... with the pinned toolchain. Run Linux
checks in local Docker and Windows checks directly on Windows. See
docs/TEST-PLAN.md for file safety and sample trials. Run the offline publisher
rehearsal described in docs/RELEASE.md. Record anything you could not run.

Update delivery/STATE.md and the document register as needed. Open a draft
pull request. Include review evidence and AI use. Wait for human review and
approval before merging. No release credentials are needed for contributions.

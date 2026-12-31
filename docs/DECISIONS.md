# Decisions for 0.1.0

On 2026-12-30 the build brief set an offline Go command, plain Markdown,
a JSON register and optional profiles. This keeps a paper event free of build tools.
Go 1.25 supplies rooted directory creation and reads. Embedded templates include
dotfiles. One manifest claim serialises creators without a stale lock.

Use ZIP for both x64 targets. Keep the file names fixed so links can be reviewed
before building. No ARM or macOS build without a host test. No hosted workflow.
Keep the release operator's script separate from the offline command.

Pending: owner, 2026-12-30, record the plan decision and qualification references

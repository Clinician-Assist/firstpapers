# firstpapers

Start a project with plain files. See what still needs an answer.
Both commands work offline. The project files stay in your folder.

## Install 0.1.0

This is a draft. Once the [release](https://github.com/Clinician-Assist/firstpapers/releases/tag/v0.1.0)
is available, download checksums.txt and the ZIP for your x64 computer into
an empty folder. Open a terminal there. Compare the hash with the line for
that file. Stop if it differs. A match detects damage or changes relative
to the list. It cannot tell you who made the files.

On Windows use PowerShell. Run the first line and compare before extracting.

```powershell
Get-FileHash .\firstpapers_0.1.0_windows_amd64.zip -Algorithm SHA256
Expand-Archive .\firstpapers_0.1.0_windows_amd64.zip -DestinationPath bin
.\bin\firstpapers.exe new demo
.\bin\firstpapers.exe check demo
```

On Linux compare the first result with checksums.txt before continuing.

```sh
sha256sum firstpapers_0.1.0_linux_amd64.zip
unzip firstpapers_0.1.0_linux_amd64.zip -d bin
chmod +x bin/firstpapers
./bin/firstpapers new demo
./bin/firstpapers check demo
```

Before release, build from this checkout with Go 1.25 or later.
Run `go build -o bin/firstpapers .` on Linux or
`go build -o bin/firstpapers.exe .` on Windows. Then use the last two lines above.

## Finish your first pack

The first command creates demo and lists the files. The second should exit 1.
Open each named file at the line shown. Replace each double-braced prompt with
your answer, including the people and dates in pack.json. Keep JSON quotes.
Leave the runbook labels in place. Run the same check again until it exits 0.

If work must wait, use a full line like `Pending: owner, 2027-01-15, hall visit booked`.
For an exclusion use `Does not apply: owner, 2027-01-15, no shipments`.
Both are listed. A bare answer fails. The tool checks completeness only.
See the [community book swap](testdata/event) for a filled example.

Core includes a guide, brief, stories, spec, tests, decisions, state, runbook
and register. Add open for public collaboration, release for packaging or
iso9001 for quality records. For example, on Linux run
`./bin/firstpapers new --profile open --profile iso9001 project`.
On Windows substitute `.\bin\firstpapers.exe`. Check accepts the same extra
profiles and defaults to the current folder. It reads required and listed files only.

Use a new or empty local folder without a link. Existing files stay untouched.
After an interrupted write inspect the listed files and start in a fresh folder.
Exit 0 means success, 1 means gaps or a nonempty folder, 2 means wrong use,
and 3 means a file access problem. The highest applies.

[Specification](docs/SPEC.md) · [Contributing](CONTRIBUTING.md) · [Security](SECURITY.md) · [MIT licence](LICENSE)

The document structure draws on GoReleaser and Appwrite. Neither endorses firstpapers.

# User stories



| ID | Story | Done when |
| --- | --- | --- |
| PK-01 | As a team lead, I can start a project with the documents it needs. | `new` writes the core pack and the profiles I choose into a new or empty folder |
| PK-02 | As a team lead, I never lose my writing. | Nothing already there is changed; a folder that is not empty is refused, the first file found is named, and it ends with 1 |
| PK-03 | As a team lead, I can see what is still blank. | `check` lists each missing file and blank with its file and line |
| PK-04 | As a team lead, I know the runbook's steps can be followed. | The checks in the spec run, and each fault names the step |
| PK-05 | As a builder, I can use it in an automatic check. | It ends with 0, 1, 2 or 3 as the spec says |
| PK-06 | As anyone, I can download it and see that the file is not damaged. | The published checksum matches for each file offered, and each was run on that kind of computer |
| PK-07 | As anyone, I can trust it with my files. | It makes no network call and cannot write outside the folder, links included |
| PK-08 | As a quality manager, I can start with ISO 9001 records. | `new --profile iso9001` adds the quality files, each blank says what evidence belongs there, "Pending" and "Does not apply" are allowed with a name, a date and a reason, and nothing claims certification |

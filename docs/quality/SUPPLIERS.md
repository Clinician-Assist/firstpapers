# Outside providers

Before each candidate the Lead checks tool versions against tools.lock and
records the results with PK1. Reassess on any change or reported failure.

| Provider | Entrusted work | Acceptance evidence |
| --- | --- | --- |
| Go | Compile and confine files | Native tests on both systems |
| GoReleaser | Package once | Inventory, digests and execution of each archive |
| GitHub | Store source, tags and copies | Review commit, compare tag and fetch public files |
| Cloudflare and Wrangler | Serve the static page and copies | Compare page and downloads from a clean host |
| ChatGPT, Claude and Gemini | Draft, test assistance and review | Named people inspect changes, reproduce results and decide |

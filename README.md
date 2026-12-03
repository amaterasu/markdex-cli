# markdex CLI

Command-line interface for interacting with Markdex bookmarks.

## Install / Build Locally

Prerequisites: Go 1.22+.

1. Clone repo:
   git clone https://github.com/amaterasu/markdex-cli.git
   cd markdex-cli

2. Build binary into bin/:
   make build
   ls bin/markdex

3. Install into your GOPATH/bin (usually ~/go/bin) so it's on PATH:
    make install
    markdex-cli --help

Or without Makefile:
    go install -ldflags "-s -w" ./...

`go install` names the executable `markdex-cli` after the module. The local
`make build` output is `bin/markdex`. Examples below use the installed
`markdex-cli` executable; do not overwrite the Markdex server binary with it.

## Version Info Injection
Makefile injects version, commit, and build date. To see it:
    markdex-cli version

## Usage Examples

Set API base URL:
    markdex-cli config set --api http://127.0.0.1:6001
Show config path:
    markdex-cli config path
List bookmarks:
    markdex-cli list
Search (now supports positional argument or -s flag):
    markdex-cli list rust
    markdex-cli list -s rust
Filter by tag:
    markdex-cli list -t programming
Open by index:
    markdex-cli open 3
Fuzzy pick (requires fzf):
    markdex-cli pick -s golang
Open by hash prefix:
    markdex-cli open-hash abc

Add bookmark (AI enrichment):
    markdex-cli add --ai --source-file inbox.md https://example.com/some/page

Add bookmark manually with fields:
    markdex-cli add -T "Some Title" -t web,reference -d "Some Description" -f inbox.md https://example.com/ref

Output created bookmark JSON:
    markdex-cli add --ai --json https://example.com/interesting

JSON output:
    markdex-cli list --json | jq '.[] | {title, url}'

### AI Search

Only the `search` command uses `/api/ai/search`. `list`, `list -s`, and `pick -s`
keep using ordinary keyword filtering through `/api/bookmarks`. `add --ai` is
metadata enrichment, not AI search.

```sh
markdex-cli search "news sources about Germany"
markdex-cli search "C++ development tools" --json | jq '.[] | {title, url}'
```

Results retain the server's relevance order, including JSON output. Search mode
is printed to **stderr**, keeping stdout usable for JSON pipelines:

```text
Search mode: ai
```

If the server uses keyword fallback:

```text
Search mode: keyword (fallback: "provider_error")
```

Fallback reasons include `not_configured`, `provider_error`, `busy`, and
`empty_collection`. These come from the server's `X-Markdex-Search-Mode` and
`X-Markdex-Search-Fallback` headers. Older servers without mode headers are
reported as `unknown`; the CLI does not assume that results came from AI.

Search requests have a **45-second timeout**, separate from the 12-second timeout
for ordinary requests. If the server's `ai_timeout_seconds` is increased, choose
a client timeout above it:

```sh
markdex-cli search "frontend tools" --timeout 2m
```

Ctrl+C cancels the search request. AI search results are not cached by the CLI.
The model and OpenAI credentials are configured on the **server**, not through
CLI search flags. AI searches may transmit bookmark metadata to OpenAI and
incur usage charges.

## Config File
Stored at: ~/.config/markdex/config.toml

Example:
```toml
apiBase = "https://your.api.example"
userId = "alex"
```

The server uses this same file for settings such as `markdown_dir`, `ai_model`,
and `ai_api_key_file`. `config set` preserves server and unknown settings, writes
atomically, and refuses to overwrite malformed TOML. TOML formatting/comments
may be normalized when saving.

## Cache
Bookmark list cache stored under your OS user cache dir (5 min TTL). Use --no-cache to bypass.

## Cross Compilation
Example:
   GOOS=linux GOARCH=amd64 make build
Binary appears at bin/markdex (rename if you want OS/arch suffix).

## Contributing
PRs welcome. Please run `go fmt ./...`, `go test -race ./...`, and `go vet ./...`,
and ensure `go build ./...` succeeds. Tests use local mock servers and temporary
config files; they do not call OpenAI or modify your real configuration.

## License
MIT (add LICENSE file if not present).

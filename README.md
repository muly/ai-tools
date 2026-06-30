# doc-serve-mcp

An MCP server that lets AI assistants answer questions from **your Markdown files**. Point it at docs on disk, connect an MCP client (e.g. Gemini Code Assist in VS Code), and ask questions like *"What is the dev URL?"* — the server searches your files and returns cited answers.

| Property | Detail |
| --- | --- |
| Language | Go 1.24+ |
| Transport | stdio (JSON-RPC) |
| Config | YAML list of `.md` file paths |
| Tools | `answer_question`, `search_docs` |
| Logs | JSON on **stderr** (stdout is reserved for MCP) |

---

## Table of contents

1. [Prerequisites](#1-prerequisites)
2. [Get the code](#2-get-the-code)
3. [Prepare your documentation](#3-prepare-your-documentation)
4. [Create config.yaml](#4-create-configyaml)
5. [Build the server](#5-build-the-server)
6. [Run automated tests](#6-run-automated-tests)
7. [Run the server](#7-run-the-server)
8. [Connect an MCP client](#8-connect-an-mcp-client)
9. [Ask real-time questions](#9-ask-real-time-questions)
10. [Edit docs and reload](#10-edit-docs-and-reload)
11. [Troubleshooting](#11-troubleshooting)
12. [Make commands reference](#12-make-commands-reference)
13. [Architecture overview](#13-architecture-overview)

---

## 1. Prerequisites

Install the following before you start:

| Requirement | How to check | Install |
| --- | --- | --- |
| **Go 1.24+** | `go version` | [go.dev/dl](https://go.dev/dl/) |
| **Git** | `git --version` | [git-scm.com](https://git-scm.com/) |
| **Make** (optional) | `make --version` | Pre-installed on macOS/Linux |
| **MCP client** (for live Q&A) | — | [Gemini Code Assist](https://cloud.google.com/gemini/docs/codeassist) in VS Code, or any MCP-compatible client |

You also need one or more **Markdown (`.md`) files** to index. This repo includes sample files you can use immediately.

---

## 2. Get the code

```bash
git clone <repository-url>
cd ai-tools
```

Download dependencies:

```bash
go mod download
```

---

## 3. Prepare your documentation

The server reads plain Markdown files from disk. Each file is indexed as-is; headings and YAML front matter are parsed for better search.

### Option A — Use the included sample docs (fastest)

The repo ships with example files under `test/testdata/`:

**`test/testdata/urls.md`**
```markdown
dev url: dev.google.com
```

**`test/testdata/config.md`**
```markdown
dev timeout: 60sec
```

These are enough to verify the full setup end-to-end.

### Option B — Use your own docs

Create any `.md` files you want indexed, for example:

```bash
mkdir -p ~/my-docs
cat > ~/my-docs/urls.md <<'EOF'
dev url: dev.google.com
EOF

cat > ~/my-docs/config.md <<'EOF'
dev timeout: 60sec
EOF
```

Use **absolute paths** in the next step (or paths starting with `~/`).

---

## 4. Create config.yaml

The server needs a YAML file listing every Markdown file to index.

### Quick setup (sample docs)

```bash
cp configs/config.yaml config.yaml
```

Edit `config.yaml` and set **absolute paths** to your files. Example using the repo's sample docs (replace `/path/to/ai-tools` with your clone path):

```yaml
documents:
  - /path/to/ai-tools/test/testdata/urls.md
  - /path/to/ai-tools/test/testdata/config.md

refreshInterval: 60
```

| Field | Description |
| --- | --- |
| `documents` | List of paths to `.md` files. Each file **must exist** at startup. |
| `refreshInterval` | Seconds between automatic full reloads (backup alongside file watching). Must be > 0. |

**Tips**
- Use absolute paths to avoid ambiguity.
- `~/notes/guide.md` is supported.
- Every path must be a **file**, not a directory.

---

## 5. Build the server

### Using Make (recommended)

```bash
make build
```

This produces `bin/doc-serve-mcp`.

### Using Go directly

```bash
go build -o bin/doc-serve-mcp ./cmd/server
```

Verify the binary exists:

```bash
ls -la bin/doc-serve-mcp
```

---

## 6. Run automated tests

Before connecting a live MCP client, confirm everything works with the test suite.

### All tests

```bash
make test
# or: go test ./...
```

### Integration tests (simulates real questions)

These tests load the server, ask *"What is dev url?"* and *"What is dev timeout?"*, and verify answers against the sample docs:

```bash
make test-integration
```

Expected behavior covered by tests:

| Question | Expected answer contains |
| --- | --- |
| What is dev url? | `dev.google.com` |
| What is dev timeout? | `60sec` |

You should see `PASS` for all packages.

### Quick unit tests only (skip slow watcher tests)

```bash
make test-short
```

---

## 7. Run the server

The server speaks MCP over **stdin/stdout**. It is normally started by an MCP client, not run interactively in a terminal. You can still verify startup manually:

```bash
make run CONFIG=config.yaml
```

Or:

```bash
./bin/doc-serve-mcp --config config.yaml
```

**What to expect**
- The process stays running and waits for MCP messages on stdin.
- Structured JSON logs appear on **stderr**, for example:

```json
{"msg":"index bootstrapped","documents":2}
{"msg":"application initialized","documents":2,"indexed":2,"refresh_interval":"1m0s"}
{"msg":"mcp server starting","transport":"stdio"}
```

Press `Ctrl+C` to stop.

> **Important:** Do not redirect stderr into stdout. MCP protocol traffic uses stdout exclusively.

---

## 8. Connect an MCP client

### Gemini Code Assist (VS Code)

1. Build the binary and note its absolute path, e.g. `/path/to/ai-tools/bin/doc-serve-mcp`.
2. Note your `config.yaml` absolute path, e.g. `/path/to/ai-tools/config.yaml`.
3. Open your Gemini / VS Code MCP settings and add a server entry.

Template (also in [docs/gemini-mcp.json](docs/gemini-mcp.json)):

```json
{
  "mcpServers": {
    "doc-serve-mcp": {
      "command": "/path/to/ai-tools/bin/doc-serve-mcp",
      "args": [
        "--config",
        "/path/to/ai-tools/config.yaml"
      ]
    }
  }
}
```

4. Restart VS Code or reload MCP servers.
5. Confirm in the MCP panel:
   - Server `doc-serve-mcp` is connected
   - Tools `answer_question` and `search_docs` are listed

### Verify the connection

Check stderr logs (VS Code MCP output panel or log file) for:

```json
{"msg":"application initialized","indexed":2}
```

If `indexed` is `0`, no documents were loaded — fix paths in `config.yaml`.

More detail: [docs/mcp.md](docs/mcp.md)

---

## 9. Ask real-time questions

Once the MCP server is connected, ask questions in natural language. The client calls `answer_question` or `search_docs` on your behalf.

### Example conversation (using sample docs)

Open Gemini Code Assist chat in VS Code and try:

| You ask | Server searches | Expected answer |
| --- | --- | --- |
| What is dev url? | `urls.md` | Contains `dev.google.com` |
| What is dev timeout? | `config.md` | Contains `60sec` |
| What is the Mars colonization policy? | (no match) | Client reports no documentation found |

### What happens under the hood

1. Gemini sends your question to the `answer_question` tool.
2. The server searches indexed Markdown using keyword ranking.
3. The best matching snippet is returned with a **source path** citation.
4. Gemini formats the answer for you.

### Using search_docs for broader results

Ask Gemini to search across all docs:

> Search our docs for anything about "dev"

Gemini may call `search_docs` with `query: "dev"` and return ranked hits from both `urls.md` and `config.md`.

### Tool reference

**`answer_question`** — single best answer

```json
{ "question": "What is dev url?" }
```

**`search_docs`** — multiple ranked matches

```json
{ "query": "dev", "limit": 5 }
```

### Error codes

| Code | Meaning |
| --- | --- |
| `empty_question` | Blank question |
| `no_answer` | No matching documentation |
| `empty_query` | Blank search query |
| `no_results` | Search returned zero hits |
| `internal_error` | Unexpected backend failure |

---

## 10. Edit docs and reload

The server watches configured files and reloads the index automatically.

1. With the server running (via MCP client), edit a file:

   ```bash
   # Example: change the dev URL
   echo "dev url: staging.google.com" > /path/to/ai-tools/test/testdata/urls.md
   ```

2. Wait a moment (file watcher debounce ~500ms, or up to `refreshInterval` seconds).

3. Ask again: *"What is dev url?"*

4. The answer should now reflect `staging.google.com`.

No server restart is required for document content changes.

---

## 11. Troubleshooting

| Symptom | Cause | Fix |
| --- | --- | --- |
| `startup failed: bootstrap load: no documents indexed` | All files failed to load | Check stderr warnings; verify paths in config |
| `document "…": file does not exist` | Bad path in config | Use absolute paths; confirm file exists |
| MCP tools not visible | Server not registered or failed to start | Run `./bin/doc-serve-mcp --config config.yaml` manually and check errors |
| Wrong answer for timeout/url | Stale index or overlapping keywords | Edit the correct file; wait for reload |
| Stale answers after edit | Watcher delay | Wait ~1s or until `refreshInterval` elapses |
| `content is not valid UTF-8` | Non-UTF-8 file | Re-save the file as UTF-8 |
| Garbled MCP communication | stderr mixed with stdout | Never redirect stderr to stdout |

### Manual startup check

```bash
./bin/doc-serve-mcp --config config.yaml 2>server.log &
# inspect server.log for bootstrap messages
```

### Run integration tests to isolate issues

```bash
make test-integration
```

If integration tests pass but the MCP client fails, the problem is likely client configuration (paths in `gemini-mcp.json`).

---

## 12. Make commands reference

```bash
make help              # List all targets
make build             # Build bin/doc-serve-mcp
make run CONFIG=...    # Build and run the server
make test              # Run all tests
make test-integration  # Run Q&A integration tests
make test-short        # Unit tests only
make test-race         # Tests with race detector
make vet               # go vet ./...
make fmt               # go fmt ./...
make tidy              # go mod tidy
make clean             # Remove bin/
make install           # Install to $GOPATH/bin
```

---

## 13. Architecture overview

```
config.yaml  →  loader  →  parser  →  document  →  MemoryIndex
                                                      ↓
Gemini  ↔  mcp (stdio)  →  service  →  KeywordSearch  →  index
                              ↑
                         watcher (fsnotify + periodic reload)
```

| Package | Role |
| --- | --- |
| `cmd/server` | CLI entry point |
| `internal/app` | Composition root (wires all dependencies) |
| `internal/config` | YAML load and validation |
| `internal/parser` | Markdown parsing |
| `internal/loader` | Batch document loading |
| `internal/index` | In-memory document store |
| `internal/search` | Keyword ranking |
| `internal/service` | Question → answer orchestration |
| `internal/watcher` | File change reload |
| `internal/mcp` | MCP tools over stdio |

### Project layout

```
ai-tools/
├── cmd/server/          # main.go
├── configs/config.yaml  # example config
├── internal/            # application code
├── test/                # integration tests + testdata
├── docs/                # MCP client setup notes
├── Makefile
├── go.mod
└── README.md
```

### Search ranking

| Match type | Points |
| --- | --- |
| Exact phrase | +100 |
| Exact keyword | +50 |
| Partial match | +20 |
| Occurrence | +5 |

---

## Development

```bash
git clone <repository-url>
cd ai-tools
make test
make build
```

Contributing: add tests for new behavior and ensure `make test` passes before opening a PR.

---

## License

See [LICENSE](LICENSE).

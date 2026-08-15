# nlsh — natural-language shell

A local, offline CLI that turns natural-language requests into shell commands,
shows you the command in a terminal dialog before running it, and executes it
only after you confirm. Runs entirely on-device via [Ollama](https://ollama.com) —
no network needed, no data leaves your Mac.

## Why this setup is light on an M1's battery

- **Ollama uses Apple's Metal GPU backend automatically** on M1, which is far
  more power-efficient than CPU-only inference.
- **Small quantized models** (3B params, Q4) need ~2-3GB RAM and generate a
  short JSON command suggestion in a second or two — this isn't a chat app
  running continuously, it wakes up, answers once, and goes idle.
- **`keep_alive`** is set to `5m` by default (see `NLSH_KEEP_ALIVE` below) so
  the model unloads from memory after 5 minutes of inactivity instead of
  sitting resident and warming the machine.
- **`nlsh` itself is a small static Go binary** — negligible CPU/battery
  footprint compared to Python/Node-based CLIs or Electron tools.

## Prerequisites

1. **Go** 1.22+: `brew install go`
2. **Ollama**: `brew install ollama`, then start it once with `ollama serve`
   (or just open the Ollama.app, which runs it in the background)
3. **Pull a small model** — recommended for M1 + battery life:
   ```bash
   ollama pull qwen2.5:3b-instruct
   ```
   Alternatives: `llama3.2:3b` (also very light), or `qwen2.5:7b-instruct`
   if you have 16GB+ RAM and want better accuracy at the cost of speed/battery.

## Build

```bash
cd nlsh
go mod tidy      # downloads the huh TUI library
go build -o nlsh .
```

Optionally move it onto your PATH:
```bash
sudo mv nlsh /usr/local/bin/nlsh
```

## Usage

Pass your request directly as arguments:
```bash
nlsh find all .log files older than 7 days and delete them
```

Or run it with no arguments for an interactive prompt:
```bash
nlsh
```

You'll see a dialog like:

```
Suggested command

find . -name "*.log" -mtime +7 -delete

Deletes .log files in the current directory tree older than 7 days.

Risk: ⚠️  HIGH — this can cause irreversible damage. Review carefully.

> Run it
  Edit it first
  Cancel
```

Choose **Run it**, **Edit it first** (opens an editable text box, then
re-shows the review screen with an updated risk assessment), or **Cancel**.
Nothing ever runs without this explicit confirmation step.

## Configuration (environment variables)

| Variable            | Default                        | Purpose                                      |
|----------------------|--------------------------------|-----------------------------------------------|
| `NLSH_MODEL`          | `qwen2.5:3b-instruct`          | Which Ollama model to use                     |
| `NLSH_OLLAMA_HOST`    | `http://ollama:11434`        | Ollama API endpoint                           |
| `NLSH_KEEP_ALIVE`     | `5m`                           | How long Ollama keeps the model loaded in RAM |

Example, using a different model:
```bash
NLSH_MODEL=llama3.2:3b nlsh restart my local postgres docker container
```

## Safety model

Every generated command is pattern-matched against a list of risky
operations (`rm -rf`, `dd`, `mkfs`, `curl | sh`, `git push --force`,
`git reset --hard`, disk operations, etc.) and labeled LOW/MEDIUM/HIGH risk
in the confirmation dialog. **This is a heuristic aid, not a guarantee** —
always read the command yourself before confirming, especially anything
flagged MEDIUM or HIGH.

## Project layout

```
nlsh/
  main.go                     entrypoint, ties everything together
  internal/ollama/ollama.go   talks to the local Ollama API, parses JSON response
  internal/ui/ui.go           huh-based terminal dialogs (prompt, review, edit)
  internal/executor/executor.go   runs the confirmed command via $SHELL
  internal/safety/safety.go   regex-based risk classification
```

## Extending it (MCP)

If you later want `nlsh` to call out to MCP servers (e.g. to look up context
from a project management tool before generating a command), the cleanest
integration point is `internal/ollama/ollama.go`: build the extra context
into the `prompt` string before calling `GenerateCommand`. Ollama itself
doesn't speak MCP natively yet, so MCP tool calls would need to happen in Go
(via an MCP client library) and get folded into the prompt as plain text
context, rather than exposed as native "tools" to the model.

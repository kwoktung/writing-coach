# writing-coach

A CLI tool that reads your Claude Code chat history and gives you feedback on your English writing.

## Requirements

- Go 1.23+
- [Claude Code](https://claude.ai/code) CLI (`claude`) installed and authenticated

## Installation

```bash
make install
```

This builds the binary and copies it to `~/.local/bin/coach`.

## Usage

### Generate per-message corrections

Processes new messages from `~/.claude/history.jsonl` (today and yesterday), writes feedback to `~/.local/.write_coach/correction/YYYY-MM-DD.md`.

```bash
coach correct
```

To run against a specific date (does not advance the cursor):

```bash
coach correct --date 2026-04-23
```

### Generate a weekly summary

Aggregates correction logs from the past 7 days and writes a pattern report to `~/.local/.write_coach/summary/YYYY-MM-DD.md`.

```bash
coach summarize
coach summarize --days 14   # look back further
```

## Output

```
~/.local/.write_coach/
├── state.json          # tracks last processed position in history.jsonl
├── correction/
│   └── YYYY-MM-DD.md   # per-message feedback
└── summary/
    └── YYYY-MM-DD.md   # weekly pattern report
```

## Development

```bash
make build   # build to ./dist/coach
make vet     # run go vet
make clean   # remove ./dist
```

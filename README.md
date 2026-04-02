# ccm — Claude Code Manager

Manage multiple Claude Code accounts from a single terminal. Share conversations, plugins, and settings across accounts. Auto-switch when usage gets heavy.

## Install

```bash
go install github.com/Sriram-PR/ccm@latest
# or
make install
```

## Quick Start

```bash
# Import your existing Claude config as a profile
ccm profile import main

# Add a second account
ccm profile add work

# Share conversations, plugins, and settings between them
ccm link

# Launch Claude with a specific account
ccm use main
ccm use work -- -r    # pass flags to claude after --
```

`claude -r` now shows the same session history regardless of which account you use.

## Commands

```
Profile Management
  ccm profile add <name>           Create a profile and authenticate
  ccm profile import <name> [dir]  Import existing ~/.claude (or custom dir)
  ccm profile ls                   List profiles
  ccm profile rm <name>            Remove a profile

Session
  ccm use <name> [-- claude-args]  Launch Claude Code with a profile

Sharing
  ccm link                         Share sessions, plans, plugins, settings
  ccm unlink                       Stop sharing (copies data back)

Usage Tracking
  ccm usage [profile]              Token usage in sliding window

Configuration
  ccm config show                  Print current configuration
  ccm config set <key> <value>     Set a config value
  ccm config get <key>             Get a config value

Git Sync (plans & memory only)
  ccm sync init [--repo <url>]     Initialize git sync
  ccm sync                         Commit, pull, push
  ccm sync push / pull             One-way sync

Other
  ccm status                       Overview of profiles, sharing, usage
  ccm shell-init                   Shell integration for post-session hooks
```

## How It Works

### Profiles

Each profile is a separate `CLAUDE_CONFIG_DIR` stored under `~/.ccm/profiles/<name>/`. Each has its own credentials but can share everything else.

### Sharing (`ccm link`)

Creates symlinks so all profiles point to a single shared store:

| Shared | Per-profile |
|---|---|
| `projects/` (sessions, memory) | `.credentials.json` |
| `plans/` | `history.jsonl` |
| `settings.json` (permissions, plugin config) | `sessions/` |
| `plugins/` (skills, LSPs, MCP tools) | `file-history/` |

### Auto-Switch

When a profile's token usage exceeds a threshold within a sliding window, `ccm use` automatically switches to the next available profile.

```bash
# Enable in ~/.ccm/config.toml
ccm use work
# >>> Profile 'work' exceeded threshold (5.2M tokens in 5h window)
# >>> Switching to 'personal'
```

Configure via `ccm config set` or edit `~/.ccm/config.toml` directly:

```toml
default_profile = "work"

[usage]
auto_switch = true
window_hours = 5
window_token_threshold = 5000000
rotation_order = ["work", "personal"]

[sync]
repo = ""
auto_sync = false
auto_commit = true
```

### Git Sync

Session files are too large for git (1 GB+). `ccm sync` only tracks plans and project memory (small markdown files). Sessions are shared locally via symlinks.

```bash
ccm sync init --repo git@github.com:you/claude-shared.git
ccm sync   # commit + pull + push
```

## Shell Integration

Add to `~/.bashrc` or `~/.zshrc` for automatic post-session usage tracking:

```bash
eval "$(ccm shell-init)"
```

## Directory Layout

```
~/.ccm/
├── config.toml
├── usage.json
├── profiles/
│   ├── work/          ← CLAUDE_CONFIG_DIR
│   │   ├── .credentials.json
│   │   ├── projects/  → ../../shared/projects
│   │   ├── plugins/   → ../../shared/plugins
│   │   └── ...
│   └── personal/
└── shared/
    ├── projects/      ← conversations live here
    ├── plans/
    ├── plugins/
    └── settings.json
```

## License

MIT

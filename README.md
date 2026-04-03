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
ccm use work -r              # resume last session as "work"
ccm use main -p "fix the bug"  # start with a prompt
```

After `ccm link`, all profiles share the same session history — `ccm use work -r` resumes a session started with `ccm use main`.

## Commands

```
Profile Management
  ccm profile add <name>           Create a profile and authenticate
  ccm profile import <name> [dir]  Import existing ~/.claude (or custom dir)
  ccm profile ls                   List profiles
  ccm profile rm <name>            Remove a profile

Session
  ccm use <name> [claude-args]     Launch Claude Code with a profile
                                   Args are passed directly to claude:
                                     ccm use work -r
                                     ccm use work -p "prompt"
                                     ccm use work -- -r  (-- also accepted)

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

After linking, switching profiles only changes credentials — all conversations, plans, plugins, and settings are shared. `ccm use work -r` resumes the same session regardless of which profile started it.

### Usage Tracking

`ccm usage` shows token usage per profile in a sliding window. Usage is tracked automatically when you launch claude through `ccm use` with the shell wrapper installed (see [Shell Integration](#shell-integration)).

**Note:** Usage only works when:
1. You launch claude via `ccm use <profile>` (not bare `claude`)
2. Profiles are linked (`ccm link`) or have been used at least once
3. The shell wrapper is active (`eval "$(ccm shell-init)"`)

### Auto-Switch

When a profile's token usage exceeds a threshold within a sliding window, `ccm use` automatically switches to the next available profile.

```bash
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

This wraps `ccm use` so that after each Claude session exits, usage data is updated and (optionally) synced. **Required for `ccm usage` to show accurate token counts.**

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

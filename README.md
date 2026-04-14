# ccm — Claude Code Manager

Manage multiple Claude Code accounts from a single terminal. Share conversations, plugins, and settings across accounts. Auto-switch when usage gets heavy.

## Install

```bash
curl -fsSL https://raw.githubusercontent.com/Sriram-PR/ccm/main/install.sh | bash
```

Or via `go install`:

```bash
go install github.com/Sriram-PR/ccm@latest
```

Or from source:

```bash
git clone https://github.com/Sriram-PR/ccm.git
cd ccm
sudo make install   # installs to /usr/local/bin
```

Update to the latest version at any time:

```bash
ccm update
```

Then enable tab completion and usage tracking (add to `~/.bashrc` or `~/.zshrc`):

```bash
eval "$(ccm shell-init)"
eval "$(ccm completion bash)"   # or zsh/fish
```

## Quick Start

```bash
# 1. Import your existing Claude config
ccm profile import main

# 2. Use it (shorthand — no "use" keyword needed)
ccm main
ccm main -r              # resume last session
ccm main -p "fix the bug"

# 3. Add a second account and share history between them
ccm profile add work
ccm link

# Now both accounts share the same sessions, plans, and plugins
ccm work -r    # resumes the session you started with "main"
```

## Commands

```
Daily Use
  ccm <profile> [args]               Shorthand for ccm use (most common)
  ccm use <profile> [claude-args]    Launch Claude Code with a profile

Profile Management
  ccm profile add <name>             Create a profile and authenticate
  ccm profile import <name> [dir]    Import existing ~/.claude as a profile
  ccm profile ls                     List profiles with status
  ccm profile rm <name>              Remove a profile
  ccm profile rename <old> <new>     Rename a profile (keeps credentials)

Sharing
  ccm link [name]                    Share sessions, plans, plugins, settings
  ccm unlink [name]                  Stop sharing (copies data back)
  ccm refresh                        Sync sessions from ~/.claude into profiles

Info
  ccm status                         Overview of profiles, sharing, config
  ccm usage [profile]                Token usage in sliding window
  ccm which                          Show the last-used profile
  ccm doctor [--fix]                 Check for issues; --fix auto-repairs safe ones
  ccm update                         Update ccm to the latest version

Configuration
  ccm config show                    Print current config
  ccm config set <key> <value>       Set a config value
  ccm config get <key>               Get a config value
  ccm config reset                   Reset config to defaults

Git Sync (plans & memory only)
  ccm sync init [--repo <url>]       Initialize git sync
  ccm sync                           Commit, pull, push
  ccm sync push / pull               One-way sync
```

## How It Works

### Profiles

Each profile is a separate `CLAUDE_CONFIG_DIR` stored under `~/.ccm/profiles/<name>/`. Each has its own credentials but can share everything else.

### Sharing (`ccm link`)

Creates symlinks for plans, plugins, and settings so all profiles share them. Session files (`projects/`) are synced via hard links instead of symlinks (Claude Code has a [path comparison bug](https://github.com/anthropics/claude-code/issues/24271) that breaks `claude -r` through symlinks).

| Shared (symlinks) | Shared (hard-link sync) | Per-profile |
|---|---|---|
| `plans/` | `projects/` (sessions, memory) | `.credentials.json` |
| `settings.json` (permissions, plugin config) | | `history.jsonl` |
| `plugins/` (skills, LSPs, MCP tools) | | `sessions/`, `file-history/` |

After linking, switching profiles only changes credentials. `ccm work -r` resumes the same session regardless of which profile started it.

You can link/unlink individual profiles: `ccm link work`, `ccm unlink personal`.

### Refreshing sessions (`ccm refresh`)

If you use bare `claude` (without ccm), new sessions go into `~/.claude/projects/` and aren't visible to ccm profiles. Run `ccm refresh` to sync them:

```bash
ccm refresh   # copies new sessions from ~/.claude into all linked profiles
```

Sessions created through `ccm use` are synced automatically.

### Auto-Switch

When a profile's token usage exceeds a threshold, `ccm use` automatically switches to the next profile in rotation.

```bash
ccm work
# >>> Profile 'work' exceeded threshold (5.2M tokens in 5h window)
# >>> Switching to 'personal'
```

```toml
# ~/.ccm/config.toml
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

Only plans and project memory (small markdown files) are synced. Session JSONL files are too large for git and are shared locally via hard links.

```bash
ccm sync init --repo git@github.com:you/claude-shared.git
ccm sync
```

### Health Checks (`ccm doctor`)

Scans for common problems: broken symlinks, orphaned config references, wrong credential permissions, stale temp files, and stale session locks. Use `--fix` to auto-repair safe issues.

```bash
ccm doctor
#   [ERROR] Config: default_profile 'deleted' does not exist
#   [WARN]  Profile 'work': .credentials.json has permissions 0644 (expected 0600)
#   2 issue(s) found (1 error(s), 1 warning(s))

ccm doctor --fix
#   [FIXED] Profile 'work': .credentials.json has permissions 0644 (expected 0600)
```

### Active Session Guard

Destructive operations (`profile rm`, `profile rename`, `unlink`) are blocked while a profile has a running claude session. The shell integration (`ccm shell-init`) manages session lock files automatically.

## Directory Layout

```
~/.ccm/
├── config.toml
├── usage.json
├── last-profile             ← written by post-session for `ccm which`
├── profiles/
│   ├── work/          ← CLAUDE_CONFIG_DIR
│   │   ├── .credentials.json
│   │   ├── projects/  ← real dir, files hard-linked to shared
│   │   ├── plans/     → ../../shared/plans
│   │   ├── plugins/   → ../../shared/plugins
│   │   └── ...
│   └── personal/
└── shared/
    ├── projects/      ← conversations (synced via hard links)
    ├── plans/
    ├── plugins/
    └── settings.json
```

## Platform Support

Linux and macOS only. ccm uses `syscall.Exec` for process replacement and `flock(2)` for advisory file locking, neither of which are available on Windows.

## License

MIT

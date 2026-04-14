# ccm — Claude Code Manager

Manage multiple Claude Code accounts from a single terminal. Share conversations, plugins, and settings across accounts. Auto-switch when usage gets heavy.

## Install

### Linux / macOS

```bash
curl -fsSL https://raw.githubusercontent.com/Sriram-PR/ccm/main/install.sh | bash
```

### Windows (PowerShell)

```powershell
irm https://raw.githubusercontent.com/Sriram-PR/ccm/main/install.ps1 | iex
```

### All platforms

Via `go install`:

```bash
go install github.com/Sriram-PR/ccm@latest
```

Or from source:

```bash
git clone https://github.com/Sriram-PR/ccm.git
cd ccm
make install        # Linux/macOS — installs to /usr/local/bin
go build -o ccm .   # Windows — then move ccm.exe to a directory in PATH
```

Update to the latest version at any time:

```bash
ccm update
```

### Shell Integration

Enable tab completion and usage tracking:

**Bash/Zsh** (add to `~/.bashrc` or `~/.zshrc`):

```bash
eval "$(ccm shell-init)"
eval "$(ccm completion bash)"   # or zsh
```

**PowerShell** (add to `$PROFILE`):

```powershell
Invoke-Expression (& ccm shell-init --shell powershell)
```

## Quick Start

The fastest way to get started on any platform:

```
ccm setup
```

The interactive setup wizard will:
1. Check that Claude Code is installed
2. Create your first profile and launch Claude Code to log in
3. Optionally create additional profiles
4. Set your default profile
5. Show shell integration and next steps

> **Tip:** To exit a Claude Code session during setup, type `/exit` or press `Ctrl+C`.

### Manual Setup (Linux / macOS)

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

### Manual Setup (Windows PowerShell)

```powershell
# 1. Create your first profile (opens Claude Code to log in)
ccm profile add work
ccm use work
# Claude Code launches — log in with your account, then type /exit to return

# 2. Add a second profile
ccm profile add personal
ccm use personal
# Log in with a different account, then /exit

# 3. List your profiles
ccm profile ls

# 4. Switch between profiles (shorthand)
ccm work                   # launch with "work" account
ccm personal               # launch with "personal" account
ccm work -r                # resume last session
ccm work -p "fix the bug"  # start with a prompt

# 5. Share sessions between profiles (requires Developer Mode)
ccm link

# 6. Set a default profile
ccm config set default_profile work
ccm use                    # launches the default

# 7. Remove a profile
ccm profile rm personal

# 8. Check for issues
ccm doctor
```

## Commands

```
Getting Started
  ccm setup                          Interactive first-time setup wizard

Daily Use
  ccm <profile> [args]               Shorthand for ccm use (most common)
  ccm use <profile> [claude-args]    Launch Claude Code with a profile

Profile Management
  ccm profile add <name>             Create a profile and authenticate
  ccm profile import <name> [dir]    Import existing config dir as a profile
  ccm profile ls                     List profiles with status
  ccm profile rm <name>              Remove a profile
  ccm profile rename <old> <new>     Rename a profile (keeps credentials)

Sharing
  ccm link                           Share sessions, plans, plugins, settings
  ccm unlink                         Stop sharing (copies data back)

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

### Importing an Existing Config

If you already have Claude Code set up and want to bring your existing config into ccm:

**Linux / macOS:**

```bash
ccm profile import main              # imports from ~/.claude (default)
ccm profile import main ~/path/to/dir  # import from a custom directory
```

**Windows (PowerShell):**

```powershell
ccm profile import main              # imports from default Claude config dir
ccm profile import main "$env:APPDATA\.claude"  # import from a custom directory
```

## How It Works

### Profiles

Each profile is a separate `CLAUDE_CONFIG_DIR` stored under `~/.ccm/profiles/<name>/`. Each has its own credentials but can share everything else.

- **Linux / macOS:** `~/.ccm/profiles/<name>/`
- **Windows:** `C:\Users\<you>\.ccm\profiles\<name>\`

### Sharing (`ccm link`)

Creates symlinks so all profiles point to a single shared store:

| Shared | Per-profile |
|---|---|
| `projects/` (sessions, memory) | `.credentials.json` |
| `plans/` | `history.jsonl` |
| `settings.json` (permissions, plugin config) | `sessions/` |
| `plugins/` (skills, LSPs, MCP tools) | `file-history/` |

After linking, switching profiles only changes credentials. `ccm work -r` resumes the same session regardless of which profile started it.

> **Windows:** `ccm link` requires Developer Mode to be enabled for symlink support. See [Platform Support](#platform-support) below.

### Auto-Switch

When a profile's token usage exceeds a threshold, `ccm use` automatically switches to the next profile in rotation.

```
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

Only plans and project memory (small markdown files) are synced. Session JSONL files are too large for git and are shared locally via symlinks.

```bash
ccm sync init --repo git@github.com:you/claude-shared.git
ccm sync
```

### Health Checks (`ccm doctor`)

Scans for common problems: broken symlinks, orphaned config references, wrong credential permissions, stale temp files, and stale session locks. Use `--fix` to auto-repair safe issues.

**Linux / macOS:**

```bash
ccm doctor
#   [ERROR] Config: default_profile 'deleted' does not exist
#   [WARN]  Profile 'work': .credentials.json has permissions 0644 (expected 0600)
#   2 issue(s) found (1 error(s), 1 warning(s))

ccm doctor --fix
#   [FIXED] Profile 'work': .credentials.json has permissions 0644 (expected 0600)
```

**Windows (PowerShell):**

```powershell
ccm doctor
#   [ERROR] symlink: symlinks not available (required for ccm link)
#            Fix: Enable Developer Mode: Settings > System > For Developers > Developer Mode
#   1 issue(s) found (1 error(s))
```

> **Note:** On Windows, credential permission checks are skipped (Windows uses ACLs instead of Unix permission bits). The doctor will check for symlink capability instead.

### Active Session Guard

Destructive operations (`profile rm`, `profile rename`, `unlink`) are blocked while a profile has a running claude session. The shell integration (`ccm shell-init`) manages session lock files automatically.

## Directory Layout

**Linux / macOS:**

```
~/.ccm/
├── config.toml
├── usage.json
├── last-profile             ← written by post-session for `ccm which`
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

**Windows:**

```
C:\Users\<you>\.ccm\
├── config.toml
├── usage.json
├── last-profile
├── profiles\
│   ├── work\          ← CLAUDE_CONFIG_DIR
│   │   ├── .credentials.json
│   │   ├── projects\  → ..\..\shared\projects  (symlink, requires Developer Mode)
│   │   ├── plugins\   → ..\..\shared\plugins
│   │   └── ...
│   └── personal\
└── shared\
    ├── projects\
    ├── plans\
    ├── plugins\
    └── settings.json
```

## Platform Support

Linux, macOS, and Windows are all supported.

| Feature | Linux/macOS | Windows |
|---|---|---|
| Core commands | Full support | Full support |
| `ccm link` (symlinks) | Works | Requires [Developer Mode](https://learn.microsoft.com/en-us/windows/apps/get-started/enable-your-device-for-development) |
| Shell integration | Bash/Zsh | PowerShell |
| Process launch | `syscall.Exec` (replaces process) | Subprocess with exit code forwarding |
| File locking | `flock(2)` | `LockFileEx` |
| `ccm doctor` permissions | Checks `0600` on credentials | Skipped (Windows uses ACLs) |

**Windows note:** `ccm link` creates symlinks, which require Developer Mode to be enabled (Settings > System > For Developers > Developer Mode). Run `ccm doctor` to verify symlink support.

## License

MIT

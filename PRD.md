# gitrouter - GitHub Account Router

**PRD Date:** 2026-04-26

## Context

Managing multiple GitHub accounts (personal, work, client) requires manual SSH config management and careful git remote setup. The friction comes from:
- Manually editing `~/.ssh/config` for each new account
- Remembering which SSH host alias maps to which account
- Setting the correct remote URL format (`git@github.com-work:user/repo.git`)
- Configuring local git user.name/user.email per repo

This tool automates the entire workflow: manage SSH config entries, store account metadata, and initialize repos with the correct account context in a single command.

---

## Architecture Overview

**gitrouter** is a Go CLI tool that manages multiple GitHub accounts via SSH config entries and a companion metadata config file.

**Key responsibilities:**
1. **SSH config management** - add/remove/edit Host entries in `~/.ssh/config`
2. **Account metadata** - store account name, GitHub username, SSH host alias, default repo visibility in `~/.config/gitrouter/config.yaml`
3. **Repo initialization** - run `git init`, call `gh repo create`, set remote URL

**Config file locations:**
- SSH config: `~/.ssh/config` (standard location, gitrouter edits it)
- Metadata: `~/.config/gitrouter/config.yaml` (tool-owned, structured data)

**CLI structure:**
```
gitrouter
├── account    # Manage accounts (add, list, remove, edit)
│   ├── add
│   ├── list
│   ├── remove
│   └── edit
└── init       # Initialize new repo with account context
```

---

## Account Management Commands

### `gitrouter account add`

Interactive prompts (or flags for non-interactive):
- Account name/alias (e.g., "personal", "work")
- GitHub username
- SSH key path (validate file exists)
- SSH host alias to create (e.g., "github.com-personal")
- Default repo visibility (public/private)

**Actions:**
1. Generate SSH config entry and append to `~/.ssh/config`
2. Store metadata in `~/.config/gitrouter/config.yaml`
3. Verify SSH connection works (`ssh -T git@<host-alias>`)

**Flags (non-interactive mode):**
```
--name <string>          Account alias (required)
--github-user <string>   GitHub username (required)
--ssh-key <path>         SSH key path (required)
--ssh-host <string>      SSH host alias (default: github.com-<name>)
--email <string>         Email for git config (required)
--visibility <string>    Default visibility: public|private (default: private)
```

### `gitrouter account list`

Output a table showing:
- Account name
- GitHub username
- SSH host alias
- SSH key path
- Email
- Default visibility

### `gitrouter account remove <name>`

- Remove SSH config block for that host alias
- Remove account from metadata config
- Confirm before deletion (flag: `--force` to skip confirmation)

### `gitrouter account edit <name>`

Edit account properties:
- GitHub username (`--github-user`)
- SSH key path (`--ssh-key`)
- Default visibility (`--visibility`)
- Email (`--email`)
- SSH host alias (`--ssh-host` - requires SSH config rename)

---

## Repo Init Command

### `gitrouter init --account <name> [options]`

Initialize a new GitHub repository with account context.

**Required flag:**
- `--account <name>` - which account to use (must exist in config)

**Optional flags:**
- `--name <repo-name>` - repo name (defaults to current directory name)
- `--visibility <public|private>` - override account default
- `--description <text>` - repo description
- `--no-remote` - skip remote setup (just `git init`)
- `--push` - push to remote after setup (default: false)

**Execution flow:**
1. Load account metadata from config
2. Verify SSH host alias exists in SSH config
3. Run `git init` (if not already a git repo)
4. Call `gh repo create` with account context using SSH authentication
5. Set git remote URL: `git@<host-alias>:<github-user>/<repo-name>.git`
6. Set local git config: `user.name` and `user.email` from account
7. If `--push`: run `git push -u origin main`

---

## Configuration File Structure

**`~/.config/gitrouter/config.yaml`**

```yaml
accounts:
  - name: personal
    github_user: nugrazuruspratama
    ssh_host_alias: github.com-personal
    ssh_key_path: ~/.ssh/id_ed25519_personal
    email: personal@email.com
    default_visibility: private

  - name: work
    github_user: workuser
    ssh_host_alias: github.com-work
    ssh_key_path: ~/.ssh/id_ed25519_work
    email: work@company.com
    default_visibility: private
```

**SSH config block format (managed by gitrouter):**

```
# gitrouter-managed: personal
Host github.com-personal
  HostName github.com
  User git
  IdentityFile ~/.ssh/id_ed25519_personal
  IdentitiesOnly yes

# gitrouter-managed: work
Host github.com-work
  HostName github.com
  User git
  IdentityFile ~/.ssh/id_ed25519_work
  IdentitiesOnly yes
```

Comments `# gitrouter-managed: <name>` mark entries gitrouter owns - it only modifies these blocks, preserving other SSH config content.

---

## Error Handling & Dependencies

**Required dependencies (user-installed):**
- `git` - repo initialization
- `gh` (GitHub CLI) - repo creation via API
- `ssh` - connection verification

**Pre-flight checks:**
- `account add`: verify SSH key file exists, verify SSH connection after adding
- `init`: verify `gh` installed and authenticated, verify account exists

**Atomic operations:**
- SSH config edits: write to temp file, validate, rename/replace
- Config.yaml: same approach - never leave partial/corrupted state

**Edge cases:**
- SSH config doesn't exist → create with 600 permissions
- No gitrouter-managed blocks → first `account add` creates section
- Duplicate account names → reject
- Duplicate SSH host aliases → reject
- Remove account when SSH config malformed → warn, offer manual cleanup

---

## Verification

**Testing the tool:**
1. Build: `go build -o gitrouter ./cmd/gitrouter`
2. Add account: `gitrouter account add --name test --github-user <user> --ssh-key <path> --email <email>`
3. Verify SSH: `ssh -T git@github.com-test`
4. List accounts: `gitrouter account list`
5. Init repo: `gitrouter init --account test --visibility private` in a test directory
6. Verify remote: `git remote -v` shows correct SSH host alias URL
7. Clean up: `gitrouter account remove test --force`

---

## Tech Stack

- **Language:** Go 1.21+
- **CLI framework:** Cobra + Viper (flags, config)
- **Config format:** YAML (gopkg.in/yaml.v3)
- **Testing:** Go standard testing package
- **Build:** Go modules, single binary distribution
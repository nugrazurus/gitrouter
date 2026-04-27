# gitrouter

A Go CLI tool that automates GitHub multi-account management via SSH config entries and account metadata.

## Problem

Managing multiple GitHub accounts (personal, work, client) requires manual SSH config management and careful git remote setup. The friction comes from:

- Manually editing `~/.ssh/config` for each new account
- Remembering which SSH host alias maps to which account
- Setting the correct remote URL format (`git@github.com-work:user/repo.git`)
- Configuring local git `user.name`/`user.email` per repo

**gitrouter** automates the entire workflow.

## Installation

### From Source

```bash
# Clone the repository
git clone https://github.com/nugrazuruspratama/gitrouter.git
cd gitrouter

# Build and install
make install

# Or just build locally
make build-local
```

### Binary Release

Download from [releases](https://github.com/nugrazuruspratama/gitrouter/releases).

## Prerequisites

- **Go 1.21+** (for building from source)
- **git** - for repository operations
- **gh CLI** - GitHub CLI for repository creation ([install guide](https://cli.github.com))
- **SSH keys** - configured for each GitHub account

## Quick Start

### 1. Add an Account

```bash
# Interactive mode (recommended for first use)
gitrouter account add

# Non-interactive mode
gitrouter account add --name personal \
  --github-user myuser \
  --ssh-key ~/.ssh/id_ed25519_personal \
  --email personal@example.com
```

This command:
- Creates an SSH config entry in `~/.ssh/config`
- Stores account metadata in `~/.config/gitrouter/config.yaml`
- Verifies SSH connection to GitHub

### 2. List Accounts

```bash
gitrouter account list
```

### 3. Initialize a Repository

```bash
# Create a new directory and initialize
mkdir my-project
cd my-project
gitrouter init --account personal

# With options
gitrouter init --account work \
  --visibility public \
  --description "My awesome project" \
  --push
```

This command:
- Runs `git init` (if not already a repo)
- Creates GitHub repository via `gh` CLI
- Sets remote URL with SSH host alias
- Configures local `user.email`
- Optionally pushes to remote

## Usage

### Account Management

```bash
# Add account (interactive)
gitrouter account add

# Add account (non-interactive)
gitrouter account add --name <name> --github-user <user> \
  --ssh-key <path> --email <email> [--visibility public|private]

# List all accounts
gitrouter account list

# Remove account
gitrouter account remove <name> [--force]

# Edit account
gitrouter account edit <name> [--github-user <user>] \
  [--ssh-key <path>] [--email <email>] [--visibility <vis>]
```

### Repository Initialization

```bash
gitrouter init --account <name> \
  [--name <repo-name>]           # Override repo name (default: directory name)
  [--visibility public|private]  # Override account default
  [--description <text>]         # Repo description
  [--no-remote]                  # Skip remote setup (just git init)
  [--push]                       # Push to remote after setup
```

### SSH Config Management

```bash
# View SSH config entries managed by gitrouter
gitrouter ssh list
```

## Configuration

### Account Config

Located at `~/.config/gitrouter/config.yaml`:

```yaml
accounts:
  - name: personal
    github_user: myuser
    ssh_host_alias: github.com-personal
    ssh_key_path: ~/.ssh/id_ed25519_personal
    email: personal@example.com
    default_visibility: private

  - name: work
    github_user: workuser
    ssh_host_alias: github.com-work
    ssh_key_path: ~/.ssh/id_ed25519_work
    email: work@company.com
    default_visibility: private
```

### SSH Config

gitrouter manages entries in `~/.ssh/config` marked with special comments:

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

Only blocks marked with `# gitrouter-managed:` are modified by gitrouter.

## Examples

### Setting Up Multiple Accounts

```bash
# Personal account
gitrouter account add --name personal \
  --github-user johndoe \
  --ssh-key ~/.ssh/id_ed25519_personal \
  --email john@personal.com

# Work account
gitrouter account add --name work \
  --github-user johnwork \
  --ssh-key ~/.ssh/id_ed25519_work \
  --email john@company.com

# Client project
gitrouter account add --name client \
  --github-user clientdev \
  --ssh-key ~/.ssh/id_ed25519_client \
  --email dev@client.com
```

### Creating Repositories

```bash
# Personal project
mkdir ~/projects/personal-project
cd ~/projects/personal-project
gitrouter init --account personal --push

# Work project (public)
mkdir ~/work/team-project
cd ~/work/team-project
gitrouter init --account work --visibility public --description "Team collaboration project"

# Client repo (no remote)
mkdir ~/client/local-project
cd ~/client/local-project
gitrouter init --account client --no-remote
```

## Development

### Building

```bash
make build        # Build to ./bin/
make build-local  # Build to current directory
make release      # Cross-platform builds
```

### Testing

```bash
make test
make test-cover   # With coverage report
```

### Linting

```bash
make lint  # Requires golangci-lint
```

## License

MIT License - see [LICENSE](LICENSE) for details.

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Run tests: `make test`
5. Submit a pull request

## Acknowledgments

Built with:
- [Cobra](https://github.com/spf13/cobra) - CLI framework
- [Viper](https://github.com/spf13/viper) - Configuration
- [fatih/color](https://github.com/fatih/color) - Terminal colors
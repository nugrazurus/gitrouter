package initcmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/nugrazuruspratama/gitrouter/cmd/completion"
	"github.com/nugrazuruspratama/gitrouter/internal/account"
	"github.com/nugrazuruspratama/gitrouter/internal/git"
	"github.com/nugrazuruspratama/gitrouter/internal/github"
	"github.com/nugrazuruspratama/gitrouter/internal/output"
	"github.com/nugrazuruspratama/gitrouter/internal/sshconfig"
	"github.com/nugrazuruspratama/gitrouter/internal/verify"
)

var initFlags struct {
	account     string
	name        string
	visibility  string
	description string
	noRemote    bool
	push        bool
}

var InitCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize a new GitHub repository with account context",
	Long: `Initialize a new GitHub repository using the specified account's SSH configuration.

This command:
1. Runs git init (if not already a git repo)
2. Creates the GitHub repository using gh CLI
3. Sets the remote URL with the account's SSH host alias
4. Sets local git user.name and user.email

Examples:
  gitrouter init --account personal
  gitrouter init --account work --visibility public --description "My project"
  gitrouter init --account personal --push
  gitrouter init --account client --no-remote  # Just git init with local config`,
	RunE: runInit,
}

func runInit(cmd *cobra.Command, args []string) error {
	// Validate required flags
	if initFlags.account == "" {
		output.Error("--account is required")
		output.Dim("Run 'gitrouter account list' to see available accounts")
		return fmt.Errorf("--account is required")
	}

	// Get working directory
	workingDir, err := git.GetWorkingDir()
	if err != nil {
		return err
	}

	output.Header("Initialize Repository")
	output.Info(fmt.Sprintf("Working directory: %s", workingDir))

	// Load account
	accountSvc, err := account.NewService()
	if err != nil {
		output.Error("Failed to initialize account service")
		return fmt.Errorf("failed to initialize account service: %w", err)
	}

	acc, err := accountSvc.Get(initFlags.account)
	if err != nil {
		output.Error(fmt.Sprintf("Account '%s' not found", initFlags.account))
		output.Dim("Run 'gitrouter account list' to see available accounts")
		return fmt.Errorf("account '%s' not found: %w", initFlags.account, err)
	}

	output.Info(fmt.Sprintf("Using account: %s (%s)", acc.Name, acc.GitHubUser))

	// Verify SSH config exists
	sshMgr, err := sshconfig.NewManager()
	if err != nil {
		return fmt.Errorf("failed to initialize SSH config manager: %w", err)
	}

	sshBlock, err := sshMgr.GetBlock(acc.Name)
	if err != nil {
		output.Error(fmt.Sprintf("SSH config block for account '%s' not found", acc.Name))
		return fmt.Errorf("SSH config block for account '%s' not found: %w", acc.Name, err)
	}

	// Verify SSH connection
	sshVerifier := verify.NewSSHVerifier()
	output.Info(fmt.Sprintf("Verifying SSH connection to %s...", sshBlock.HostAlias))
	if err := sshVerifier.VerifyConnection(sshBlock.HostAlias); err != nil {
		output.Error(fmt.Sprintf("SSH connection verification failed: %v", err))
		output.Dim("Ensure your SSH key is added to your GitHub account")
		return fmt.Errorf("SSH connection verification failed: %w", err)
	}
	output.Success("SSH connection verified")

	// Check gh CLI
	ghClient := github.NewClient()
	if err := ghClient.CheckInstalled(); err != nil {
		output.Error("gh CLI not installed")
		output.Dim("Install from https://cli.github.com")
		return fmt.Errorf("gh CLI not installed. Please install from https://cli.github.com")
	}
	if err := ghClient.CheckAuthenticated(); err != nil {
		output.Error("gh CLI not authenticated")
		output.Dim("Run 'gh auth login' first")
		return fmt.Errorf("gh CLI not authenticated. Run 'gh auth login' first")
	}

	// Determine repo name
	repoName := initFlags.name
	if repoName == "" {
		repoName = git.GetRepoNameFromDir(workingDir)
	}

	// Determine visibility
	visibility := initFlags.visibility
	if visibility == "" {
		visibility = acc.DefaultVisibility
	}
	if visibility != "public" && visibility != "private" {
		output.Error(fmt.Sprintf("Invalid visibility '%s'. Must be 'public' or 'private'", visibility))
		return fmt.Errorf("visibility must be 'public' or 'private'")
	}

	// Initialize git executor
	gitExecutor := git.NewExecutor(workingDir)

	// Run git init if needed
	if !gitExecutor.IsGitRepo() {
		output.Info("Initializing git repository...")
		if err := gitExecutor.Init(); err != nil {
			output.Error("Failed to initialize git repo")
			return fmt.Errorf("failed to initialize git repo: %w", err)
		}
		output.Success("Git repository initialized")
	} else {
		output.Info("Directory is already a git repository")
	}

	// Create GitHub repo (unless --no-remote)
	if !initFlags.noRemote {
		output.Info(fmt.Sprintf("Creating GitHub repository %s/%s (%s)...", acc.GitHubUser, repoName, visibility))
		createInput := &github.CreateRepoInput{
			Name:        repoName,
			Owner:       acc.GitHubUser,
			Visibility:  visibility,
			Description: initFlags.description,
			SSH:         true,
		}

		if err := ghClient.CreateRepo(createInput); err != nil {
			if err == github.ErrRepoExists {
				output.Warning(fmt.Sprintf("Repository %s/%s already exists", acc.GitHubUser, repoName))
			} else {
				output.Error(fmt.Sprintf("Failed to create GitHub repository: %v", err))
				return fmt.Errorf("failed to create GitHub repository: %w", err)
			}
		} else {
			output.Success(fmt.Sprintf("GitHub repository created: %s/%s", acc.GitHubUser, repoName))
		}

		// Set remote URL with SSH host alias
		remoteURL := fmt.Sprintf("git@%s:%s/%s.git", acc.SSHHostAlias, acc.GitHubUser, repoName)
		output.Info(fmt.Sprintf("Setting remote URL: %s", remoteURL))
		if err := gitExecutor.SetRemote(remoteURL); err != nil {
			output.Error("Failed to set remote URL")
			return fmt.Errorf("failed to set remote URL: %w", err)
		}
		output.Success("Remote URL configured")
	}

	// Set local git config
	output.Info(fmt.Sprintf("Setting local git config: user.email=%s", acc.Email))
	if err := gitExecutor.SetUserConfig("", acc.Email); err != nil {
		output.Error("Failed to set git config")
		return fmt.Errorf("failed to set git config: %w", err)
	}
	output.Success("Git config set")

	// Push if requested
	if initFlags.push {
		output.Info("Preparing to push to remote...")

		// Check if there are commits to push
		if !gitExecutor.HasCommits() {
			output.Info("Creating initial commit...")
			if err := gitExecutor.AddAll(); err != nil {
				output.Error("Failed to add files")
				return fmt.Errorf("failed to add files: %w", err)
			}

			// Check if there's anything to commit
			if gitExecutor.HasUncommittedChanges() {
				if err := gitExecutor.Commit("Initial commit"); err != nil {
					output.Error("Failed to create initial commit")
					return fmt.Errorf("failed to create initial commit: %w", err)
				}
				output.Success("Initial commit created")
			} else {
				output.Info("No files to commit, creating empty initial commit...")
				if err := gitExecutor.CommitEmpty("Initial commit"); err != nil {
					output.Error("Failed to create empty commit")
					return fmt.Errorf("failed to create initial commit: %w", err)
				}
				output.Success("Empty initial commit created")
			}
		}

		// Get current branch
		branch, err := gitExecutor.GetCurrentBranch()
		if err != nil {
			output.Error("Failed to get current branch")
			return fmt.Errorf("failed to get current branch: %w", err)
		}

		// Push
		output.Info(fmt.Sprintf("Pushing to origin/%s...", branch))
		if err := gitExecutor.Push(true); err != nil {
			output.Error(fmt.Sprintf("Failed to push: %v", err))
			return fmt.Errorf("failed to push to remote: %w", err)
		}
		output.Success(fmt.Sprintf("Pushed to origin/%s", branch))
	}

	// Final summary
	output.Print("")
	output.SuccessBold("Repository initialized successfully!")
	output.Print("")
	output.Printf("  Account:     %s\n", output.Bold(acc.Name))
	output.Printf("  Repository:  %s/%s\n", acc.GitHubUser, repoName)
	output.Printf("  Visibility:  %s\n", visibility)
	if !initFlags.noRemote {
		output.Printf("  Remote:      git@%s:%s/%s.git\n", acc.SSHHostAlias, acc.GitHubUser, repoName)
	}
	output.Printf("  Email:       %s\n", acc.Email)

	return nil
}

func init() {
	InitCmd.Flags().StringVar(&initFlags.account, "account", "", "Account to use (required)")
	InitCmd.Flags().StringVar(&initFlags.name, "name", "", "Repository name (default: current directory name)")
	InitCmd.Flags().StringVar(&initFlags.visibility, "visibility", "", "Override visibility: public|private")
	InitCmd.Flags().StringVar(&initFlags.description, "description", "", "Repository description")
	InitCmd.Flags().BoolVar(&initFlags.noRemote, "no-remote", false, "Skip remote setup (just git init)")
	InitCmd.Flags().BoolVar(&initFlags.push, "push", false, "Push to remote after setup")

	InitCmd.MarkFlagRequired("account")

	// Register completion for --account flag
	InitCmd.RegisterFlagCompletionFunc("account", completion.AccountNames)
}
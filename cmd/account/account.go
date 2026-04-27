package account

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/nugrazuruspratama/gitrouter/internal/account"
	"github.com/nugrazuruspratama/gitrouter/cmd/completion"
	"github.com/nugrazuruspratama/gitrouter/internal/output"
)

var accountService *account.Service

func init() {
	// Initialize account service
	svc, err := account.NewService()
	if err != nil {
		output.ErrorBold(fmt.Sprintf("Error initializing account service: %v", err))
		os.Exit(1)
	}
	accountService = svc
}

// AccountCmd is the parent command for account operations.
var AccountCmd = &cobra.Command{
	Use:   "account",
	Short: "Manage GitHub accounts",
	Long:  `Add, list, remove, and edit GitHub accounts managed by gitrouter.`,
}

var addFlags struct {
	name        string
	githubUser  string
	sshKey      string
	sshHost     string
	email       string
	visibility  string
	interactive bool
}

var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a new GitHub account",
	Long: `Add a new GitHub account with SSH config entry.

If flags are not provided, interactive prompts will guide you through setup.

Examples:
  # Interactive mode (just run the command)
  gitrouter account add

  # Non-interactive with all flags
  gitrouter account add --name personal --github-user myuser \
    --ssh-key ~/.ssh/id_ed25519_personal --email personal@example.com

  # Specify custom SSH host alias
  gitrouter account add --name work --github-user workuser \
    --ssh-key ~/.ssh/id_ed25519_work --email work@company.com \
    --ssh-host github.com-company`,
	RunE: runAdd,
}

func runAdd(cmd *cobra.Command, args []string) error {
	// Check if running interactively (no required flags provided)
	interactive := addFlags.name == "" || addFlags.githubUser == "" ||
		addFlags.sshKey == "" || addFlags.email == ""

	if interactive {
		output.Header("Add GitHub Account")
		output.Print("")
		return runAddInteractive()
	}

	return runAddFlags()
}

func runAddInteractive() error {
	reader := bufio.NewReader(os.Stdin)

	// Account name
	output.Print("Account name (e.g., 'personal', 'work', 'client'): ")
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)
	if name == "" {
		output.Error("Account name is required")
		return fmt.Errorf("account name is required")
	}

	// GitHub username
	output.Print("GitHub username: ")
	githubUser, _ := reader.ReadString('\n')
	githubUser = strings.TrimSpace(githubUser)
	if githubUser == "" {
		output.Error("GitHub username is required")
		return fmt.Errorf("github username is required")
	}

	// SSH key path
	output.Print("SSH key path (e.g., ~/.ssh/id_ed25519_personal): ")
	sshKey, _ := reader.ReadString('\n')
	sshKey = strings.TrimSpace(sshKey)
	if sshKey == "" {
		output.Error("SSH key path is required")
		return fmt.Errorf("ssh key path is required")
	}

	// Email
	output.Print("Email for git config: ")
	email, _ := reader.ReadString('\n')
	email = strings.TrimSpace(email)
	if email == "" {
		output.Error("Email is required")
		return fmt.Errorf("email is required")
	}

	// SSH host alias (optional)
	defaultHost := fmt.Sprintf("github.com-%s", name)
	output.Printf("SSH host alias [%s]: ", defaultHost)
	sshHost, _ := reader.ReadString('\n')
	sshHost = strings.TrimSpace(sshHost)
	if sshHost == "" {
		sshHost = defaultHost
	}

	// Visibility
	output.Printf("Default visibility (public/private) [private]: ")
	visibility, _ := reader.ReadString('\n')
	visibility = strings.TrimSpace(visibility)
	if visibility == "" {
		visibility = "private"
	}
	if visibility != "public" && visibility != "private" {
		output.Warning("Invalid visibility, using 'private'")
		visibility = "private"
	}

	// Confirm
	output.Print("")
	output.Info("Summary:")
	output.Printf("  Name: %s\n", name)
	output.Printf("  GitHub user: %s\n", githubUser)
	output.Printf("  SSH key: %s\n", sshKey)
	output.Printf("  SSH host: %s\n", sshHost)
	output.Printf("  Email: %s\n", email)
	output.Printf("  Visibility: %s\n", visibility)
	output.Print("")

	if !output.Confirm("Add this account?") {
		output.Print("Cancelled.")
		return nil
	}

	input := &account.AddAccountInput{
		Name:              name,
		GitHubUser:        githubUser,
		SSHKeyPath:        sshKey,
		SSHHostAlias:      sshHost,
		Email:             email,
		DefaultVisibility: visibility,
	}

	acc, err := accountService.Add(input)
	if err != nil {
		output.ErrorBold(fmt.Sprintf("Failed to add account: %v", err))
		return err
	}

	output.SuccessBold(fmt.Sprintf("Account '%s' added successfully", acc.Name))
	output.Printf("  GitHub user: %s\n", acc.GitHubUser)
	output.Printf("  SSH host: %s\n", acc.SSHHostAlias)
	output.Printf("  SSH key: %s\n", acc.SSHKeyPath)
	output.Printf("  Email: %s\n", acc.Email)
	output.Printf("  Visibility: %s\n", acc.DefaultVisibility)

	// Verify SSH connection
	output.Print("")
	output.Info("Verifying SSH connection...")
	if err := accountService.VerifySSH(acc.Name); err != nil {
		output.Warning(fmt.Sprintf("SSH verification failed: %v", err))
		output.Dim("The account was added but SSH may not be configured correctly.")
		output.Dim("Ensure your SSH key is added to your GitHub account.")
	} else {
		output.Success("SSH connection verified!")
	}

	return nil
}

func runAddFlags() error {
	input := &account.AddAccountInput{
		Name:              addFlags.name,
		GitHubUser:        addFlags.githubUser,
		SSHKeyPath:        addFlags.sshKey,
		SSHHostAlias:      addFlags.sshHost,
		Email:             addFlags.email,
		DefaultVisibility: addFlags.visibility,
	}

	acc, err := accountService.Add(input)
	if err != nil {
		output.ErrorBold(fmt.Sprintf("Failed to add account: %v", err))
		return err
	}

	output.SuccessBold(fmt.Sprintf("Account '%s' added successfully", acc.Name))
	output.Printf("  GitHub user: %s\n", acc.GitHubUser)
	output.Printf("  SSH host: %s\n", acc.SSHHostAlias)
	output.Printf("  SSH key: %s\n", acc.SSHKeyPath)
	output.Printf("  Email: %s\n", acc.Email)
	output.Printf("  Visibility: %s\n", acc.DefaultVisibility)

	// Verify SSH connection
	output.Print("")
	output.Info("Verifying SSH connection...")
	if err := accountService.VerifySSH(acc.Name); err != nil {
		output.Warning(fmt.Sprintf("SSH verification failed: %v", err))
		output.Dim("The account was added but SSH may not be configured correctly.")
		output.Dim("Ensure your SSH key is added to your GitHub account.")
	} else {
		output.Success("SSH connection verified!")
	}

	return nil
}

var listCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls"},
	Short:   "List all GitHub accounts",
	Long:    `List all GitHub accounts managed by gitrouter.`,
	RunE:    runList,
}

func runList(cmd *cobra.Command, args []string) error {
	accounts, err := accountService.List()
	if err != nil {
		output.Error(fmt.Sprintf("Failed to list accounts: %v", err))
		return err
	}

	if len(accounts) == 0 {
		output.Info("No accounts configured.")
		output.Dim("Run 'gitrouter account add' to add an account.")
		return nil
	}

	output.Header("GitHub Accounts")
	output.Print("")

	// Print table
	for _, acc := range accounts {
		output.Printf("%s\n", output.Bold(acc.Name))
		output.Printf("  GitHub user:    %s\n", acc.GitHubUser)
		output.Printf("  SSH host:       %s\n", acc.SSHHostAlias)
		output.Printf("  SSH key:        %s\n", acc.SSHKeyPath)
		output.Printf("  Email:          %s\n", acc.Email)
		output.Printf("  Visibility:     %s\n", acc.DefaultVisibility)
		output.Print("")
	}

	return nil
}

var removeFlags struct {
	force bool
}

var removeCmd = &cobra.Command{
	Use:     "remove <name>",
	Aliases: []string{"rm", "delete"},
	Short:   "Remove a GitHub account",
	Long: `Remove a GitHub account and its SSH config entry.

Examples:
  gitrouter account remove personal
  gitrouter account remove work --force`,
	Args: cobra.ExactArgs(1),
	RunE: runRemove,
}

func runRemove(cmd *cobra.Command, args []string) error {
	name := args[0]

	// Check account exists first
	acc, err := accountService.Get(name)
	if err != nil {
		output.Error(fmt.Sprintf("Account '%s' not found", name))
		return err
	}

	if !removeFlags.force {
		output.Warning(fmt.Sprintf("This will remove account '%s' and its SSH config entry:", name))
		output.Printf("  GitHub user: %s\n", acc.GitHubUser)
		output.Printf("  SSH host: %s\n", acc.SSHHostAlias)
		output.Print("")

		if !output.Confirm("Are you sure?") {
			output.Print("Cancelled.")
			return nil
		}
	}

	if err := accountService.Remove(name); err != nil {
		output.Error(fmt.Sprintf("Failed to remove account: %v", err))
		return err
	}

	output.SuccessBold(fmt.Sprintf("Account '%s' removed", name))
	return nil
}

var editFlags struct {
	githubUser  string
	sshKey      string
	sshHost     string
	email       string
	visibility  string
}

var editCmd = &cobra.Command{
	Use:   "edit <name>",
	Short: "Edit a GitHub account",
	Long: `Edit properties of an existing GitHub account.

Examples:
  gitrouter account edit personal --email newemail@example.com
  gitrouter account edit work --visibility public
  gitrouter account edit client --ssh-key ~/.ssh/id_ed25519_new`,
	Args: cobra.ExactArgs(1),
	RunE: runEdit,
}

func runEdit(cmd *cobra.Command, args []string) error {
	name := args[0]

	// Check account exists first
	_, err := accountService.Get(name)
	if err != nil {
		output.Error(fmt.Sprintf("Account '%s' not found", name))
		return err
	}

	input := &account.UpdateInput{
		GitHubUser:        editFlags.githubUser,
		SSHKeyPath:        editFlags.sshKey,
		SSHHostAlias:      editFlags.sshHost,
		Email:             editFlags.email,
		DefaultVisibility: editFlags.visibility,
	}

	if err := accountService.Update(name, input); err != nil {
		output.Error(fmt.Sprintf("Failed to edit account: %v", err))
		return err
	}

	// Show updated account
	updated, err := accountService.Get(name)
	if err != nil {
		return err
	}

	output.SuccessBold(fmt.Sprintf("Account '%s' updated", name))
	output.Printf("  GitHub user: %s\n", updated.GitHubUser)
	output.Printf("  SSH host: %s\n", updated.SSHHostAlias)
	output.Printf("  SSH key: %s\n", updated.SSHKeyPath)
	output.Printf("  Email: %s\n", updated.Email)
	output.Printf("  Visibility: %s\n", updated.DefaultVisibility)

	return nil
}

func init() {
	// Add command flags
	addCmd.Flags().StringVar(&addFlags.name, "name", "", "Account alias")
	addCmd.Flags().StringVar(&addFlags.githubUser, "github-user", "", "GitHub username")
	addCmd.Flags().StringVar(&addFlags.sshKey, "ssh-key", "", "SSH key path")
	addCmd.Flags().StringVar(&addFlags.sshHost, "ssh-host", "", "SSH host alias (default: github.com-<name>)")
	addCmd.Flags().StringVar(&addFlags.email, "email", "", "Email for git config")
	addCmd.Flags().StringVar(&addFlags.visibility, "visibility", "private", "Default visibility: public|private")

	// Remove command flags
	removeCmd.Flags().BoolVar(&removeFlags.force, "force", false, "Skip confirmation prompt")

	// Edit command flags
	editCmd.Flags().StringVar(&editFlags.githubUser, "github-user", "", "Update GitHub username")
	editCmd.Flags().StringVar(&editFlags.sshKey, "ssh-key", "", "Update SSH key path")
	editCmd.Flags().StringVar(&editFlags.sshHost, "ssh-host", "", "Update SSH host alias")
	editCmd.Flags().StringVar(&editFlags.email, "email", "", "Update email")
	editCmd.Flags().StringVar(&editFlags.visibility, "visibility", "", "Update default visibility: public|private")

	// Add subcommands to account command
	AccountCmd.AddCommand(addCmd)
	AccountCmd.AddCommand(listCmd)
	AccountCmd.AddCommand(removeCmd)
	AccountCmd.AddCommand(editCmd)

	// Register completion functions
	removeCmd.RegisterFlagCompletionFunc("", completion.AccountNames)
	editCmd.RegisterFlagCompletionFunc("", completion.AccountNames)
}
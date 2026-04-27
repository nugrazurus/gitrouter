package ssh

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/nugrazuruspratama/gitrouter/internal/output"
	"github.com/nugrazuruspratama/gitrouter/internal/sshconfig"
)

var sshConfigManager *sshconfig.Manager

func init() {
	// Initialize SSH config manager
	mgr, err := sshconfig.NewManager()
	if err != nil {
		output.ErrorBold(fmt.Sprintf("Error initializing SSH config manager: %v", err))
		return
	}
	sshConfigManager = mgr
}

// SSHCmd is the parent command for SSH config operations.
var SSHCmd = &cobra.Command{
	Use:   "ssh",
	Short: "Manage SSH config entries",
	Long:  `View and manage SSH config entries managed by gitrouter.`,
}

var listCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls"},
	Short:   "List SSH config entries managed by gitrouter",
	Long: `List all SSH config entries that are managed by gitrouter.

These entries are marked with '# gitrouter-managed:' comments in ~/.ssh/config.

Example:
  gitrouter ssh list`,
	RunE: runList,
}

func runList(cmd *cobra.Command, args []string) error {
	result, err := sshConfigManager.Parse()
	if err != nil {
		output.Error(fmt.Sprintf("Failed to parse SSH config: %v", err))
		return err
	}

	if len(result.GitRouterBlocks) == 0 {
		output.Info("No SSH config entries managed by gitrouter.")
		output.Dim("Run 'gitrouter account add' to add an account with SSH config.")
		return nil
	}

	output.Header("SSH Config Entries (gitrouter-managed)")
	output.Print("")

	for _, block := range result.GitRouterBlocks {
		output.Printf("%s\n", output.Bold(block.AccountName))
		output.Printf("  Host alias:   %s\n", block.HostAlias)
		output.Printf("  Host name:    %s\n", block.HostName)
		output.Printf("  User:         %s\n", block.User)
		output.Printf("  IdentityFile: %s\n", block.IdentityFile)
		output.Print("")
	}

	output.Dim(fmt.Sprintf("Config file: %s", sshConfigManager.SSHConfigPath()))

	return nil
}

var showCmd = &cobra.Command{
	Use:   "show",
	Short: "Show full SSH config content",
	Long: `Show the complete SSH config file content, highlighting gitrouter-managed entries.

Example:
  gitrouter ssh show`,
	RunE: runShow,
}

func runShow(cmd *cobra.Command, args []string) error {
	result, err := sshConfigManager.Parse()
	if err != nil {
		output.Error(fmt.Sprintf("Failed to parse SSH config: %v", err))
		return err
	}

	output.Header("SSH Config File")
	output.Print("")

	// Show gitrouter-managed blocks
	if len(result.GitRouterBlocks) > 0 {
		output.Info("gitrouter-managed entries:")
		output.Print("")
		for _, block := range result.GitRouterBlocks {
			output.Printf("%s", output.Green("# gitrouter-managed: "+block.AccountName))
			output.Printf("\nHost %s\n", block.HostAlias)
			output.Printf("  HostName %s\n", block.HostName)
			output.Printf("  User %s\n", block.User)
			output.Printf("  IdentityFile %s\n", block.IdentityFile)
			output.Printf("  IdentitiesOnly yes\n\n")
		}
	}

	// Show other content
	if result.OtherContent != "" {
		output.Info("Other entries:")
		output.Print("")
		output.Printf("%s\n", result.OtherContent)
	}

	output.Dim(fmt.Sprintf("File: %s", sshConfigManager.SSHConfigPath()))

	return nil
}

func init() {
	SSHCmd.AddCommand(listCmd)
	SSHCmd.AddCommand(showCmd)
}
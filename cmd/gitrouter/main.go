package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	accountCmd "github.com/nugrazuruspratama/gitrouter/cmd/account"
	initCmd "github.com/nugrazuruspratama/gitrouter/cmd/init"
	sshCmd "github.com/nugrazuruspratama/gitrouter/cmd/ssh"
)

var version = "dev"

func main() {
	rootCmd := &cobra.Command{
		Use:   "gitrouter",
		Short: "GitHub account router - manage multiple GitHub accounts",
		Long: `gitrouter automates GitHub multi-account management by handling
SSH config entries and account metadata. It enables seamless switching
between personal, work, and client GitHub accounts.`,
		Version: version,
	}

	// Add subcommands
	rootCmd.AddCommand(accountCmd.AccountCmd)
	rootCmd.AddCommand(initCmd.InitCmd)
	rootCmd.AddCommand(sshCmd.SSHCmd)

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
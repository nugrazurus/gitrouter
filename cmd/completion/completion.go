package completion

import (
	"github.com/spf13/cobra"

	"github.com/nugrazuruspratama/gitrouter/internal/account"
)

// AccountNames provides dynamic completion for account names.
func AccountNames(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	svc, err := account.NewService()
	if err != nil {
		return nil, cobra.ShellCompDirectiveError
	}

	accounts, err := svc.List()
	if err != nil {
		return nil, cobra.ShellCompDirectiveError
	}

	names := make([]string, len(accounts))
	for i, acc := range accounts {
		names[i] = acc.Name
	}

	return names, cobra.ShellCompDirectiveNoFileComp
}
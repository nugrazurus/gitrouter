package account

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/nugrazuruspratama/gitrouter/internal/config"
	"github.com/nugrazuruspratama/gitrouter/internal/sshconfig"
	"github.com/nugrazuruspratama/gitrouter/pkg/types"
)

var (
	ErrSSHKeyNotFound = errors.New("SSH key file not found")
	ErrSSHVerifyFailed = errors.New("SSH connection verification failed")
)

// Service provides high-level account operations.
type Service struct {
	configManager    *config.Manager
	sshConfigManager *sshconfig.Manager
}

// NewService creates a new account service.
func NewService() (*Service, error) {
	cfgMgr, err := config.NewManager()
	if err != nil {
		return nil, err
	}

	sshMgr, err := sshconfig.NewManager()
	if err != nil {
		return nil, err
	}

	return &Service{
		configManager:    cfgMgr,
		sshConfigManager: sshMgr,
	}, nil
}

// AddAccountInput contains parameters for adding an account.
type AddAccountInput struct {
	Name              string
	GitHubUser        string
	SSHKeyPath        string
	SSHHostAlias      string // optional, defaults to github.com-<name>
	Email             string
	DefaultVisibility string // defaults to "private"
}

// Add creates a new account and adds SSH config entry.
func (s *Service) Add(input *AddAccountInput) (*types.Account, error) {
	// Expand SSH key path (handle ~/)
	sshKeyPath, err := expandPath(input.SSHKeyPath)
	if err != nil {
		return nil, err
	}

	// Validate SSH key exists
	if _, err := os.Stat(sshKeyPath); os.IsNotExist(err) {
		return nil, ErrSSHKeyNotFound
	}

	// Set defaults
	hostAlias := input.SSHHostAlias
	if hostAlias == "" {
		hostAlias = fmt.Sprintf("github.com-%s", input.Name)
	}

	visibility := input.DefaultVisibility
	if visibility == "" {
		visibility = "private"
	}

	account := &types.Account{
		Name:              input.Name,
		GitHubUser:        input.GitHubUser,
		SSHHostAlias:      hostAlias,
		SSHKeyPath:        sshKeyPath,
		Email:             input.Email,
		DefaultVisibility: visibility,
	}

	// Add to config file
	if err := s.configManager.AddAccount(account); err != nil {
		return nil, fmt.Errorf("failed to add account to config: %w", err)
	}

	// Add SSH config block
	if err := s.sshConfigManager.AddBlock(account); err != nil {
		// Rollback config if SSH config fails
		s.configManager.RemoveAccount(account.Name)
		return nil, fmt.Errorf("failed to add SSH config block: %w", err)
	}

	return account, nil
}

// Remove removes an account and its SSH config entry.
func (s *Service) Remove(name string) error {
	// Remove from SSH config first
	if err := s.sshConfigManager.RemoveBlock(name); err != nil {
		if !errors.Is(err, sshconfig.ErrBlockNotFound) {
			return fmt.Errorf("failed to remove SSH config block: %w", err)
		}
	}

	// Remove from config file
	if err := s.configManager.RemoveAccount(name); err != nil {
		return fmt.Errorf("failed to remove account from config: %w", err)
	}

	return nil
}

// Get retrieves an account by name.
func (s *Service) Get(name string) (*types.Account, error) {
	return s.configManager.GetAccount(name)
}

// UpdateInput contains parameters for updating an account.
type UpdateInput struct {
	GitHubUser        string
	SSHKeyPath        string
	SSHHostAlias      string
	Email             string
	DefaultVisibility string
}

// Update modifies an existing account.
func (s *Service) Update(name string, input *UpdateInput) error {
	// Expand SSH key path if provided
	sshKeyPath := input.SSHKeyPath
	if sshKeyPath != "" {
	expandedPath, err := expandPath(sshKeyPath)
		if err != nil {
			return err
		}
		// Validate SSH key exists if changing
		if _, err := os.Stat(expandedPath); os.IsNotExist(err) {
			return ErrSSHKeyNotFound
		}
		sshKeyPath = expandedPath
	}

	updates := &types.Account{
		GitHubUser:        input.GitHubUser,
		SSHHostAlias:      input.SSHHostAlias,
		SSHKeyPath:        sshKeyPath,
		Email:             input.Email,
		DefaultVisibility: input.DefaultVisibility,
	}

	// Update config file
	if err := s.configManager.UpdateAccount(name, updates); err != nil {
		return fmt.Errorf("failed to update account config: %w", err)
	}

	// Update SSH config block
	if err := s.sshConfigManager.UpdateBlock(name, updates); err != nil {
		if !errors.Is(err, sshconfig.ErrBlockNotFound) {
			return fmt.Errorf("failed to update SSH config block: %w", err)
		}
	}

	return nil
}

// List returns all accounts.
func (s *Service) List() ([]types.Account, error) {
	return s.configManager.ListAccounts()
}

// VerifySSH tests the SSH connection for an account.
func (s *Service) VerifySSH(accountName string) error {
	account, err := s.Get(accountName)
	if err != nil {
		return err
	}

	cmd := exec.Command("ssh", "-T", "git@"+account.SSHHostAlias,
		"-o", "BatchMode=yes",
		"-o", "ConnectTimeout=10",
		"-o", "StrictHostKeyChecking=no")

	output, err := cmd.CombinedOutput()
	if err != nil {
		// ssh -T returns non-zero even on success for GitHub
		// Check if output contains success message
		if strings.Contains(string(output), "successfully authenticated") {
			return nil
		}
		return fmt.Errorf("%w: %s", ErrSSHVerifyFailed, string(output))
	}

	// Success case
	return nil
}

// expandPath expands ~ to home directory.
func expandPath(path string) (string, error) {
	if strings.HasPrefix(path, "~") {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(homeDir, strings.TrimPrefix(path, "~")), nil
	}
	return path, nil
}
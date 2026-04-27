package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"

	"github.com/nugrazuruspratama/gitrouter/pkg/types"
)

const (
	// ConfigDir is the directory where gitrouter config is stored.
	ConfigDir = ".config/gitrouter"
	// ConfigFile is the name of the config file.
	ConfigFile = "config.yaml"
)

var (
	ErrAccountNotFound      = errors.New("account not found")
	ErrDuplicateAccountName = errors.New("duplicate account name")
	ErrDuplicateSSHHost     = errors.New("duplicate SSH host alias")
)

// Manager handles the gitrouter configuration file.
type Manager struct {
	configPath string
}

// NewManager creates a new config manager.
func NewManager() (*Manager, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get home directory: %w", err)
	}

	configDir := filepath.Join(homeDir, ConfigDir)
	configPath := filepath.Join(configDir, ConfigFile)

	// Ensure config directory exists with proper permissions
	if err := os.MkdirAll(configDir, 0700); err != nil {
		return nil, fmt.Errorf("failed to create config directory: %w", err)
	}

	return &Manager{configPath: configPath}, nil
}

// Load reads the configuration file.
func (m *Manager) Load() (*types.Config, error) {
	data, err := os.ReadFile(m.configPath)
	if err != nil {
		if os.IsNotExist(err) {
			// Return empty config if file doesn't exist
			return &types.Config{Accounts: []types.Account{}}, nil
		}
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config types.Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return &config, nil
}

// Save writes the configuration file atomically.
func (m *Manager) Save(config *types.Config) error {
	data, err := yaml.Marshal(config)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	// Write to temp file first
	tmpPath := m.configPath + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0600); err != nil {
		return fmt.Errorf("failed to write temp config file: %w", err)
	}

	// Rename temp to actual (atomic on most filesystems)
	if err := os.Rename(tmpPath, m.configPath); err != nil {
		os.Remove(tmpPath) // cleanup temp file
		return fmt.Errorf("failed to save config file: %w", err)
	}

	return nil
}

// AddAccount adds a new account to the configuration.
func (m *Manager) AddAccount(account *types.Account) error {
	config, err := m.Load()
	if err != nil {
		return err
	}

	// Check for duplicate name
	for _, a := range config.Accounts {
		if a.Name == account.Name {
			return ErrDuplicateAccountName
		}
		if a.SSHHostAlias == account.SSHHostAlias {
			return ErrDuplicateSSHHost
		}
	}

	config.Accounts = append(config.Accounts, *account)
	return m.Save(config)
}

// RemoveAccount removes an account from the configuration.
func (m *Manager) RemoveAccount(name string) error {
	config, err := m.Load()
	if err != nil {
		return err
	}

	found := false
	newAccounts := make([]types.Account, 0, len(config.Accounts))
	for _, a := range config.Accounts {
		if a.Name == name {
			found = true
			continue
		}
		newAccounts = append(newAccounts, a)
	}

	if !found {
		return ErrAccountNotFound
	}

	config.Accounts = newAccounts
	return m.Save(config)
}

// GetAccount retrieves an account by name.
func (m *Manager) GetAccount(name string) (*types.Account, error) {
	config, err := m.Load()
	if err != nil {
		return nil, err
	}

	for _, a := range config.Accounts {
		if a.Name == name {
			return &a, nil
		}
	}

	return nil, ErrAccountNotFound
}

// UpdateAccount updates an existing account.
func (m *Manager) UpdateAccount(name string, updates *types.Account) error {
	config, err := m.Load()
	if err != nil {
		return err
	}

	found := false
	for i, a := range config.Accounts {
		if a.Name == name {
			// Check for duplicate SSH host alias if changing
			if updates.SSHHostAlias != "" && updates.SSHHostAlias != a.SSHHostAlias {
				for j, other := range config.Accounts {
					if i != j && other.SSHHostAlias == updates.SSHHostAlias {
						return ErrDuplicateSSHHost
					}
				}
			}

			// Apply updates
			if updates.GitHubUser != "" {
				config.Accounts[i].GitHubUser = updates.GitHubUser
			}
			if updates.SSHHostAlias != "" {
				config.Accounts[i].SSHHostAlias = updates.SSHHostAlias
			}
			if updates.SSHKeyPath != "" {
				config.Accounts[i].SSHKeyPath = updates.SSHKeyPath
			}
			if updates.Email != "" {
				config.Accounts[i].Email = updates.Email
			}
			if updates.DefaultVisibility != "" {
				config.Accounts[i].DefaultVisibility = updates.DefaultVisibility
			}
			found = true
			break
		}
	}

	if !found {
		return ErrAccountNotFound
	}

	return m.Save(config)
}

// ListAccounts returns all accounts.
func (m *Manager) ListAccounts() ([]types.Account, error) {
	config, err := m.Load()
	if err != nil {
		return nil, err
	}
	return config.Accounts, nil
}

// ConfigPath returns the path to the config file.
func (m *Manager) ConfigPath() string {
	return m.configPath
}
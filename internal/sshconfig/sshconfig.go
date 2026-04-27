package sshconfig

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/nugrazuruspratama/gitrouter/pkg/types"
)

var (
	ErrBlockNotFound = errors.New("SSH config block not found")
)

// Manager handles SSH config file operations.
type Manager struct {
	sshConfigPath string
}

// NewManager creates a new SSH config manager.
func NewManager() (*Manager, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get home directory: %w", err)
	}

	sshDir := filepath.Join(homeDir, ".ssh")
	sshConfigPath := filepath.Join(sshDir, "config")

	// Ensure SSH directory exists with proper permissions
	if err := os.MkdirAll(sshDir, 0700); err != nil {
		return nil, fmt.Errorf("failed to create SSH directory: %w", err)
	}

	return &Manager{sshConfigPath: sshConfigPath}, nil
}

// SSHConfigPath returns the path to the SSH config file.
func (m *Manager) SSHConfigPath() string {
	return m.sshConfigPath
}

// ParseResult contains parsed SSH config blocks.
type ParseResult struct {
	GitRouterBlocks []types.SSHBlock
	OtherContent    string // content not managed by gitrouter
}

// Parse reads and parses the SSH config file.
func (m *Manager) Parse() (*ParseResult, error) {
	data, err := os.ReadFile(m.sshConfigPath)
	if err != nil {
		if os.IsNotExist(err) {
			// Return empty result if file doesn't exist
			return &ParseResult{
				GitRouterBlocks: []types.SSHBlock{},
				OtherContent:    "",
			}, nil
		}
		return nil, fmt.Errorf("failed to read SSH config: %w", err)
	}

	return ParseSSHConfig(data), nil
}

// ParseSSHConfig parses SSH config content into blocks.
func ParseSSHConfig(data []byte) *ParseResult {
	result := &ParseResult{
		GitRouterBlocks: []types.SSHBlock{},
		OtherContent:    "",
	}

	scanner := bufio.NewScanner(bytes.NewReader(data))
	var currentBlock *types.SSHBlock
	var otherLines []string
	var inGitRouterBlock bool

	for scanner.Scan() {
		line := scanner.Text()

		// Check for gitrouter-managed comment
		if strings.HasPrefix(line, types.SSHBlockCommentPrefix) {
			inGitRouterBlock = true
			accountName := strings.TrimPrefix(line, types.SSHBlockCommentPrefix)
			currentBlock = &types.SSHBlock{AccountName: accountName}
			continue
		}

		// Check for Host line (marks start of a new block)
		if strings.HasPrefix(line, "Host ") {
			if inGitRouterBlock && currentBlock != nil {
				currentBlock.HostAlias = strings.TrimSpace(strings.TrimPrefix(line, "Host "))
			} else {
				// This is a non-gitrouter block, start collecting
				inGitRouterBlock = false
				otherLines = append(otherLines, line)
			}
			continue
		}

		// Parse block content
		if currentBlock != nil && inGitRouterBlock {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "HostName ") {
				currentBlock.HostName = strings.TrimSpace(strings.TrimPrefix(line, "HostName "))
			} else if strings.HasPrefix(line, "User ") {
				currentBlock.User = strings.TrimSpace(strings.TrimPrefix(line, "User "))
			} else if strings.HasPrefix(line, "IdentityFile ") {
				currentBlock.IdentityFile = strings.TrimSpace(strings.TrimPrefix(line, "IdentityFile "))
			} else if line == "IdentitiesOnly yes" {
				// End of gitrouter block
				result.GitRouterBlocks = append(result.GitRouterBlocks, *currentBlock)
				currentBlock = nil
				inGitRouterBlock = false
			}
		} else if !inGitRouterBlock {
			otherLines = append(otherLines, line)
		}
	}

	result.OtherContent = strings.Join(otherLines, "\n")
	if len(otherLines) > 0 {
		result.OtherContent += "\n"
	}

	return result
}

// AddBlock adds a new SSH config block for an account.
func (m *Manager) AddBlock(account *types.Account) error {
	result, err := m.Parse()
	if err != nil {
		return err
	}

	// Check if block already exists
	for _, block := range result.GitRouterBlocks {
		if block.AccountName == account.Name || block.HostAlias == account.SSHHostAlias {
			return fmt.Errorf("SSH config block already exists for account %s or host alias %s", account.Name, account.SSHHostAlias)
		}
	}

	// Create new block
	newBlock := types.NewSSHBlock(account)
	result.GitRouterBlocks = append(result.GitRouterBlocks, *newBlock)

	return m.Save(result)
}

// RemoveBlock removes an SSH config block by account name.
func (m *Manager) RemoveBlock(accountName string) error {
	result, err := m.Parse()
	if err != nil {
		return err
	}

	found := false
	newBlocks := make([]types.SSHBlock, 0, len(result.GitRouterBlocks))
	for _, block := range result.GitRouterBlocks {
		if block.AccountName == accountName {
			found = true
			continue
		}
		newBlocks = append(newBlocks, block)
	}

	if !found {
		return ErrBlockNotFound
	}

	result.GitRouterBlocks = newBlocks
	return m.Save(result)
}

// UpdateBlock updates an SSH config block.
func (m *Manager) UpdateBlock(accountName string, account *types.Account) error {
	result, err := m.Parse()
	if err != nil {
		return err
	}

	found := false
	for i, block := range result.GitRouterBlocks {
		if block.AccountName == accountName {
			// Update the block with new values
			if account.SSHHostAlias != "" {
				result.GitRouterBlocks[i].HostAlias = account.SSHHostAlias
			}
			if account.SSHKeyPath != "" {
				result.GitRouterBlocks[i].IdentityFile = account.SSHKeyPath
			}
			found = true
			break
		}
	}

	if !found {
		return ErrBlockNotFound
	}

	return m.Save(result)
}

// GetBlock retrieves an SSH config block by account name.
func (m *Manager) GetBlock(accountName string) (*types.SSHBlock, error) {
	result, err := m.Parse()
	if err != nil {
		return nil, err
	}

	for _, block := range result.GitRouterBlocks {
		if block.AccountName == accountName {
			return &block, nil
		}
	}

	return nil, ErrBlockNotFound
}

// Save writes the SSH config file atomically.
func (m *Manager) Save(result *ParseResult) error {
	// Build the complete config content
	var content strings.Builder

	// Add non-gitrouter content first
	if result.OtherContent != "" {
		content.WriteString(result.OtherContent)
	}

	// Add gitrouter-managed blocks
	for _, block := range result.GitRouterBlocks {
		content.WriteString(block.Serialize())
	}

	data := content.String()

	// Write to temp file first
	tmpPath := m.sshConfigPath + ".tmp"
	if err := os.WriteFile(tmpPath, []byte(data), 0600); err != nil {
		return fmt.Errorf("failed to write temp SSH config: %w", err)
	}

	// Rename temp to actual (atomic on most filesystems)
	if err := os.Rename(tmpPath, m.sshConfigPath); err != nil {
		os.Remove(tmpPath) // cleanup temp file
		return fmt.Errorf("failed to save SSH config: %w", err)
	}

	return nil
}
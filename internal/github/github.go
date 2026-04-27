package github

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

var (
	ErrGhNotInstalled     = errors.New("gh CLI not installed")
	ErrGhNotAuthenticated = errors.New("gh CLI not authenticated")
	ErrRepoCreateFailed   = errors.New("failed to create repository")
	ErrRepoExists         = errors.New("repository already exists")
)

// Client interacts with GitHub via gh CLI.
type Client struct{}

// NewClient creates a new GitHub client.
func NewClient() *Client {
	return &Client{}
}

// CheckInstalled verifies gh CLI is available.
func (c *Client) CheckInstalled() error {
	cmd := exec.Command("gh", "--version")
	if err := cmd.Run(); err != nil {
		return ErrGhNotInstalled
	}
	return nil
}

// CheckAuthenticated verifies gh CLI is authenticated.
func (c *Client) CheckAuthenticated() error {
	cmd := exec.Command("gh", "auth", "status")
	output, err := cmd.CombinedOutput()
	if err != nil {
		if strings.Contains(string(output), "not logged in") {
			return ErrGhNotAuthenticated
		}
		return fmt.Errorf("auth check failed: %w - %s", err, string(output))
	}
	return nil
}

// CreateRepoInput contains parameters for creating a repository.
type CreateRepoInput struct {
	Name        string
	Owner       string // GitHub user/org
	Visibility  string // "public" or "private"
	Description string
	SSH         bool // use SSH for remote
}

// CreateRepo creates a GitHub repository using gh CLI.
func (c *Client) CreateRepo(input *CreateRepoInput) error {
	args := []string{"repo", "create", input.Owner + "/" + input.Name}

	// Visibility
	if input.Visibility == "private" {
		args = append(args, "--private")
	} else {
		args = append(args, "--public")
	}

	// Description
	if input.Description != "" {
		args = append(args, "--description", input.Description)
	}

	// Remote protocol
	if input.SSH {
		args = append(args, "--remote", "ssh")
	} else {
		args = append(args, "--remote", "https")
	}

	cmd := exec.Command("gh", args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		outStr := string(output)
		if strings.Contains(outStr, "already exists") {
			return ErrRepoExists
		}
		return fmt.Errorf("%w: %s", ErrRepoCreateFailed, outStr)
	}

	return nil
}

// GetCurrentUser returns the authenticated GitHub username.
func (c *Client) GetCurrentUser() (string, error) {
	cmd := exec.Command("gh", "api", "user", "--jq", ".login")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get current user: %w", err)
	}
	return strings.TrimSpace(string(output)), nil
}

// RepoExists checks if a repository exists.
func (c *Client) RepoExists(owner, name string) (bool, error) {
	cmd := exec.Command("gh", "repo", "view", owner+"/"+name)
	err := cmd.Run()
	if err != nil {
		// If the command fails, repo likely doesn't exist
		return false, nil
	}
	return true, nil
}

// DeleteRepo deletes a repository (for cleanup/testing).
func (c *Client) DeleteRepo(owner, name string) error {
	cmd := exec.Command("gh", "repo", "delete", owner+"/"+name, "--yes")
	return cmd.Run()
}
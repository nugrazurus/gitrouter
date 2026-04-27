package verify

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

var (
	ErrSSHFailed         = errors.New("SSH connection failed")
	ErrAuthFailed        = errors.New("authentication failed")
	ErrConnectionTimeout = errors.New("connection timeout")
)

// SSHVerifier tests SSH connections.
type SSHVerifier struct{}

// NewSSHVerifier creates a new SSH verifier.
func NewSSHVerifier() *SSHVerifier {
	return &SSHVerifier{}
}

// VerifyConnection tests SSH connection to a host alias.
func (v *SSHVerifier) VerifyConnection(hostAlias string) error {
	cmd := exec.Command("ssh",
		"-T", "git@"+hostAlias,
		"-o", "BatchMode=yes",
		"-o", "ConnectTimeout=10",
		"-o", "StrictHostKeyChecking=no",
		"-o", "LogLevel=ERROR",
	)

	output, err := cmd.CombinedOutput()
	outputStr := string(output)

	// ssh -T returns exit code 1 even on success for GitHub
	// We need to check the output for success message
	if strings.Contains(outputStr, "successfully authenticated") {
		return nil
	}

	if strings.Contains(outputStr, "Permission denied") || strings.Contains(outputStr, "authentication failed") {
		return ErrAuthFailed
	}

	if strings.Contains(outputStr, "timed out") || strings.Contains(outputStr, "Connection timed out") {
		return ErrConnectionTimeout
	}

	// If no specific error but command failed, return generic error
	if err != nil && outputStr != "" {
		return fmt.Errorf("%w: %s", ErrSSHFailed, outputStr)
	}

	// Empty output with no error might indicate success
	if outputStr == "" && err == nil {
		return nil
	}

	return nil
}

// VerifyConnectionWithUser tests SSH connection and verifies the authenticated user.
func (v *SSHVerifier) VerifyConnectionWithUser(hostAlias, expectedUser string) error {
	cmd := exec.Command("ssh",
		"-T", "git@"+hostAlias,
		"-o", "BatchMode=yes",
		"-o", "ConnectTimeout=10",
		"-o", "StrictHostKeyChecking=no",
	)

	output, _ := cmd.CombinedOutput()
	outputStr := string(output)

	// GitHub success message format: "Hi <username>! You've successfully authenticated..."
	if strings.Contains(outputStr, "Hi "+expectedUser) {
		return nil
	}

	// Check if authenticated but wrong user
	if strings.Contains(outputStr, "successfully authenticated") {
		return fmt.Errorf("authenticated as different user than expected")
	}

	return fmt.Errorf("%w: %s", ErrAuthFailed, outputStr)
}
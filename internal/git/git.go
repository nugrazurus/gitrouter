package git

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var (
	ErrNotAGitRepo      = errors.New("not a git repository")
	ErrRemoteExists     = errors.New("remote already exists")
	ErrRemoteNotFound   = errors.New("remote not found")
	ErrAlreadyGitRepo   = errors.New("directory is already a git repository")
)

// Executor runs git commands.
type Executor struct {
	workingDir string
}

// NewExecutor creates a git executor for the given directory.
func NewExecutor(workingDir string) *Executor {
	return &Executor{workingDir: workingDir}
}

// run executes a git command and returns the output.
func (e *Executor) run(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = e.workingDir

	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("git %s: %w - %s", strings.Join(args, " "), err, string(output))
	}

	return strings.TrimSpace(string(output)), nil
}

// IsGitRepo checks if the directory is a git repository.
func (e *Executor) IsGitRepo() bool {
	cmd := exec.Command("git", "rev-parse", "--git-dir")
	cmd.Dir = e.workingDir

	if err := cmd.Run(); err != nil {
		return false
	}
	return true
}

// Init initializes a new git repository.
func (e *Executor) Init() error {
	if e.IsGitRepo() {
		return ErrAlreadyGitRepo
	}

	_, err := e.run("init")
	return err
}

// SetRemote sets the remote URL for origin.
func (e *Executor) SetRemote(url string) error {
	// Check if remote exists
	cmd := exec.Command("git", "remote", "get-url", "origin")
	cmd.Dir = e.workingDir

	output, err := cmd.CombinedOutput()
	if err == nil {
		// Remote exists, update it
		_, err = e.run("remote", "set-url", "origin", url)
		return err
	}

	// Remote doesn't exist, add it
	if strings.Contains(string(output), "No such remote") {
		_, err = e.run("remote", "add", "origin", url)
		return err
	}

	return fmt.Errorf("failed to check remote: %s", string(output))
}

// GetRemoteURL retrieves the origin remote URL.
func (e *Executor) GetRemoteURL() (string, error) {
	output, err := e.run("remote", "get-url", "origin")
	if err != nil {
		if strings.Contains(err.Error(), "No such remote") {
			return "", ErrRemoteNotFound
		}
		return "", err
	}
	return output, nil
}

// SetUserConfig sets the local git user.name and user.email.
func (e *Executor) SetUserConfig(name, email string) error {
	if name != "" {
		if _, err := e.run("config", "user.name", name); err != nil {
			return err
		}
	}

	if email != "" {
		if _, err := e.run("config", "user.email", email); err != nil {
			return err
		}
	}

	return nil
}

// GetUserConfig retrieves the local git user.name and user.email.
func (e *Executor) GetUserConfig() (name string, email string, err error) {
	nameCmd := exec.Command("git", "config", "--local", "user.name")
	nameCmd.Dir = e.workingDir
	nameOutput, nameErr := nameCmd.Output()
	if nameErr == nil {
		name = strings.TrimSpace(string(nameOutput))
	}

	emailCmd := exec.Command("git", "config", "--local", "user.email")
	emailCmd.Dir = e.workingDir
	emailOutput, emailErr := emailCmd.Output()
	if emailErr == nil {
		email = strings.TrimSpace(string(emailOutput))
	}

	return name, email, nil
}

// GetCurrentBranch returns the current branch name.
func (e *Executor) GetCurrentBranch() (string, error) {
	output, err := e.run("branch", "--show-current")
	if err != nil {
		return "", err
	}
	if output == "" {
		// Might be in init state, try to get from HEAD
		output, err = e.run("rev-parse", "--abbrev-ref", "HEAD")
		if err != nil {
			return "main", nil // default assumption
		}
	}
	return output, nil
}

// Push pushes the current branch to origin.
func (e *Executor) Push(setUpstream bool) error {
	branch, err := e.GetCurrentBranch()
	if err != nil {
		return err
	}

	args := []string{"push"}
	if setUpstream {
		args = append(args, "-u", "origin", branch)
	}

	_, err = e.run(args...)
	return err
}

// HasUncommittedChanges checks if there are uncommitted changes.
func (e *Executor) HasUncommittedChanges() bool {
	cmd := exec.Command("git", "status", "--porcelain")
	cmd.Dir = e.workingDir

	output, err := cmd.Output()
	if err != nil {
		return false
	}

	return len(strings.TrimSpace(string(output))) > 0
}

// HasCommits checks if the repo has any commits.
func (e *Executor) HasCommits() bool {
	cmd := exec.Command("git", "rev-parse", "HEAD")
	cmd.Dir = e.workingDir

	return cmd.Run() == nil
}

// AddAll adds all files to staging.
func (e *Executor) AddAll() error {
	_, err := e.run("add", "-A")
	return err
}

// Commit creates a commit with the given message.
func (e *Executor) Commit(message string) error {
	_, err := e.run("commit", "-m", message)
	return err
}

// CommitEmpty creates an empty commit (for initial commits with no files).
func (e *Executor) CommitEmpty(message string) error {
	_, err := e.run("commit", "--allow-empty", "-m", message)
	return err
}

// GetRepoNameFromDir returns the repository name from the directory.
func GetRepoNameFromDir(dir string) string {
	return filepath.Base(dir)
}

// GetWorkingDir returns the current working directory.
func GetWorkingDir() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("failed to get working directory: %w", err)
	}
	return dir, nil
}
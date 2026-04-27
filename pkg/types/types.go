package types

// Account represents a GitHub account managed by gitrouter.
type Account struct {
	Name              string `yaml:"name" json:"name"`
	GitHubUser        string `yaml:"github_user" json:"github_user"`
	SSHHostAlias      string `yaml:"ssh_host_alias" json:"ssh_host_alias"`
	SSHKeyPath        string `yaml:"ssh_key_path" json:"ssh_key_path"`
	Email             string `yaml:"email" json:"email"`
	DefaultVisibility string `yaml:"default_visibility" json:"default_visibility"`
}

// Config represents the gitrouter configuration file.
type Config struct {
	Accounts []Account `yaml:"accounts"`
}

// SSHBlock represents an SSH config block managed by gitrouter.
type SSHBlock struct {
	AccountName  string
	HostAlias    string
	HostName     string // always "github.com"
	User         string // always "git"
	IdentityFile string
}

// SSHBlockCommentPrefix is the comment prefix that marks gitrouter-managed entries.
const SSHBlockCommentPrefix = "# gitrouter-managed: "

// NewSSHBlock creates a new SSHBlock for an account.
func NewSSHBlock(account *Account) *SSHBlock {
	return &SSHBlock{
		AccountName:  account.Name,
		HostAlias:    account.SSHHostAlias,
		HostName:     "github.com",
		User:         "git",
		IdentityFile: account.SSHKeyPath,
	}
}

// Serialize returns the SSH config representation of the block.
func (b *SSHBlock) Serialize() string {
	return SSHBlockCommentPrefix + b.AccountName + "\n" +
		"Host " + b.HostAlias + "\n" +
		"  HostName " + b.HostName + "\n" +
		"  User " + b.User + "\n" +
		"  IdentityFile " + b.IdentityFile + "\n" +
		"  IdentitiesOnly yes\n"
}
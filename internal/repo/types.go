package repo

import (
	"fmt"

	"github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/plumbing/client"
)

type AuthMethod string

const (
	AuthNone  AuthMethod = ""
	AuthSSH   AuthMethod = "ssh"
	AuthHTTPS AuthMethod = "https"
)

func (a AuthMethod) String() string { return string(a) }
func (a *AuthMethod) Type() string  { return "AuthMethod" }
func (a *AuthMethod) Set(v string) error {
	switch AuthMethod(v) {
	case AuthSSH, AuthHTTPS:
		*a = AuthMethod(v)
		return nil
	default:
		return fmt.Errorf("must be %q or %q", AuthSSH, AuthHTTPS)
	}
}

// GitConfig describes the source repository and authentication settings.
type GitConfig struct {
	Repo       string     `yaml:"repo" json:"repo"`
	Branch     string     `yaml:"branch" json:"branch"`
	RepoPath   string     `yaml:"repoPath" json:"repoPath"`
	AuthType   AuthMethod `yaml:"authType,omitempty" json:"authType,omitempty"`
	AuthSecret string     `yaml:"authSecret,omitempty" json:"authSecret,omitempty"`
	DiskPath   string     `yaml:"-"`
	auth       client.Option
	git        *git.Repository
}

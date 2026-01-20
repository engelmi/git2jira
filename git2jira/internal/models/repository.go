package models

import (
	"net/url"
	"strings"
)

type GitPlatform int

const (
	Gitlab GitPlatform = iota
	Github
	InvalidGitPlatform
)

func (g GitPlatform) ToStr() string {
	if g == Gitlab {
		return "GitLab"
	}
	if g == Github {
		return "GitHub"
	}
	return "Unknown"
}

func GitPlatformFromHost(host string) GitPlatform {
	if strings.Contains(host, "github") {
		return Github
	}
	if strings.Contains(host, "gitlab") {
		return Gitlab
	}
	return InvalidGitPlatform
}

type Repository struct {
	Platform       GitPlatform
	Scheme         string
	Host           string
	Namespaces     []string
	RepositoryName string
	URL            string
}

func ParseRepository(repo string) (*Repository, error) {
	u, err := url.Parse(repo)
	if err != nil {
		return nil, err
	}

	// Split path and remove empty segments
	parts := strings.FieldsFunc(u.Path, func(r rune) bool {
		return r == '/'
	})

	return &Repository{
		Platform:       GitPlatformFromHost(u.Host),
		Scheme:         u.Scheme,
		Host:           u.Host,
		Namespaces:     parts,
		RepositoryName: parts[len(parts)-1],
		URL:            repo,
	}, nil
}

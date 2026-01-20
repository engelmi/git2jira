package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Env  EnvConfig
	File FileConfig
}

type EnvConfig struct {
	JiraToken   string
	GithubToken string
	GitlabToken string
}

type JiraConfig struct {
	SyncTarget     string  `yaml:"sync_to"`
	AssignedTeam   *string `yaml:"assigned_team"`
	SubSystemGroup *string `yaml:"sub_system_group"`
}

type GitConfig struct {
	SyncLabel string `yaml:"sync_label"`
}

type RepoConfig struct {
	Name string     `yaml:"name"`
	URL  string     `yaml:"url"`
	Jira JiraConfig `yaml:"jira"`
	Git  GitConfig  `yaml:"git"`
}

type FileConfig struct {
	Version     string       `yaml:"version"`
	JiraBaseURL string       `yaml:"jira"`
	Repos       []RepoConfig `yaml:"repos"`
}

func Load(file string) (*Config, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}

	var fileCfg FileConfig
	if err := yaml.Unmarshal(data, &fileCfg); err != nil {
		return nil, err
	}

	return &Config{
		File: fileCfg,
		Env: EnvConfig{
			JiraToken:   os.Getenv("API_JIRA_TOKEN"),
			GithubToken: os.Getenv("API_GITHUB_TOKEN"),
			GitlabToken: os.Getenv("API_GITLAB_TOKEN"),
		},
	}, nil
}

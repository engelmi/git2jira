package service

import (
	"fmt"
	"log/slog"

	"github.com/engelmi/git2jira/git2jira/internal/api"
	"github.com/engelmi/git2jira/git2jira/internal/api/github"
	"github.com/engelmi/git2jira/git2jira/internal/api/gitlab"
	"github.com/engelmi/git2jira/git2jira/internal/api/jira"
	"github.com/engelmi/git2jira/git2jira/internal/config"
	"github.com/engelmi/git2jira/git2jira/internal/models"
)

type SyncService struct {
	Config *config.Config
}

func New(conf *config.Config) SyncService {
	return SyncService{
		Config: conf,
	}
}

const ISSUE_PROPERTY_KEY = "git2jira"

func detectNotSyncedGitIssues(gitIssues []models.GitIssue, jiraIssues []models.JiraIssue) []models.GitIssue {
	// Detect git issues not yet in jira (marked by the property)
	var issuesToSync []models.GitIssue
	for _, gitIssue := range gitIssues {
		found := false

		for _, jiraIssue := range jiraIssues {
			if jiraIssue.Property != nil && jiraIssue.Property.Value == gitIssue.ID {
				found = true
				break
			}
		}

		if !found {
			issuesToSync = append(issuesToSync, gitIssue.Clone())
		}
	}
	return issuesToSync
}

func (srv SyncService) SyncIssue(repoConf config.RepoConfig) error {
	slog.Info(fmt.Sprintf("Synchronizing git issues from %s to jira %s", repoConf.Name, repoConf.Jira.SyncTarget))
	if true {
		return fmt.Errorf("Not yet implemented")
	}
	r, err := models.ParseRepository(repoConf.URL)
	if err != nil {
		return err
	}

	var gitClient api.GitPlatformClient
	if r.Platform == models.Gitlab {
		gitClient = gitlab.NewClient(srv.Config.Env.GitlabToken, r)
	} else if r.Platform == models.Github {
		gitClient = github.NewClient(srv.Config.Env.GithubToken, r)
	} else {
		return fmt.Errorf("No supported git platform detect")
	}
	slog.Info(fmt.Sprintf("Syncing %s issues for %s with label %s to %s", r.Platform.ToStr(), repoConf.Name, repoConf.Git.SyncLabel, repoConf.Jira.SyncTarget))

	// --------------------------------------------
	// 1. fetch gitlab issues-> common issues model
	slog.Info(fmt.Sprintf("Fetching Gitlab issues from %s", repoConf.URL))
	_, gitIssues, err := gitClient.GetIssues(
		api.IssueQueryOptions{
			Labels: []string{repoConf.Git.SyncLabel},
		})
	if err != nil {
		return err
	}
	slog.Info(fmt.Sprintf("Found %d issues with label %s in %s", len(gitIssues), repoConf.Git.SyncLabel, repoConf.Name))

	// --------------------------------------------
	// 2. fetch jira issues of epic (sync_to) + properties  -> common jira model
	slog.Info(fmt.Sprintf("Fetching Jira issues for %s", repoConf.Jira.SyncTarget))
	jiraClient := jira.NewClient(srv.Config.File.JiraBaseURL, srv.Config.Env.JiraToken)
	jiraIssues, err := jiraClient.GetChildIssuesWithProperty(repoConf.Jira.SyncTarget, ISSUE_PROPERTY_KEY)
	if err != nil {
		return err
	}
	slog.Info(fmt.Sprintf("Found %d existing jira tasks in %s", len(jiraIssues), repoConf.Jira.SyncTarget))

	// --------------------------------------------
	// 3. Create new Jira issues for not yet synced git issues
	issuesToSync := detectNotSyncedGitIssues(gitIssues, jiraIssues)
	slog.Info(fmt.Sprintf("%d git issues in %s without jira task in %s", len(issuesToSync), repoConf.Name, repoConf.Jira.SyncTarget))
	// If git issues are not yet found in jira, create them (with property)
	if len(issuesToSync) > 0 {
		err := jiraClient.CreateNewIssues(repoConf.Jira.SyncTarget, repoConf.Jira.AssignedTeam, repoConf.Jira.SubSystemGroup, issuesToSync, ISSUE_PROPERTY_KEY)
		if err != nil {
			return err
		}
	}

	return nil
}

func (srv SyncService) SyncIssues(cliRepo string) error {
	for _, repoConf := range srv.Config.File.Repos {
		if cliRepo != "" && (cliRepo != repoConf.Name || cliRepo != repoConf.URL) {
			continue
		}

		err := srv.SyncIssue(repoConf)
		if err != nil {
			return err
		}
	}
	return nil
}

func (srv SyncService) SyncIssueComments(repoConf config.RepoConfig) error {
	slog.Info(fmt.Sprintf("Synchronizing git issue comments from %s to jira %s", repoConf.Name, repoConf.Jira.SyncTarget))
	return fmt.Errorf("Not implemented")
}

func (srv SyncService) SyncIssuesComments(cliRepo string) error {
	for _, repoConf := range srv.Config.File.Repos {
		if cliRepo != "" && (cliRepo != repoConf.Name || cliRepo != repoConf.URL) {
			continue
		}

		err := srv.SyncIssueComments(repoConf)
		if err != nil {
			return err
		}
	}
	return nil
}

func (srv SyncService) Sync(repo string) error {

	for _, repoConf := range srv.Config.File.Repos {
		if repo != "" && (repo != repoConf.Name || repo != repoConf.URL) {
			continue
		}

		err := srv.SyncIssue(repoConf)
		if err != nil {
			return err
		}
		err = srv.SyncIssueComments(repoConf)
		if err != nil {
			return err
		}
	}

	return nil
}

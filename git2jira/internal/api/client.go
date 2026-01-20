package api

import "github.com/engelmi/git2jira/git2jira/internal/models"

type IssueQueryOptions struct {
	AssigneeID *int
	AuthorID   *int
	IIDS       []int
	Labels     []string
	Milestone  *string
	State      *string
}

type IssueCommentsQueryOptions struct {
	ShowComments bool
	ShowActivity bool
}

type GitPlatformClient interface {
	GetIssues(opts IssueQueryOptions) (int, []models.GitIssue, error)
	GetIssueComments(projectID int, issueID string, opts IssueCommentsQueryOptions) ([]models.GitComment, error)
	GetIssuesWithComments(issueOpts IssueQueryOptions, noteOpts IssueCommentsQueryOptions) ([]models.GitIssue, error)
}

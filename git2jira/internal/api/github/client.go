package github

import (
	"fmt"
	"net/http"

	"github.com/engelmi/git2jira/git2jira/internal/api"
	"github.com/engelmi/git2jira/git2jira/internal/models"
)

type Client struct {
	Client *http.Client

	apiToken string
	repo     *models.Repository
}

func NewClient(apiToken string, r *models.Repository) *Client {
	return &Client{
		Client: &http.Client{},

		apiToken: apiToken,
		repo:     r,
	}
}

func (c *Client) GetIssues(opts api.IssueQueryOptions) (int, []models.GitIssue, error) {
	return -1, nil, fmt.Errorf("Not implemented")
}

func (c *Client) GetIssueComments(projectID int, issueID string, opts api.IssueCommentsQueryOptions) ([]models.GitComment, error) {
	return nil, fmt.Errorf("Not implemented")
}

func (c *Client) GetIssuesWithComments(issueOpts api.IssueQueryOptions, noteOpts api.IssueCommentsQueryOptions) ([]models.GitIssue, error) {
	return nil, fmt.Errorf("Not implemented")
}

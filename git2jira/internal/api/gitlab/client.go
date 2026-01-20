package gitlab

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/engelmi/git2jira/git2jira/internal/api"
	"github.com/engelmi/git2jira/git2jira/internal/models"
)

type Client struct {
	Client *http.Client

	apiToken string
	repo     *models.Repository

	apiURLBase    string
	apiURLProject string
}

func NewClient(apiToken string, r *models.Repository) *Client {
	baseURL := fmt.Sprintf("%s://%s/api/v4", r.Scheme, r.Host)

	project := strings.Join(r.Namespaces, "%2F")
	projectURL := fmt.Sprintf("%s/projects/%s", baseURL, project)

	return &Client{
		Client: &http.Client{},

		apiToken:      apiToken,
		repo:          r,
		apiURLBase:    baseURL,
		apiURLProject: projectURL,
	}
}

func (c *Client) IssuesURL(projectID int) string {
	return fmt.Sprintf("%s/projects/%d/issues", c.apiURLBase, projectID)
}

func (c *Client) NotesURL(projectID int, issueIID string) string {
	issueBaseURL := c.IssuesURL(projectID)
	return fmt.Sprintf("%s/%s/notes", issueBaseURL, issueIID)
}

func (c *Client) getProject() (*ProjectResponse, error) {
	req, err := NewGETRequest(c.apiURLProject, c.apiToken)
	if err != nil {
		return nil, err
	}

	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Failed to fetch project at '%s', status: %s", c.apiURLProject, resp.Status)
	}

	var proj ProjectResponse
	if err := json.NewDecoder(resp.Body).Decode(&proj); err != nil {
		return nil, err
	}
	return &proj, nil
}

func (c *Client) GetIssues(opts api.IssueQueryOptions) (int, []models.GitIssue, error) {
	proj, err := c.getProject()
	if err != nil {
		return -1, nil, err
	}
	issues, err := c.GetIssuesByProjectID(proj.ID, opts)
	if err != nil {
		return -1, nil, err
	}
	return proj.ID, issues, err
}

func (c *Client) GetIssuesByProjectID(projectID int, opts api.IssueQueryOptions) ([]models.GitIssue, error) {
	slog.Debug(fmt.Sprintf("Fetching issues for project with ID %d...", projectID))

	req, err := NewIssueGetRequest(c.apiToken, c.IssuesURL((projectID)), opts)
	if err != nil {
		return nil, err
	}

	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Failed to fetch issues for '%s', status: %s", req.RequestURI, resp.Status)
	}

	var issues IssuesResponse
	if err := json.NewDecoder(resp.Body).Decode(&issues); err != nil {
		return nil, err
	}

	return issues.MapToModelIssues(), nil
}

func (c *Client) GetIssueComments(projectID int, issueID string, opts api.IssueCommentsQueryOptions) ([]models.GitComment, error) {
	slog.Debug(fmt.Sprintf("Fetching notes for issue %s in project %d...", issueID, projectID))

	req, err := NewIssueNotesGetRequest(c.apiToken, c.NotesURL(projectID, issueID), opts)
	if err != nil {
		return nil, err
	}

	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Failed to fetch issue notes for '%s', status: %s", req.RequestURI, resp.Status)
	}

	var notes NotesResponse
	if err := json.NewDecoder(resp.Body).Decode(&notes); err != nil {
		return nil, err
	}

	return notes.MapToModelComments(), nil
}

func (c *Client) GetIssuesWithComments(issueOpts api.IssueQueryOptions, noteOpts api.IssueCommentsQueryOptions) ([]models.GitIssue, error) {
	projectID, issues, err := c.GetIssues(issueOpts)
	if err != nil {
		return nil, err
	}

	for i, issue := range issues {
		comments, err := c.GetIssueComments(projectID, issue.ID, noteOpts)
		if err != nil {
			return nil, err
		}
		issues[i].Comments = comments
	}

	return issues, nil
}

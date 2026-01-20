package jira

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"

	"github.com/engelmi/git2jira/git2jira/internal/models"
)

type Client struct {
	Client *http.Client

	apiToken string

	baseURL    string
	apiURLBase string
}

func NewClient(baseURL string, apiToken string) *Client {
	// Use API v2 for now
	apiURLBase := fmt.Sprintf("%s/rest/api/2", baseURL)

	return &Client{
		Client: &http.Client{},

		apiToken:   apiToken,
		baseURL:    baseURL,
		apiURLBase: apiURLBase,
	}
}

/****************************/
/*** URLs                 ***/
/****************************/

func (c *Client) IssueBaseURL() string {
	return fmt.Sprintf("%s/issue", c.apiURLBase)
}

func (c *Client) IssueBaseBulkURL() string {
	return fmt.Sprintf("%s/bulk", c.IssueBaseURL())
}

func (c *Client) IssueURL(issueKey string) string {
	return fmt.Sprintf("%s/issue/%s", c.apiURLBase, issueKey)
}

func (c *Client) IssuePropertiesURL(issueKey string) string {
	return fmt.Sprintf("%s/properties", c.IssueURL(issueKey))
}

func (c *Client) IssuePropertyURL(issueKey string, propKey string) string {
	return fmt.Sprintf("%s/%s", c.IssuePropertiesURL(issueKey), propKey)
}

func (c *Client) IssueCommentsURL(issueKey string) string {
	return fmt.Sprintf("%s/comment", c.IssueURL(issueKey))
}

func (c *Client) IssueCommentPropertiesURL(commendID string) string {
	return fmt.Sprintf("%s/comment/%s/properties", c.apiURLBase, commendID)
}

func (c *Client) IssueCommentPropertyURL(commentID string, propKey string) string {
	return fmt.Sprintf("%s/%s", c.IssueCommentPropertiesURL(commentID), propKey)
}

func (c *Client) SearchURL(jql string) string {
	return fmt.Sprintf("%s/search?jql=%s", c.apiURLBase, url.QueryEscape(jql))
}

/****************************/
/*** API Functions        ***/
/****************************/

func (c *Client) GetIssue(issueKey string) (*IssueResponse, error) {
	req, err := NewGETRequest(c.IssueURL(issueKey), c.apiToken)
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

	var issue IssueResponse
	if err := json.NewDecoder(resp.Body).Decode(&issue); err != nil {
		return nil, err
	}

	return &issue, nil
}

func (c *Client) GetIssueComments(issueKey string) (*CommentsResponse, error) {
	req, err := NewGETRequest(c.IssueCommentsURL(issueKey), c.apiToken)
	if err != nil {
		return nil, err
	}

	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Failed to fetch comments for issue '%s', status: %s", issueKey, resp.Status)
	}

	var comments CommentsResponse
	if err := json.NewDecoder(resp.Body).Decode(&comments); err != nil {
		return nil, err
	}

	return &comments, nil
}

func (c *Client) CreateIssueComment(issueKey string, body string) (*CommentResponse, error) {
	req, err := NewPOSTRequest(c.IssueCommentsURL(issueKey), CreateIssueCommentRequest{Body: body}, c.apiToken)
	if err != nil {
		return nil, err
	}

	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("Failed to create comment for issue '%s', status: %s", issueKey, resp.Status)
	}

	var comments CommentResponse
	if err := json.NewDecoder(resp.Body).Decode(&comments); err != nil {
		return nil, err
	}

	return &comments, nil
}

func (c *Client) UpdateIssueCommentProperty(commentID string, key string, value string) error {
	req, err := NewPUTRequest(c.IssueCommentPropertyURL(commentID, key), value, c.apiToken)
	if err != nil {
		return err
	}

	resp, err := c.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("Failed to add/update property of comment '%s', status: %s", commentID, resp.Status)
	}

	return nil
}

func (c *Client) GetIssueCommentProperty(commentID string, propKey string) (*PropertyResponse, error) {
	req, err := NewGETRequest(c.IssueCommentPropertyURL(commentID, propKey), c.apiToken)
	if err != nil {
		return nil, err
	}

	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Failed to fetch property '%s' for comment '%s', status: %s", propKey, commentID, resp.Status)
	}

	var property PropertyResponse
	if err := json.NewDecoder(resp.Body).Decode(&property); err != nil {
		return nil, err
	}

	return &property, nil
}

func (c *Client) UpdateIssueProperty(issueKey string, propKey string, value string) error {
	req, err := NewPUTRequest(c.IssueCommentPropertyURL(issueKey, propKey), value, c.apiToken)
	if err != nil {
		return err
	}

	resp, err := c.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("Failed to add/update property of issue '%s', status: %s", issueKey, resp.Status)
	}

	return nil
}

func (c *Client) GetIssueProperty(issueKey string, propKey string) (*PropertyResponse, error) {
	req, err := NewGETRequest(c.IssuePropertyURL(issueKey, propKey), c.apiToken)
	if err != nil {
		return nil, err
	}

	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Failed to fetch property '%s' for issue '%s', status: %s", propKey, issueKey, resp.Status)
	}

	var property PropertyResponse
	if err := json.NewDecoder(resp.Body).Decode(&property); err != nil {
		return nil, err
	}

	return &property, nil
}

func (c *Client) GetChildIssues(issueKey string) ([]models.JiraIssue, error) {
	url := c.SearchURL(fmt.Sprintf("\"Parent Link\" in (%s)", issueKey))

	req, err := NewGETRequest(url, c.apiToken)
	if err != nil {
		return nil, err
	}

	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Failed to perform search: '%s', status: %s", url, resp.Status)
	}

	var search SearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&search); err != nil {
		return nil, err
	}

	return search.MapToModelJiraIssues(), nil
}

func (c *Client) GetChildIssuesWithProperty(issueKey string, propKey string) ([]models.JiraIssue, error) {
	issues, err := c.GetChildIssues(issueKey)
	if err != nil {
		return nil, err
	}

	for i, issue := range issues {
		prop, err := c.GetIssueProperty(issue.Key, propKey)
		if err != nil {
			slog.Debug(fmt.Sprintf("Failed to get property for %s: %s", issue.Key, err.Error()))
			continue
		}
		issues[i].Property = &models.JiraProperty{
			Key:   prop.Key,
			Value: prop.Value,
		}
	}

	var filteredIssues []models.JiraIssue
	for _, issue := range issues {
		if issue.Property != nil {
			filteredIssues = append(filteredIssues, issue)
		}
	}

	return filteredIssues, nil
}

func (c *Client) CreateNewIssues(jiraParentKey string, assignedTeam *string, subsystemgroup *string, issues []models.GitIssue, propKey string) error {
	for _, gitIssue := range issues {
		url := c.IssueBaseURL()
		data, err := NewIssueCreateFromGitIssueModel(jiraParentKey, assignedTeam, subsystemgroup, gitIssue)
		if err != nil {
			return err
		}

		req, err := NewPOSTRequest(url, data, c.apiToken)
		if err != nil {
			return err
		}

		resp, err := c.Client.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusCreated {
			return fmt.Errorf("Failed to create jira issue with parent %s: '%s', status: %s", jiraParentKey, url, resp.Status)
		}

		var newIssue IssueCreatedResponse
		if err := json.NewDecoder(resp.Body).Decode(&newIssue); err != nil {
			return err

		}
		// Update sync property of new jira issues
		err = c.UpdateIssueProperty(newIssue.Key, propKey, gitIssue.ID)
		if err != nil {
			return err
		}
	}
	return nil
}

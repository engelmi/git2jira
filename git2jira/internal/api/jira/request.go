package jira

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/engelmi/git2jira/git2jira/internal/models"
)

func NewGETRequest(url string, apiToken string) (*http.Request, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+apiToken)
	req.Header.Set("Accept", "application/json")

	return req, nil
}

type CreateIssueCommentRequest struct {
	Body string `json:"body"`
}

func NewPOSTRequest(url string, data interface{}, apiToken string) (*http.Request, error) {
	buf := new(bytes.Buffer)
	json.NewEncoder(buf).Encode(data)

	req, err := http.NewRequest("POST", url, buf)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+apiToken)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	return req, nil
}

func NewPUTRequest(url string, data interface{}, apiToken string) (*http.Request, error) {
	buf := new(bytes.Buffer)
	json.NewEncoder(buf).Encode(data)

	req, err := http.NewRequest("PUT", url, buf)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+apiToken)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	return req, nil
}

type IssueCreateProjectFieldRequest struct {
	Key string `json:"key"`
}

type IssueCreateIssueTypeFieldRequest struct {
	Name string `json:"name"`
}

type SimpleValueField struct {
	Value string `json:"value"`
}

type IssueCreateFieldsRequest struct {
	Project        IssueCreateProjectFieldRequest   `json:"project"`
	Summary        string                           `json:"summary"`
	Description    string                           `json:"description"`
	IssueType      IssueCreateIssueTypeFieldRequest `json:"issuetype"`
	ParentEpic     string                           `json:"customfield_12311140"`
	AssignedTeam   *SimpleValueField                `json:"customfield_12326540"`
	SubSystemGroup *SimpleValueField                `json:"customfield_12320851"`
}

type IssueCreateRequest struct {
	Fields IssueCreateFieldsRequest `json:"fields"`
}

type IssueCreateSingleRequest struct {
	Entry IssueCreateRequest `json:"issueUpdates"`
}

type IssueCreateBulkEntryRequest struct {
	New IssueCreateFieldsRequest `json:"fields"`
}

type IssueCreateBulkRequest struct {
	Entries []IssueCreateBulkEntryRequest `json:"issueUpdates"`
}

func NewBulkIssueCreateFromGitIssueModel(jiraParentIssue string, assignedTeam *string, subsystemgroup *string, issues []models.GitIssue) (IssueCreateBulkRequest, error) {
	entries := make([]IssueCreateBulkEntryRequest, len(issues))

	parts := strings.Split(jiraParentIssue, "-")
	if len(parts) != 2 {
		return IssueCreateBulkRequest{}, fmt.Errorf("Jira Parent '%s' not valid. Must be <project>-<key>.", jiraParentIssue)
	}

	for i, issue := range issues {
		var assignedTeamField *SimpleValueField
		if assignedTeam != nil {
			assignedTeamField = &SimpleValueField{
				Value: *assignedTeam,
			}
		}
		var subSystemGroupField *SimpleValueField
		if subsystemgroup != nil {
			subSystemGroupField = &SimpleValueField{
				Value: *subsystemgroup,
			}
		}

		entries[i] = IssueCreateBulkEntryRequest{
			New: IssueCreateFieldsRequest{
				Project: IssueCreateProjectFieldRequest{
					Key: parts[0],
				},
				Summary:     issue.Title,
				Description: issue.Body,
				IssueType: IssueCreateIssueTypeFieldRequest{
					Name: "Task",
				},
				ParentEpic:     jiraParentIssue,
				AssignedTeam:   assignedTeamField,
				SubSystemGroup: subSystemGroupField,
			},
		}
	}

	return IssueCreateBulkRequest{
		Entries: entries,
	}, nil
}

func NewIssueCreateFromGitIssueModel(jiraParentIssue string, assignedTeam *string, subsystemgroup *string, issue models.GitIssue) (IssueCreateSingleRequest, error) {
	parts := strings.Split(jiraParentIssue, "-")
	if len(parts) != 2 {
		return IssueCreateSingleRequest{}, fmt.Errorf("Jira Parent '%s' not valid. Must be <project>-<key>.", jiraParentIssue)
	}

	var assignedTeamField *SimpleValueField
	if assignedTeam != nil {
		assignedTeamField = &SimpleValueField{
			Value: *assignedTeam,
		}
	}
	var subSystemGroupField *SimpleValueField
	if subsystemgroup != nil {
		subSystemGroupField = &SimpleValueField{
			Value: *subsystemgroup,
		}
	}

	return IssueCreateSingleRequest{
		Entry: IssueCreateRequest{
			Fields: IssueCreateFieldsRequest{
				Project: IssueCreateProjectFieldRequest{
					Key: parts[0],
				},
				Summary:     issue.Title,
				Description: issue.Body,
				IssueType: IssueCreateIssueTypeFieldRequest{
					Name: "Task",
				},
				ParentEpic:     jiraParentIssue,
				AssignedTeam:   assignedTeamField,
				SubSystemGroup: subSystemGroupField,
			},
		},
	}, nil
}

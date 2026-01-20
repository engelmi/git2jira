package jira

import (
	"github.com/engelmi/git2jira/git2jira/internal/models"
)

type PropertyResponse struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type CommentResponse struct {
	ID   string `json:"id"`
	Body string `json:"body"`
}

type CommentsResponse struct {
	Comments []CommentResponse `json:"comments"`
}

type CommentFieldResponse struct {
	CommentsResponse
	Total int `json:"total"`
}

type User struct {
	Name        string `json:"name"`
	DisplayName string `json:"displayName"`
	Key         string `json:"key"`
	Email       string `json:"emailAddress"`
}

type Status struct {
	Name string `json:"name"`
}

type CustomFieldAssignedTeam struct {
	ID    string `json:"id"`
	Value string `json:"value"`
}

type FieldsResponse struct {
	CommentField  CommentFieldResponse    `json:"comment"`
	AssignedTeam  CustomFieldAssignedTeam `json:"customfield_12326540"`
	ParentEpic    string                  `json:"customfield_12311140"`
	ParentFeature string                  `json:"customfield_12313140"`
	Assignee      User                    `json:"assignee"`
	Creator       User                    `json:"creator"`
	Reporter      User                    `json:"reporter"`
	Summary       string                  `json:"summary"`
	Description   string                  `json:"description"`
	Status        Status                  `json:"status"`
}

type Issues []IssueResponse
type IssueResponse struct {
	ID     string         `json:"id"`
	Key    string         `json:"key"`
	Fields FieldsResponse `json:"fields"`
}

type SearchResponse struct {
	Total  int    `json:"total"`
	Issues Issues `json:"issues"`
}

func (s SearchResponse) MapToModelJiraIssues() []models.JiraIssue {
	mapped := make([]models.JiraIssue, len(s.Issues))
	for i, resp := range s.Issues {
		mapped[i] = models.JiraIssue{
			Key:    resp.Key,
			Status: resp.Fields.Status.Name,
		}
	}
	return mapped
}

type IssueCreatedResponse struct {
	ID   string `json:"id"`
	Key  string `json:"key"`
	Self string `json:"self"`
}

type BulkIssueCreatedResponse struct {
	Issues IssueCreatedResponse `json:"issues"`
}

package gitlab

import (
	"strconv"

	"github.com/engelmi/git2jira/git2jira/internal/models"
)

type ProjectResponse struct {
	ID int `json:"id"`
}

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
}

type IssuesResponse []IssueResponse
type IssueResponse struct {
	IID         int      `json:"iid"`
	State       string   `json:"state"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Labels      []string `json:"labels"`
	Author      User     `json:"author"`
}

func (i IssuesResponse) MapToModelIssues() []models.GitIssue {
	mapped := make([]models.GitIssue, len(i))
	for i, resp := range i {
		mapped[i] = models.GitIssue{
			ID:    strconv.Itoa(resp.IID),
			Title: resp.Title,
			Body:  resp.Description,
			State: resp.State,
			Author: models.GitUser{
				ID:       resp.Author.ID,
				Username: resp.Author.Username,
			},
			Comments: []models.GitComment{},
		}
	}
	return mapped
}

type NotesResponse []NoteResponse
type NoteResponse struct {
	ID     int    `json:"id"`
	Body   string `json:"body"`
	Author User   `json:"author"`
}

func (i NotesResponse) MapToModelComments() []models.GitComment {
	mapped := make([]models.GitComment, len(i))
	for i, resp := range i {
		mapped[i] = models.GitComment{
			ID:   strconv.Itoa(resp.ID),
			Body: resp.Body,
			Author: models.GitUser{
				ID:       resp.Author.ID,
				Username: resp.Author.Username,
			},
		}
	}
	return mapped
}

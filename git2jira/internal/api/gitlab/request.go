package gitlab

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/engelmi/git2jira/git2jira/internal/api"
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

func NewIssueGetRequest(apiToken string, url string, opts api.IssueQueryOptions) (*http.Request, error) {
	url = url + "?"
	if opts.AssigneeID != nil {
		url = fmt.Sprintf("%sassignee_id=%d&", url, *opts.AssigneeID)
	}
	if opts.AuthorID != nil {
		url = fmt.Sprintf("%sauthor_id=%d&", url, *opts.AuthorID)
	}
	if opts.IIDS != nil {
		for _, iid := range opts.IIDS {
			url = fmt.Sprintf("%siids[]=%d&", url, iid)
		}
	}
	if opts.Labels != nil {
		labels := strings.Join(opts.Labels, ",")
		url = fmt.Sprintf("%slabels=%s&", url, labels)
	}
	if opts.Milestone != nil {
		url = fmt.Sprintf("%smilestone=%s&", url, *opts.Milestone)
	}
	if opts.State != nil {
		url = fmt.Sprintf("%sstate=%s&", url, *opts.State)
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+apiToken)
	req.Header.Set("Accept", "application/json")

	return req, nil
}

func NewIssueNotesGetRequest(apiToken string, url string, opts api.IssueCommentsQueryOptions) (*http.Request, error) {
	url = url + "?"
	if opts.ShowActivity && opts.ShowComments {
		url = fmt.Sprintf("%sactivity_filter=all_notes", url)
	} else if opts.ShowActivity {
		url = fmt.Sprintf("%sactivity_filter=only_activity", url)
	} else if opts.ShowComments {
		url = fmt.Sprintf("%sactivity_filter=only_comments", url)
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+apiToken)
	req.Header.Set("Accept", "application/json")

	return req, nil
}

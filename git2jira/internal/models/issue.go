package models

type GitUser struct {
	ID       int
	Username string
}

type GitComment struct {
	ID     string
	Body   string
	Author GitUser
}

func (g GitComment) Clone() GitComment {
	clone := g
	clone.Author = GitUser{
		ID:       g.Author.ID,
		Username: g.Author.Username,
	}
	return clone
}

type GitIssue struct {
	ID    string
	Title string
	Body  string
	State string

	Author   GitUser
	Comments []GitComment
}

func (g GitIssue) Clone() GitIssue {
	clone := g
	clone.Author = GitUser{
		ID:       g.Author.ID,
		Username: g.Author.Username,
	}
	clone.Comments = make([]GitComment, len(g.Comments))
	for i, comment := range g.Comments {
		clone.Comments[i] = comment.Clone()
	}
	return clone
}

type JiraProperty struct {
	Key   string
	Value string
}

type JiraIssue struct {
	Key      string
	Status   string
	Property *JiraProperty
}

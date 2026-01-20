clean:
	rm -f git2jira

build:
	go build -o ./git2jira git2jira/cmd/main.go

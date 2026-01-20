# git2jira

Synchronize your GitLab or GitHub issues and comments to Jira.

## Configuration

### For system access

In order to enable `git2jira` to access the systems, Private Access Tokens (PAT) are required to be in the local environment:

```bash
export API_JIRA_TOKEN="<your-jira-token>"
export API_GITHUB_TOKEN="<your-github-token>"
export API_GITLAB_TOKEN="<your-gitlab-token>"
```

### For Synchronization

By default, `git2jira` reads the `.sync.yaml` in the current directory. Using the `--conf` flag, this can be changed. 

The file contains the Jira base URL to synchronize the git issues and comments to and a list of repositories. For each repository, various settings can be done such as the label of issues in GitLab or GitHub qualifying it to be synchronized to Jira. 
The following shows an example of such a configuration file:

```yaml
version: "1.0.0"
jira: "https://issues.redhat.com"
repos:
  - name: "selcraft"
    url: "https://gitlab.com/CentOS/automotive/src/selcraft"
    jira:
      sync_to: "VROOM-36898"
      assigned_team: "rhivos-pdr-fda"
      sub_system_group: "rhivos-pdr"
    git:
      sync_label: "jira"

```
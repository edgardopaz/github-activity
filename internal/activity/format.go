package activity

import (
	"fmt"
	"strings"

	"github.com/edgardopaz/github-activity/internal/github"
)

// Format turns a single GitHub event into a human-readable line.
// Unknown event types fall back to a generic description so nothing is dropped.
func Format(e github.Event) string {
	repo := e.Repo.Name

	switch e.Type {
	case "PushEvent":
		if b := branch(e.Payload.Ref); b != "" {
			return fmt.Sprintf("Pushed to %s in %s", b, repo)
		}
		return fmt.Sprintf("Pushed to %s", repo)
	case "WatchEvent":
		return fmt.Sprintf("Starred %s", repo)
	case "ForkEvent":
		return fmt.Sprintf("Forked %s", repo)
	case "CreateEvent":
		return fmt.Sprintf("Created %s in %s", refType(e.Payload.RefType), repo)
	case "DeleteEvent":
		return fmt.Sprintf("Deleted %s in %s", refType(e.Payload.RefType), repo)
	case "IssuesEvent":
		return fmt.Sprintf("%s an issue in %s", actionVerb(e.Payload.Action), repo)
	case "IssueCommentEvent":
		return fmt.Sprintf("Commented on an issue in %s", repo)
	case "PullRequestEvent":
		return fmt.Sprintf("%s a pull request in %s", actionVerb(e.Payload.Action), repo)
	case "PublicEvent":
		return fmt.Sprintf("Made %s public", repo)
	default:
		return fmt.Sprintf("%s in %s", e.Type, repo)
	}
}

// FormatAll renders a slice of events as a bulleted list, one event per line.
func FormatAll(events []github.Event) string {
	if len(events) == 0 {
		return "No recent activity found."
	}

	var b strings.Builder
	for _, e := range events {
		fmt.Fprintf(&b, "- %s\n", Format(e))
	}
	return b.String()
}

// branch extracts the branch name from a git ref like "refs/heads/main".
func branch(ref string) string {
	return strings.TrimPrefix(ref, "refs/heads/")
}

// refType defaults to "something" when GitHub omits the ref_type field.
func refType(t string) string {
	if t == "" {
		return "something"
	}
	return t
}

// actionVerb capitalizes the payload action (e.g. "opened" -> "Opened").
func actionVerb(action string) string {
	if action == "" {
		return "Updated"
	}
	return strings.ToUpper(action[:1]) + action[1:]
}

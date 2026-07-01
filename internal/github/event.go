package github

import "time"

// Event is one item from GET /users/{user}/events.
type Event struct {
	ID        string    `json:"id"`
	Type      string    `json:"type"`       // "PushEvent", "WatchEvent", "IssuesEvent", ...
	Actor     Actor     `json:"actor"`
	Repo      Repo      `json:"repo"`
	Payload   Payload   `json:"payload"`
	Public    bool      `json:"public"`
	CreatedAt time.Time `json:"created_at"` // Go parses the RFC3339 timestamp automatically
}

type Actor struct {
	Login string `json:"login"`
	URL   string `json:"url"`
}

type Repo struct {
	Name string `json:"name"` // "owner/repo"
	URL  string `json:"url"`
}

// Payload is a grab-bag: different event types fill in different fields.
// Fields that don't apply to a given event just stay at their zero value.
type Payload struct {
	Action  string   `json:"action"`   // IssuesEvent: "opened" / "closed"
	Ref     string   `json:"ref"`      // branch or tag for some events
	RefType string   `json:"ref_type"` // "branch", "tag", "repository"
	Size    int      `json:"size"`     // PushEvent: number of commits
	Commits []Commit `json:"commits"`  // PushEvent
}

type Commit struct {
	Message string `json:"message"`
}
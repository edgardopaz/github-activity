package github

import (
	"fmt"
	"encoding/json"
	"net/http"
	"time"
	"errors"
)

func GetUserEvents(user string) ([]Event, error) {
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	url := fmt.Sprintf("https://api.github.com/users/%s/events", user)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		fmt.Printf("Failed to create request: %v\n", err)
		return nil, err
	}

	req.Header.Set("User-Agent", "github-activity/1.0")
	req.Header.Set("Accept", "application/vnd.github.v3+json")

	// req.Header.Set("Authorization", "Bearer {token}")
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("Request execution failed: %v\n", err)
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Printf("Github APi returned an error status:  %d\n", resp.StatusCode)
		return nil, errors.New(fmt.Sprintf("Github API returned an error status: %d", resp.StatusCode))
	}

	var events []Event
	if err := json.NewDecoder(resp.Body).Decode(&events); err != nil {
		fmt.Printf("Failed to decode events: %v\n", err)
		return nil, errors.New(fmt.Sprintf("Failed to decode events: %v", err))
	}
	return events, nil
}
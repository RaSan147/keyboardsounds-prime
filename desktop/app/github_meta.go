package app

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	githubRepoOwner = "RaSan147"
	githubRepoName  = "keyboardsounds-prime"
)

var githubRepoHTTPClient = &http.Client{Timeout: 10 * time.Second}

// GitHubRepoSummary holds public repo counters from the GitHub REST API (no telemetry).
type GitHubRepoSummary struct {
	Stars int `json:"stars"`
	Forks int `json:"forks"`
}

// FetchGitHubRepoSummary returns star and fork counts for the configured repository.
func FetchGitHubRepoSummary() (*GitHubRepoSummary, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s", githubRepoOwner, githubRepoName)
	resp, err := githubRepoHTTPClient.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github api: %s", resp.Status)
	}
	var repo struct {
		StargazersCount int `json:"stargazers_count"`
		ForksCount      int `json:"forks_count"`
	}
	if err := json.Unmarshal(body, &repo); err != nil {
		return nil, err
	}
	return &GitHubRepoSummary{Stars: repo.StargazersCount, Forks: repo.ForksCount}, nil
}

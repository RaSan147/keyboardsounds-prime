package app

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

const (
	githubRepoOwner = "RaSan147"
	githubRepoName  = "keyboardsounds-prime"
)

var githubRepoHTTPClient = &http.Client{Timeout: 10 * time.Second}

// GitHub requires a non-empty User-Agent; anonymous requests without one may fail or return errors.
const githubAPIUserAgent = "KeyboardSoundsPrime (https://keyboardsounds.pro)"

var githubSummaryCache struct {
	mu    sync.Mutex
	until time.Time
	val   *GitHubRepoSummary
	err   error
}

const githubSummaryCacheTTL = 60 * time.Second

// GitHubRepoSummary holds public repo counters from the GitHub REST API (no telemetry).
type GitHubRepoSummary struct {
	Stars  int `json:"stars"`
	Forks  int `json:"forks"`
	Issues int `json:"issues"`
}

// FetchGitHubRepoSummary returns star, fork, and open-issue counts for the configured repository.
func FetchGitHubRepoSummary() (*GitHubRepoSummary, error) {
	githubSummaryCache.mu.Lock()
	defer githubSummaryCache.mu.Unlock()
	if githubSummaryCache.val != nil && time.Now().Before(githubSummaryCache.until) {
		return githubSummaryCache.val, githubSummaryCache.err
	}
	val, err := fetchGitHubRepoSummaryUncached()
	githubSummaryCache.val = val
	githubSummaryCache.err = err
	if err == nil {
		githubSummaryCache.until = time.Now().Add(githubSummaryCacheTTL)
	} else {
		githubSummaryCache.until = time.Now().Add(30 * time.Second)
	}
	return val, err
}

func fetchGitHubRepoSummaryUncached() (*GitHubRepoSummary, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s", githubRepoOwner, githubRepoName)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", githubAPIUserAgent)
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := githubRepoHTTPClient.Do(req)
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
		OpenIssuesCount int `json:"open_issues_count"`
	}
	if err := json.Unmarshal(body, &repo); err != nil {
		return nil, err
	}
	return &GitHubRepoSummary{
		Stars:  repo.StargazersCount,
		Forks:  repo.ForksCount,
		Issues: repo.OpenIssuesCount,
	}, nil
}

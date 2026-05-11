package app

import (
	"fmt"
)

func discordInviteID() string {
	return "NGm" + "yebfM"
}

type Community struct{}

func NewCommunity() *Community {
	return &Community{}
}

// CommunityBinding is the Wails binding for the community UI
type CommunityBinding struct {
	community *Community
}

// NewCommunityBinding creates a new CommunityBinding instance
func NewCommunityBinding() *CommunityBinding {
	return &CommunityBinding{
		community: NewCommunity(),
	}
}

// GetInviteURL returns the Discord invite URL
func (cb *CommunityBinding) GetInviteURL() string {
	return cb.community.GetInviteURL()
}

// GetStarCount returns stars on the GitHub repository (no network fetch).
func (cb *CommunityBinding) GetStarCount() int {
	return 0
}

// GetForkCount returns forks on the GitHub repository (no network fetch).
func (cb *CommunityBinding) GetForkCount() int {
	return 0
}

// GetIssueCount returns open issues on the GitHub repository (no network fetch).
func (cb *CommunityBinding) GetIssueCount() int {
	return 0
}

func (c *Community) GetInviteURL() string {
	return fmt.Sprintf("https://discord.gg/%s", discordInviteID())
}

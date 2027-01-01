package models

import "time"

const (
	PortfolioVisibilityPublic  = "public"
	PortfolioVisibilityPrivate = "private"
)

func IsValidPortfolioVisibility(visibility string) bool {
	return visibility == PortfolioVisibilityPublic || visibility == PortfolioVisibilityPrivate
}

type PrivacySettings struct {
	PortfolioVisibility string    `json:"portfolio_visibility"`
	ShowEmail           bool      `json:"show_email"`
	ShowAnalytics       bool      `json:"show_analytics"`
	UpdatedAt           time.Time `json:"updated_at"`
}

type PrivacySettingsUpdate struct {
	PortfolioVisibility string
	ShowEmail           bool
	ShowAnalytics       bool
}

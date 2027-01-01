package models

type CategoryCount struct {
	Category string `json:"category"`
	Count    int    `json:"count"`
}

type MonthCount struct {
	Month string `json:"month"`
	Count int    `json:"count"`
}

type RecentAchievement struct {
	ID           int64  `json:"id"`
	Title        string `json:"title"`
	Category     string `json:"category"`
	Date         string `json:"date"`
	Organization string `json:"organization"`
	Visibility   string `json:"visibility"`
}

type AnalyticsSummary struct {
	TotalCount         int                 `json:"total_count"`
	ByCategory         []CategoryCount     `json:"by_category"`
	ByMonth            []MonthCount        `json:"by_month"`
	RecentAchievements []RecentAchievement `json:"recent_achievements"`
}

type AnalyticsFilter struct {
	From string
	To   string
}

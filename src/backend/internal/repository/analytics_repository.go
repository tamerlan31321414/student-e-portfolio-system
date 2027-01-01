package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"student-e-portfolio-system/backend/internal/models"
)

type AnalyticsRepository interface {
	GetSummary(ctx context.Context, userID int64, filter models.AnalyticsFilter) (*models.AnalyticsSummary, error)
}

type PostgresAnalyticsRepository struct {
	db *sql.DB
}

func NewPostgresAnalyticsRepository(db *sql.DB) *PostgresAnalyticsRepository {
	return &PostgresAnalyticsRepository{db: db}
}

func (r *PostgresAnalyticsRepository) GetSummary(
	ctx context.Context,
	userID int64,
	filter models.AnalyticsFilter,
) (*models.AnalyticsSummary, error) {
	whereClause, args := buildAnalyticsWhere(userID, filter)

	summary := &models.AnalyticsSummary{
		TotalCount:         0,
		ByCategory:         make([]models.CategoryCount, 0),
		ByMonth:            make([]models.MonthCount, 0),
		RecentAchievements: make([]models.RecentAchievement, 0),
	}

	// 1. Count by category (sorted by count DESC, category ASC).
	byCategoryQuery := fmt.Sprintf(`
		SELECT category, COUNT(*)::INT
		FROM achievements
		WHERE %s
		GROUP BY category
		ORDER BY COUNT(*) DESC, category ASC
	`, whereClause)

	catRows, err := r.db.QueryContext(ctx, byCategoryQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("query analytics by category: %w", err)
	}
	for catRows.Next() {
		var row models.CategoryCount
		if err := catRows.Scan(&row.Category, &row.Count); err != nil {
			_ = catRows.Close()
			return nil, fmt.Errorf("scan analytics by category: %w", err)
		}
		summary.ByCategory = append(summary.ByCategory, row)
		summary.TotalCount += row.Count
	}
	if err := catRows.Err(); err != nil {
		_ = catRows.Close()
		return nil, fmt.Errorf("iterate analytics by category: %w", err)
	}
	_ = catRows.Close()

	if summary.TotalCount == 0 {
		return summary, nil
	}

	// 2. Count by month (YYYY-MM sorted chronologically ascending).
	byMonthQuery := fmt.Sprintf(`
		SELECT TO_CHAR(date, 'YYYY-MM') AS month, COUNT(*)::INT
		FROM achievements
		WHERE %s
		GROUP BY TO_CHAR(date, 'YYYY-MM')
		ORDER BY month ASC
	`, whereClause)

	monthRows, err := r.db.QueryContext(ctx, byMonthQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("query analytics by month: %w", err)
	}
	for monthRows.Next() {
		var row models.MonthCount
		if err := monthRows.Scan(&row.Month, &row.Count); err != nil {
			_ = monthRows.Close()
			return nil, fmt.Errorf("scan analytics by month: %w", err)
		}
		summary.ByMonth = append(summary.ByMonth, row)
	}
	if err := monthRows.Err(); err != nil {
		_ = monthRows.Close()
		return nil, fmt.Errorf("iterate analytics by month: %w", err)
	}
	_ = monthRows.Close()

	// 3. Top 5 most recent achievements (ordered by date DESC, id DESC).
	recentQuery := fmt.Sprintf(`
		SELECT
			id,
			title,
			category,
			TO_CHAR(date, 'YYYY-MM-DD'),
			organization,
			visibility
		FROM achievements
		WHERE %s
		ORDER BY date DESC, id DESC
		LIMIT 5
	`, whereClause)

	recentRows, err := r.db.QueryContext(ctx, recentQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("query recent achievements: %w", err)
	}
	for recentRows.Next() {
		var row models.RecentAchievement
		if err := recentRows.Scan(
			&row.ID,
			&row.Title,
			&row.Category,
			&row.Date,
			&row.Organization,
			&row.Visibility,
		); err != nil {
			_ = recentRows.Close()
			return nil, fmt.Errorf("scan recent achievement: %w", err)
		}
		summary.RecentAchievements = append(summary.RecentAchievements, row)
	}
	if err := recentRows.Err(); err != nil {
		_ = recentRows.Close()
		return nil, fmt.Errorf("iterate recent achievements: %w", err)
	}
	_ = recentRows.Close()

	return summary, nil
}

func buildAnalyticsWhere(userID int64, filter models.AnalyticsFilter) (string, []any) {
	conditions := []string{"user_id = $1"}
	args := []any{userID}
	argIdx := 2

	if filter.From != "" {
		conditions = append(conditions, fmt.Sprintf("date >= $%d::DATE", argIdx))
		args = append(args, filter.From)
		argIdx++
	}
	if filter.To != "" {
		conditions = append(conditions, fmt.Sprintf("date <= $%d::DATE", argIdx))
		args = append(args, filter.To)
		argIdx++
	}

	return strings.Join(conditions, " AND "), args
}

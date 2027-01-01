package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"student-e-portfolio-system/backend/internal/models"
)

type PrivacyRepository interface {
	GetByUserID(ctx context.Context, userID int64) (*models.PrivacySettings, error)
	Upsert(ctx context.Context, userID int64, update models.PrivacySettingsUpdate) (*models.PrivacySettings, error)
}

type PostgresPrivacyRepository struct {
	db *sql.DB
}

func NewPostgresPrivacyRepository(db *sql.DB) *PostgresPrivacyRepository {
	return &PostgresPrivacyRepository{db: db}
}

func (r *PostgresPrivacyRepository) GetByUserID(ctx context.Context, userID int64) (*models.PrivacySettings, error) {
	const query = `
		SELECT
			COALESCE(ps.portfolio_visibility, 'private'),
			COALESCE(ps.show_email, FALSE),
			COALESCE(ps.show_analytics, TRUE),
			COALESCE(ps.updated_at, u.created_at)
		FROM users u
		LEFT JOIN privacy_settings ps ON ps.user_id = u.id
		WHERE u.id = $1
	`

	settings := &models.PrivacySettings{}
	err := r.db.QueryRowContext(ctx, query, userID).Scan(
		&settings.PortfolioVisibility,
		&settings.ShowEmail,
		&settings.ShowAnalytics,
		&settings.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("get privacy settings: %w", err)
	}

	settings.UpdatedAt = settings.UpdatedAt.UTC()
	return settings, nil
}

func (r *PostgresPrivacyRepository) Upsert(
	ctx context.Context,
	userID int64,
	update models.PrivacySettingsUpdate,
) (*models.PrivacySettings, error) {
	const checkUserQuery = `SELECT 1 FROM users WHERE id = $1`
	var exists int
	if err := r.db.QueryRowContext(ctx, checkUserQuery, userID).Scan(&exists); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("verify user for privacy upsert: %w", err)
	}

	const upsertQuery = `
		INSERT INTO privacy_settings (user_id, portfolio_visibility, show_email, show_analytics, updated_at)
		VALUES ($1, $2, $3, $4, NOW())
		ON CONFLICT (user_id) DO UPDATE SET
			portfolio_visibility = EXCLUDED.portfolio_visibility,
			show_email = EXCLUDED.show_email,
			show_analytics = EXCLUDED.show_analytics,
			updated_at = NOW()
		RETURNING portfolio_visibility, show_email, show_analytics, updated_at
	`

	settings := &models.PrivacySettings{}
	err := r.db.QueryRowContext(
		ctx,
		upsertQuery,
		userID,
		update.PortfolioVisibility,
		update.ShowEmail,
		update.ShowAnalytics,
	).Scan(
		&settings.PortfolioVisibility,
		&settings.ShowEmail,
		&settings.ShowAnalytics,
		&settings.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("upsert privacy settings: %w", err)
	}

	settings.UpdatedAt = settings.UpdatedAt.UTC()
	return settings, nil
}

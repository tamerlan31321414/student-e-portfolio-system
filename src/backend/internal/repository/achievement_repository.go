package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"student-e-portfolio-system/backend/internal/models"
)

var (
	ErrAchievementNotFound  = errors.New("achievement not found")
	ErrAchievementForbidden = errors.New("achievement belongs to another user")
)

type AchievementRepository interface {
	ListByUser(ctx context.Context, userID int64, filter models.AchievementFilter) ([]models.Achievement, error)
	Create(ctx context.Context, userID int64, input models.AchievementInput) (*models.Achievement, error)
	GetByID(ctx context.Context, id, userID int64) (*models.Achievement, error)
	Update(ctx context.Context, id, userID int64, input models.AchievementInput) (*models.Achievement, error)
	Delete(ctx context.Context, id, userID int64) error
}

type PostgresAchievementRepository struct {
	db *sql.DB
}

func NewPostgresAchievementRepository(db *sql.DB) *PostgresAchievementRepository {
	return &PostgresAchievementRepository{db: db}
}

func (r *PostgresAchievementRepository) ListByUser(
	ctx context.Context,
	userID int64,
	filter models.AchievementFilter,
) ([]models.Achievement, error) {
	var (
		conditions = []string{"user_id = $1"}
		args       = []any{userID}
		argIdx     = 2
	)

	if filter.Category != "" {
		conditions = append(conditions, fmt.Sprintf("category = $%d", argIdx))
		args = append(args, filter.Category)
		argIdx++
	}

	if filter.Visibility != "" {
		conditions = append(conditions, fmt.Sprintf("visibility = $%d", argIdx))
		args = append(args, filter.Visibility)
		argIdx++
	}

	if filter.Search != "" {
		pattern := "%" + escapeLikePattern(filter.Search) + "%"
		conditions = append(
			conditions,
			fmt.Sprintf("(title ILIKE $%d ESCAPE '\\' OR organization ILIKE $%d ESCAPE '\\')", argIdx, argIdx),
		)
		args = append(args, pattern)
		argIdx++
	}

	query := fmt.Sprintf(`
		SELECT
			id,
			user_id,
			title,
			category,
			description,
			TO_CHAR(date, 'YYYY-MM-DD'),
			organization,
			visibility,
			created_at,
			updated_at
		FROM achievements
		WHERE %s
		ORDER BY date DESC, id DESC
	`, strings.Join(conditions, " AND "))

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list achievements: %w", err)
	}
	defer rows.Close()

	achievements := make([]models.Achievement, 0)
	for rows.Next() {
		var item models.Achievement
		if err := rows.Scan(
			&item.ID,
			&item.UserID,
			&item.Title,
			&item.Category,
			&item.Description,
			&item.Date,
			&item.Organization,
			&item.Visibility,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan achievement: %w", err)
		}
		item.Files = make([]models.AchievementFile, 0)
		item.CreatedAt = item.CreatedAt.UTC()
		item.UpdatedAt = item.UpdatedAt.UTC()
		achievements = append(achievements, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate achievements: %w", err)
	}

	return achievements, nil
}

func (r *PostgresAchievementRepository) Create(
	ctx context.Context,
	userID int64,
	input models.AchievementInput,
) (*models.Achievement, error) {
	const query = `
		INSERT INTO achievements (user_id, title, category, description, date, organization, visibility)
		VALUES ($1, $2, $3, $4, $5::DATE, $6, $7)
		RETURNING
			id,
			user_id,
			title,
			category,
			description,
			TO_CHAR(date, 'YYYY-MM-DD'),
			organization,
			visibility,
			created_at,
			updated_at
	`

	item := &models.Achievement{}
	err := r.db.QueryRowContext(
		ctx,
		query,
		userID,
		input.Title,
		input.Category,
		input.Description,
		input.Date,
		input.Organization,
		input.Visibility,
	).Scan(
		&item.ID,
		&item.UserID,
		&item.Title,
		&item.Category,
		&item.Description,
		&item.Date,
		&item.Organization,
		&item.Visibility,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("create achievement: %w", err)
	}

	item.Files = make([]models.AchievementFile, 0)
	item.CreatedAt = item.CreatedAt.UTC()
	item.UpdatedAt = item.UpdatedAt.UTC()

	return item, nil
}

func (r *PostgresAchievementRepository) GetByID(
	ctx context.Context,
	id, userID int64,
) (*models.Achievement, error) {
	const query = `
		SELECT
			id,
			user_id,
			title,
			category,
			description,
			TO_CHAR(date, 'YYYY-MM-DD'),
			organization,
			visibility,
			created_at,
			updated_at
		FROM achievements
		WHERE id = $1
	`

	item := &models.Achievement{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&item.ID,
		&item.UserID,
		&item.Title,
		&item.Category,
		&item.Description,
		&item.Date,
		&item.Organization,
		&item.Visibility,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrAchievementNotFound
		}
		return nil, fmt.Errorf("get achievement by id: %w", err)
	}

	if item.UserID != userID {
		return nil, ErrAchievementForbidden
	}

	item.Files = make([]models.AchievementFile, 0)
	item.CreatedAt = item.CreatedAt.UTC()
	item.UpdatedAt = item.UpdatedAt.UTC()

	return item, nil
}

func (r *PostgresAchievementRepository) Update(
	ctx context.Context,
	id, userID int64,
	input models.AchievementInput,
) (*models.Achievement, error) {
	const query = `
		UPDATE achievements
		SET
			title = $1,
			category = $2,
			description = $3,
			date = $4::DATE,
			organization = $5,
			visibility = $6,
			updated_at = NOW()
		WHERE id = $7 AND user_id = $8
		RETURNING
			id,
			user_id,
			title,
			category,
			description,
			TO_CHAR(date, 'YYYY-MM-DD'),
			organization,
			visibility,
			created_at,
			updated_at
	`

	item := &models.Achievement{}
	err := r.db.QueryRowContext(
		ctx,
		query,
		input.Title,
		input.Category,
		input.Description,
		input.Date,
		input.Organization,
		input.Visibility,
		id,
		userID,
	).Scan(
		&item.ID,
		&item.UserID,
		&item.Title,
		&item.Category,
		&item.Description,
		&item.Date,
		&item.Organization,
		&item.Visibility,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, r.classifyMissingOrForbidden(ctx, id, userID)
		}
		return nil, fmt.Errorf("update achievement: %w", err)
	}

	item.Files = make([]models.AchievementFile, 0)
	item.CreatedAt = item.CreatedAt.UTC()
	item.UpdatedAt = item.UpdatedAt.UTC()

	return item, nil
}

func (r *PostgresAchievementRepository) Delete(ctx context.Context, id, userID int64) error {
	const query = `DELETE FROM achievements WHERE id = $1 AND user_id = $2`

	res, err := r.db.ExecContext(ctx, query, id, userID)
	if err != nil {
		return fmt.Errorf("delete achievement: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("check deleted achievement rows: %w", err)
	}
	if affected == 0 {
		return r.classifyMissingOrForbidden(ctx, id, userID)
	}

	return nil
}

func (r *PostgresAchievementRepository) classifyMissingOrForbidden(ctx context.Context, id, userID int64) error {
	var ownerID int64
	err := r.db.QueryRowContext(ctx, `SELECT user_id FROM achievements WHERE id = $1`, id).Scan(&ownerID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrAchievementNotFound
		}
		return fmt.Errorf("check achievement owner: %w", err)
	}
	if ownerID != userID {
		return ErrAchievementForbidden
	}
	return ErrAchievementNotFound
}

func escapeLikePattern(s string) string {
	replacer := strings.NewReplacer(
		`\`, `\\`,
		`%`, `\%`,
		`_`, `\_`,
	)
	return replacer.Replace(s)
}

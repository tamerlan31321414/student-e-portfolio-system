package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"student-e-portfolio-system/backend/internal/models"
)

type ProfileRepository interface {
	GetByUserID(ctx context.Context, userID int64) (*models.Profile, error)
	Upsert(ctx context.Context, userID int64, update models.ProfileUpdate) (*models.Profile, error)
}

type PostgresProfileRepository struct {
	db *sql.DB
}

func NewPostgresProfileRepository(db *sql.DB) *PostgresProfileRepository {
	return &PostgresProfileRepository{db: db}
}

func (r *PostgresProfileRepository) GetByUserID(ctx context.Context, userID int64) (*models.Profile, error) {
	const query = `
		SELECT
			u.id,
			u.email,
			u.role,
			u.full_name,
			COALESCE(p.university, ''),
			COALESCE(p.major, ''),
			p.course,
			COALESCE(p.bio, ''),
			COALESCE(p.avatar_url, ''),
			COALESCE(p.updated_at, u.created_at)
		FROM users u
		LEFT JOIN profiles p ON p.user_id = u.id
		WHERE u.id = $1
	`

	profile := &models.Profile{}
	var course sql.NullInt64

	err := r.db.QueryRowContext(ctx, query, userID).Scan(
		&profile.UserID,
		&profile.Email,
		&profile.Role,
		&profile.FullName,
		&profile.University,
		&profile.Major,
		&course,
		&profile.Bio,
		&profile.AvatarURL,
		&profile.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("get profile by user id: %w", err)
	}

	if course.Valid {
		c := int(course.Int64)
		profile.Course = &c
	}
	profile.UpdatedAt = profile.UpdatedAt.UTC()

	return profile, nil
}

func (r *PostgresProfileRepository) Upsert(ctx context.Context, userID int64, update models.ProfileUpdate) (*models.Profile, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin profile upsert transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	const updateUserQuery = `
		UPDATE users
		SET full_name = $1
		WHERE id = $2
		RETURNING email, role, full_name
	`

	profile := &models.Profile{
		UserID: userID,
	}
	if err := tx.QueryRowContext(ctx, updateUserQuery, update.FullName, userID).Scan(
		&profile.Email,
		&profile.Role,
		&profile.FullName,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("update user full_name: %w", err)
	}

	const upsertProfileQuery = `
		INSERT INTO profiles (user_id, university, major, course, bio, avatar_url, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, NOW())
		ON CONFLICT (user_id) DO UPDATE SET
			university = EXCLUDED.university,
			major = EXCLUDED.major,
			course = EXCLUDED.course,
			bio = EXCLUDED.bio,
			avatar_url = EXCLUDED.avatar_url,
			updated_at = NOW()
		RETURNING university, major, course, bio, avatar_url, updated_at
	`

	var courseArg any
	if update.Course != nil {
		courseArg = *update.Course
	}

	var scannedCourse sql.NullInt64
	if err := tx.QueryRowContext(
		ctx,
		upsertProfileQuery,
		userID,
		update.University,
		update.Major,
		courseArg,
		update.Bio,
		update.AvatarURL,
	).Scan(
		&profile.University,
		&profile.Major,
		&scannedCourse,
		&profile.Bio,
		&profile.AvatarURL,
		&profile.UpdatedAt,
	); err != nil {
		return nil, fmt.Errorf("upsert profile: %w", err)
	}

	if scannedCourse.Valid {
		c := int(scannedCourse.Int64)
		profile.Course = &c
	}
	profile.UpdatedAt = profile.UpdatedAt.UTC()

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit profile upsert transaction: %w", err)
	}

	return profile, nil
}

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
	ErrFileNotFound  = errors.New("file not found")
	ErrFileForbidden = errors.New("file belongs to another user")
)

type FileRepository interface {
	Create(ctx context.Context, record *models.FileRecord) error
	GetByID(ctx context.Context, id, userID int64) (*models.FileRecord, error)
	ListByAchievementID(ctx context.Context, achievementID int64) ([]models.FileRecord, error)
	ListByAchievementIDs(ctx context.Context, achievementIDs []int64) (map[int64][]models.AchievementFile, error)
	Delete(ctx context.Context, id, userID int64) error
}

type PostgresFileRepository struct {
	db *sql.DB
}

func NewPostgresFileRepository(db *sql.DB) *PostgresFileRepository {
	return &PostgresFileRepository{db: db}
}

func (r *PostgresFileRepository) Create(ctx context.Context, record *models.FileRecord) error {
	const query = `
		INSERT INTO achievement_files (achievement_id, user_id, file_name, content_type, size_bytes, object_key)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at
	`

	err := r.db.QueryRowContext(
		ctx,
		query,
		record.AchievementID,
		record.UserID,
		record.FileName,
		record.ContentType,
		record.SizeBytes,
		record.ObjectKey,
	).Scan(&record.ID, &record.CreatedAt)
	if err != nil {
		return fmt.Errorf("create file record: %w", err)
	}

	record.CreatedAt = record.CreatedAt.UTC()
	record.PopulateURL()
	return nil
}

func (r *PostgresFileRepository) GetByID(ctx context.Context, id, userID int64) (*models.FileRecord, error) {
	const query = `
		SELECT id, achievement_id, user_id, file_name, content_type, size_bytes, object_key, created_at
		FROM achievement_files
		WHERE id = $1
	`

	record := &models.FileRecord{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&record.ID,
		&record.AchievementID,
		&record.UserID,
		&record.FileName,
		&record.ContentType,
		&record.SizeBytes,
		&record.ObjectKey,
		&record.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrFileNotFound
		}
		return nil, fmt.Errorf("get file by id: %w", err)
	}

	if record.UserID != userID {
		return nil, ErrFileForbidden
	}

	record.CreatedAt = record.CreatedAt.UTC()
	record.PopulateURL()
	return record, nil
}

func (r *PostgresFileRepository) ListByAchievementID(ctx context.Context, achievementID int64) ([]models.FileRecord, error) {
	const query = `
		SELECT id, achievement_id, user_id, file_name, content_type, size_bytes, object_key, created_at
		FROM achievement_files
		WHERE achievement_id = $1
		ORDER BY id ASC
	`

	rows, err := r.db.QueryContext(ctx, query, achievementID)
	if err != nil {
		return nil, fmt.Errorf("list files by achievement id: %w", err)
	}
	defer rows.Close()

	files := make([]models.FileRecord, 0)
	for rows.Next() {
		var record models.FileRecord
		if err := rows.Scan(
			&record.ID,
			&record.AchievementID,
			&record.UserID,
			&record.FileName,
			&record.ContentType,
			&record.SizeBytes,
			&record.ObjectKey,
			&record.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan file record: %w", err)
		}
		record.CreatedAt = record.CreatedAt.UTC()
		record.PopulateURL()
		files = append(files, record)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate file records: %w", err)
	}

	return files, nil
}

func (r *PostgresFileRepository) ListByAchievementIDs(
	ctx context.Context,
	achievementIDs []int64,
) (map[int64][]models.AchievementFile, error) {
	result := make(map[int64][]models.AchievementFile, len(achievementIDs))
	if len(achievementIDs) == 0 {
		return result, nil
	}

	placeholders := make([]string, len(achievementIDs))
	args := make([]any, len(achievementIDs))
	for i, id := range achievementIDs {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
		args[i] = id
	}

	query := fmt.Sprintf(`
		SELECT id, achievement_id, user_id, file_name, content_type, size_bytes, object_key, created_at
		FROM achievement_files
		WHERE achievement_id IN (%s)
		ORDER BY achievement_id ASC, id ASC
	`, strings.Join(placeholders, ", "))

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list files by achievement ids: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var record models.FileRecord
		if err := rows.Scan(
			&record.ID,
			&record.AchievementID,
			&record.UserID,
			&record.FileName,
			&record.ContentType,
			&record.SizeBytes,
			&record.ObjectKey,
			&record.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan grouped file record: %w", err)
		}
		record.CreatedAt = record.CreatedAt.UTC()
		record.PopulateURL()
		result[record.AchievementID] = append(result[record.AchievementID], record.ToAchievementFile())
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate grouped file records: %w", err)
	}

	return result, nil
}

func (r *PostgresFileRepository) Delete(ctx context.Context, id, userID int64) error {
	const query = `DELETE FROM achievement_files WHERE id = $1 AND user_id = $2`

	res, err := r.db.ExecContext(ctx, query, id, userID)
	if err != nil {
		return fmt.Errorf("delete file record: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("check deleted file rows: %w", err)
	}
	if affected == 0 {
		var ownerID int64
		err := r.db.QueryRowContext(ctx, `SELECT user_id FROM achievement_files WHERE id = $1`, id).Scan(&ownerID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrFileNotFound
			}
			return fmt.Errorf("check file owner: %w", err)
		}
		if ownerID != userID {
			return ErrFileForbidden
		}
		return ErrFileNotFound
	}

	return nil
}

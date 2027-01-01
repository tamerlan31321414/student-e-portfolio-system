package db

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func Connect(ctx context.Context, databaseURL string) (*sql.DB, error) {
	conn, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("open postgres connection: %w", err)
	}

	conn.SetMaxOpenConns(25)
	conn.SetMaxIdleConns(10)
	conn.SetConnMaxLifetime(30 * time.Minute)

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := conn.PingContext(pingCtx); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	return conn, nil
}

func Migrate(ctx context.Context, conn *sql.DB) error {
	migrations := []struct {
		name  string
		query string
	}{
		{
			name: "users",
			query: `
CREATE TABLE IF NOT EXISTS users (
	id BIGSERIAL PRIMARY KEY,
	full_name VARCHAR(255) NOT NULL,
	email VARCHAR(255) NOT NULL UNIQUE,
	password_hash TEXT NOT NULL,
	role VARCHAR(50) NOT NULL DEFAULT 'student',
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
`,
		},
		{
			name: "profiles",
			query: `
CREATE TABLE IF NOT EXISTS profiles (
	user_id BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
	university VARCHAR(255) NOT NULL DEFAULT '',
	major VARCHAR(255) NOT NULL DEFAULT '',
	course INTEGER CHECK (course IS NULL OR (course >= 1 AND course <= 6)),
	bio TEXT NOT NULL DEFAULT '',
	avatar_url VARCHAR(500) NOT NULL DEFAULT '',
	updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
`,
		},
		{
			name: "achievements",
			query: `
CREATE TABLE IF NOT EXISTS achievements (
	id BIGSERIAL PRIMARY KEY,
	user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	title VARCHAR(255) NOT NULL,
	category VARCHAR(50) NOT NULL CHECK (category IN (
		'academic',
		'competition',
		'certification',
		'project',
		'research',
		'extracurricular',
		'other'
	)),
	description TEXT NOT NULL DEFAULT '',
	date DATE NOT NULL,
	organization VARCHAR(255) NOT NULL DEFAULT '',
	visibility VARCHAR(20) NOT NULL DEFAULT 'public' CHECK (visibility IN ('public', 'private')),
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
`,
		},
		{
			name:  "idx_achievements_user_date",
			query: `CREATE INDEX IF NOT EXISTS idx_achievements_user_date ON achievements(user_id, date DESC, id DESC);`,
		},
		{
			name:  "idx_achievements_user_category",
			query: `CREATE INDEX IF NOT EXISTS idx_achievements_user_category ON achievements(user_id, category);`,
		},
		{
			name: "achievement_files",
			query: `
CREATE TABLE IF NOT EXISTS achievement_files (
	id BIGSERIAL PRIMARY KEY,
	achievement_id BIGINT NOT NULL REFERENCES achievements(id) ON DELETE CASCADE,
	user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	file_name VARCHAR(255) NOT NULL,
	content_type VARCHAR(100) NOT NULL,
	size_bytes BIGINT NOT NULL CHECK (size_bytes > 0 AND size_bytes <= 10485760),
	object_key VARCHAR(512) NOT NULL UNIQUE,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
`,
		},
		{
			name:  "idx_achievement_files_achievement_id",
			query: `CREATE INDEX IF NOT EXISTS idx_achievement_files_achievement_id ON achievement_files(achievement_id, id ASC);`,
		},
		{
			name: "privacy_settings",
			query: `
CREATE TABLE IF NOT EXISTS privacy_settings (
	user_id BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
	portfolio_visibility VARCHAR(20) NOT NULL DEFAULT 'private' CHECK (portfolio_visibility IN ('public', 'private')),
	show_email BOOLEAN NOT NULL DEFAULT FALSE,
	show_analytics BOOLEAN NOT NULL DEFAULT TRUE,
	updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
`,
		},
	}

	for _, m := range migrations {
		if _, err := conn.ExecContext(ctx, m.query); err != nil {
			return fmt.Errorf("run %s migration: %w", m.name, err)
		}
	}
	return nil
}

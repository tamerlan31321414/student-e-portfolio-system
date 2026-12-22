package models

import "time"

type Profile struct {
	UserID     int64     `json:"user_id"`
	Email      string    `json:"email"`
	Role       string    `json:"role"`
	FullName   string    `json:"full_name"`
	University string    `json:"university"`
	Major      string    `json:"major"`
	Course     *int      `json:"course"`
	Bio        string    `json:"bio"`
	AvatarURL  string    `json:"avatar_url"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type ProfileUpdate struct {
	FullName   string
	University string
	Major      string
	Course     *int
	Bio        string
	AvatarURL  string
}

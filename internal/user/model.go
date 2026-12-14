package user

import (
	"time"

	"github.com/google/uuid"
)

type UserRole string

const (
	ViewerRole UserRole = "VIEWER"
	AdminRole  UserRole = "ADMIN"
)

type User struct {
	UserID    uuid.UUID `db:"id" json:"user_id"`
	Name      string    `db:"name" json:"name"`
	Email     string    `db:"email" json:"email"`
	Password  string    `db:"password_hash" json:"-"`
	Role      UserRole  `db:"role" json:"role"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

type UserCreate struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type UserResponse struct {
	UserID uuid.UUID `json:"user_id"`
	Name   string    `json:"name"`
	Email  string    `json:"email"`
}

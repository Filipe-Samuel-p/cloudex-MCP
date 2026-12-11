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
	UserID    uuid.UUID
	Name      string
	Email     string
	Password  string
	Role      UserRole
	createdAt time.Time
}

type UserRequest struct {
	Name     string
	Email    string
	Password string
}

type UserResponse struct {
	UserID uuid.UUID
	Name   string
	Email  string
}

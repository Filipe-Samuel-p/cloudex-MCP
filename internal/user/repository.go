package user

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

type UserRepository struct {
	DB *sqlx.DB
}

// Insert grava o usuário. u.Password já deve chegar como hash.
func (r *UserRepository) Insert(ctx context.Context, u UserCreate) (UserResponse, error) {
	resp := UserResponse{Name: u.Name, Email: u.Email}
	query := `INSERT INTO tb_user (name, email, password_hash) VALUES ($1, $2, $3)
		 ON CONFLICT (email) DO NOTHING RETURNING id`

	err := r.DB.GetContext(ctx, &resp.UserID, query,
		u.Name, u.Email, u.Password)

	if errors.Is(err, sql.ErrNoRows) { // nada inserido: email repetido
		return UserResponse{}, ErrEmailTaken
	}
	var pqErr *pq.Error
	if errors.As(err, &pqErr) && pqErr.Constraint == "tb_user_name_key" {
		return UserResponse{}, ErrNameTaken
	}
	if err != nil {
		return UserResponse{}, fmt.Errorf("insert user: %w", err)
	}
	return resp, nil
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (User, error) {
	var u User
	query := `SELECT id, name, email, password_hash, role, created_at
		 FROM tb_user WHERE email = $1`

	err := r.DB.GetContext(ctx, &u, query, email)
	if err != nil {
		return User{}, fmt.Errorf("find user by email: %w", err)
	}
	return u, nil
}

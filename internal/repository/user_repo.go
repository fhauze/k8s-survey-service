package repository

import (
	"context"
	"database/sql"
	"api-survey/internal/domain"
)

type userRepo struct {
	database *sql.DB;
}
func NewUserRepository(db *sql.DB) domain.UserRepository {
	return &userRepo{
		database: db,
	}
}

func (r *userRepo) Create(ctx context.Context, user *domain.User) error {
	query := "INSERT INTO users (name, email, password_hash) VALUES ($1, $2, $3)"
	_, err := r.database.ExecContext(ctx, query, user.Name, user.Email, user.PasswordHash)
	return err
}

func (r *userRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	query := "SELECT id, name, email, password_hash FROM users WHERE email = $1"
	row := r.database.QueryRowContext(ctx, query, email)

	var user domain.User
	err := row.Scan(&user.ID, &user.Name, &user.Email, &user.PasswordHash)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // User not found
		}
		return nil, err
	}

	return &user, nil
}

func (r *userRepo) GetById(ctx context.Context, id int) (*domain.User, error) {
	query := "SELECT id, name, email, password_hash FROM users WHERE id = $1"
	row := r.database.QueryRowContext(ctx, query, id)

	var user domain.User
	err := row.Scan(&user.ID, &user.Name, &user.Email, &user.PasswordHash)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // User not found
		}
		return nil, err
	}

	return &user, nil
}

func (r *userRepo) GetAll(ctx context.Context) ([]*domain.User, error) {
	query := "SELECT id, name, email, password_hash FROM users"
	rows, err := r.database.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*domain.User
	for rows.Next() {
		var user domain.User
		err := rows.Scan(&user.ID, &user.Name, &user.Email, &user.PasswordHash)
		if err != nil {
			return nil, err
		}
		users = append(users, &user)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

func (r *userRepo) Update(ctx context.Context, user *domain.User) error {
	query := "UPDATE users SET name = $1, email = $2, password_hash = $3 WHERE id = $4"
	_, err := r.database.ExecContext(ctx, query, user.Name, user.Email, user.PasswordHash, user.ID)
	return err
}

func (r *userRepo) Delete(ctx context.Context, id int) error {
	query := "DELETE FROM users WHERE id = $1"
	_, err := r.database.ExecContext(ctx, query, id)
	return err
}

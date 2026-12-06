package repository

import (
	"database/sql"
	"errors"

	"cat-note-serve/internal/model"
)

var ErrUserNotFound = errors.New("user not found")

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) CountActiveUsers() (int, error) {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM users WHERE deleted_at = 0`).Scan(&count)
	return count, err
}

func (r *UserRepository) Create(user *model.User) error {
	query := `
		INSERT INTO users (name, username, password_hash, role, is_active, created_at, updated_at, deleted_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, 0)
	`
	res, err := r.db.Exec(
		query,
		user.Name,
		user.Username,
		user.PasswordHash,
		user.Role,
		user.IsActive,
		user.CreatedAt,
		user.UpdatedAt,
	)
	if err != nil {
		return err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	user.ID = id
	return nil
}

func (r *UserRepository) FindByUsername(username string) (*model.User, error) {
	query := `
		SELECT id, name, username, password_hash, role, is_active, created_at, updated_at, deleted_at
		FROM users
		WHERE username = ? AND deleted_at = 0
		LIMIT 1
	`
	var u model.User
	err := r.db.QueryRow(query, username).Scan(
		&u.ID, &u.Name, &u.Username, &u.PasswordHash,
		&u.Role, &u.IsActive, &u.CreatedAt, &u.UpdatedAt, &u.DeletedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) FindByID(id int64) (*model.User, error) {
	query := `
		SELECT id, name, username, password_hash, role, is_active, created_at, updated_at, deleted_at
		FROM users
		WHERE id = ? AND deleted_at = 0
		LIMIT 1
	`
	var u model.User
	err := r.db.QueryRow(query, id).Scan(
		&u.ID, &u.Name, &u.Username, &u.PasswordHash,
		&u.Role, &u.IsActive, &u.CreatedAt, &u.UpdatedAt, &u.DeletedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

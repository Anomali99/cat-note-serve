package repository

import (
	"database/sql"
	"errors"

	"cat-note-serve/internal/model"
)

var ErrTableNotFound = errors.New("table not found")

type TableRepository struct {
	db *sql.DB
}

func NewTableRepository(db *sql.DB) *TableRepository {
	return &TableRepository{db: db}
}

func (r *TableRepository) FindAll() ([]model.Table, error) {
	query := `
		SELECT id, name, capacity, status, created_at, updated_at, deleted_at
		FROM tables
		WHERE deleted_at = 0
		ORDER BY id ASC
	`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tables := make([]model.Table, 0)
	for rows.Next() {
		var t model.Table
		if err := rows.Scan(&t.ID, &t.Name, &t.Capacity, &t.Status, &t.CreatedAt, &t.UpdatedAt, &t.DeletedAt); err != nil {
			return nil, err
		}
		tables = append(tables, t)
	}
	return tables, rows.Err()
}

func (r *TableRepository) FindByID(id int64) (*model.Table, error) {
	query := `
		SELECT id, name, capacity, status, created_at, updated_at, deleted_at
		FROM tables
		WHERE id = ? AND deleted_at = 0
		LIMIT 1
	`
	var t model.Table
	err := r.db.QueryRow(query, id).Scan(
		&t.ID, &t.Name, &t.Capacity, &t.Status, &t.CreatedAt, &t.UpdatedAt, &t.DeletedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrTableNotFound
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *TableRepository) FindByName(name string) (*model.Table, error) {
	query := `
		SELECT id, name, capacity, status, created_at, updated_at, deleted_at
		FROM tables
		WHERE LOWER(name) = LOWER(?) AND deleted_at = 0
		LIMIT 1
	`
	var t model.Table
	err := r.db.QueryRow(query, name).Scan(
		&t.ID, &t.Name, &t.Capacity, &t.Status, &t.CreatedAt, &t.UpdatedAt, &t.DeletedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrTableNotFound
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *TableRepository) Create(table *model.Table) error {
	query := `
		INSERT INTO tables (name, capacity, status, created_at, updated_at, deleted_at)
		VALUES (?, ?, ?, ?, ?, 0)
	`
	res, err := r.db.Exec(query, table.Name, table.Capacity, table.Status, table.CreatedAt, table.UpdatedAt)
	if err != nil {
		return err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	table.ID = id
	return nil
}

func (r *TableRepository) Update(table *model.Table) error {
	query := `
		UPDATE tables
		SET name = ?, capacity = ?, status = ?, updated_at = ?
		WHERE id = ? AND deleted_at = 0
	`
	res, err := r.db.Exec(query, table.Name, table.Capacity, table.Status, table.UpdatedAt, table.ID)
	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrTableNotFound
	}
	return nil
}

func (r *TableRepository) SoftDelete(id int64, deletedAt int64) error {
	query := `
		UPDATE tables
		SET deleted_at = ?, updated_at = ?
		WHERE id = ? AND deleted_at = 0
	`
	res, err := r.db.Exec(query, deletedAt, deletedAt, id)
	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrTableNotFound
	}
	return nil
}

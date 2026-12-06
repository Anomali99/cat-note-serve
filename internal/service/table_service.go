package service

import (
	"errors"
	"strings"
	"time"

	"cat-note-serve/internal/model"
	"cat-note-serve/internal/repository"
)

type TableService struct {
	repo *repository.TableRepository
}

func NewTableService(repo *repository.TableRepository) *TableService {
	return &TableService{repo: repo}
}

func (s *TableService) GetAll() ([]model.Table, error) {
	return s.repo.FindAll()
}

func (s *TableService) GetByID(id int64) (*model.Table, error) {
	return s.repo.FindByID(id)
}

func (s *TableService) Create(req model.CreateTableRequest) (*model.Table, error) {
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		return nil, errors.New("table name is required")
	}
	if req.Capacity <= 0 {
		req.Capacity = 2
	}

	if _, err := s.repo.FindByName(req.Name); err == nil {
		return nil, errors.New("table name already exists")
	}

	now := time.Now().UnixMilli()
	table := &model.Table{
		Name:      req.Name,
		Capacity:  req.Capacity,
		Status:    "available",
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.repo.Create(table); err != nil {
		return nil, err
	}
	return table, nil
}

func (s *TableService) Update(id int64, req model.UpdateTableRequest) (*model.Table, error) {
	existing, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if name := strings.TrimSpace(req.Name); name != "" {
		if other, err := s.repo.FindByName(name); err == nil && other.ID != id {
			return nil, errors.New("table name already exists")
		}
		existing.Name = name
	}

	if req.Capacity > 0 {
		existing.Capacity = req.Capacity
	}

	if req.Status != "" {
		if req.Status != "available" && req.Status != "occupied" {
			return nil, errors.New("status must be either 'available' or 'occupied'")
		}
		existing.Status = req.Status
	}

	existing.UpdatedAt = time.Now().UnixMilli()
	if err := s.repo.Update(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *TableService) Delete(id int64) error {
	now := time.Now().UnixMilli()
	return s.repo.SoftDelete(id, now)
}

package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"cat-note-serve/internal/model"
	"cat-note-serve/internal/repository"
	"cat-note-serve/internal/service"
)

type TableHandler struct {
	tableService *service.TableService
}

func NewTableHandler(tableService *service.TableService) *TableHandler {
	return &TableHandler{tableService: tableService}
}

func (h *TableHandler) List(w http.ResponseWriter, r *http.Request) {
	tables, err := h.tableService.GetAll()
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, false, err.Error(), nil)
		return
	}
	respondJSON(w, http.StatusOK, true, "tables retrieved", tables)
}

func (h *TableHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, false, "invalid table id", nil)
		return
	}

	table, err := h.tableService.GetByID(id)
	if errors.Is(err, repository.ErrTableNotFound) {
		respondJSON(w, http.StatusNotFound, false, err.Error(), nil)
		return
	}
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, false, err.Error(), nil)
		return
	}

	respondJSON(w, http.StatusOK, true, "table retrieved", table)
}

func (h *TableHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req model.CreateTableRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, false, "invalid JSON format", nil)
		return
	}

	table, err := h.tableService.Create(req)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, false, err.Error(), nil)
		return
	}

	respondJSON(w, http.StatusCreated, true, "table created", table)
}

func (h *TableHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, false, "invalid table id", nil)
		return
	}

	var req model.UpdateTableRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, false, "invalid JSON format", nil)
		return
	}

	table, err := h.tableService.Update(id, req)
	if errors.Is(err, repository.ErrTableNotFound) {
		respondJSON(w, http.StatusNotFound, false, err.Error(), nil)
		return
	}
	if err != nil {
		respondJSON(w, http.StatusBadRequest, false, err.Error(), nil)
		return
	}

	respondJSON(w, http.StatusOK, true, "table updated", table)
}

func (h *TableHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, false, "invalid table id", nil)
		return
	}

	err = h.tableService.Delete(id)
	if errors.Is(err, repository.ErrTableNotFound) {
		respondJSON(w, http.StatusNotFound, false, err.Error(), nil)
		return
	}
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, false, err.Error(), nil)
		return
	}

	respondJSON(w, http.StatusOK, true, "table deleted", nil)
}

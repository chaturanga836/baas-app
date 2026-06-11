package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/baas-app/control-plane/internal/model"
	"github.com/baas-app/control-plane/internal/provision"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Projects struct {
	pool        *pgxpool.Pool
	provisioner *provision.Provisioner
}

func NewProjects(pool *pgxpool.Pool, provisioner *provision.Provisioner) *Projects {
	return &Projects{pool: pool, provisioner: provisioner}
}

type createProjectRequest struct {
	Name string `json:"name"`
}

func (h *Projects) List(w http.ResponseWriter, r *http.Request) {
	rows, err := h.pool.Query(r.Context(), `
		SELECT id, organization_id, name, slug, db_schema, status, created_at, updated_at
		FROM baas.projects
		WHERE status = 'active'
		ORDER BY created_at DESC
	`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list projects")
		return
	}
	defer rows.Close()

	projects := make([]model.Project, 0)
	for rows.Next() {
		var p model.Project
		if err := rows.Scan(
			&p.ID, &p.OrganizationID, &p.Name, &p.Slug,
			&p.DBSchema, &p.Status, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to read project")
			return
		}
		projects = append(projects, p)
	}

	writeJSON(w, http.StatusOK, map[string]any{"projects": projects})
}

func (h *Projects) Get(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid project id")
		return
	}

	var p model.Project
	err = h.pool.QueryRow(r.Context(), `
		SELECT id, organization_id, name, slug, db_schema, status, created_at, updated_at
		FROM baas.projects
		WHERE id = $1
	`, id).Scan(
		&p.ID, &p.OrganizationID, &p.Name, &p.Slug,
		&p.DBSchema, &p.Status, &p.CreatedAt, &p.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "project not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get project")
		return
	}

	keys, err := h.listAPIKeys(r, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get api keys")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"project":  p,
		"api_keys": keys,
	})
}

func (h *Projects) Create(w http.ResponseWriter, r *http.Request) {
	var req createProjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}

	result, err := h.provisioner.CreateProject(r.Context(), req.Name)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, result)
}

func (h *Projects) listAPIKeys(r *http.Request, projectID uuid.UUID) ([]model.APIKeyPublic, error) {
	rows, err := h.pool.Query(r.Context(), `
		SELECT id, name, key_prefix, role, created_at
		FROM baas.api_keys
		WHERE project_id = $1
		ORDER BY role
	`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	keys := make([]model.APIKeyPublic, 0)
	for rows.Next() {
		var k model.APIKeyPublic
		if err := rows.Scan(&k.ID, &k.Name, &k.KeyPrefix, &k.Role, &k.CreatedAt); err != nil {
			return nil, err
		}
		keys = append(keys, k)
	}
	return keys, nil
}

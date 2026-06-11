package model

import (
	"time"

	"github.com/google/uuid"
)

type Project struct {
	ID             uuid.UUID `json:"id"`
	OrganizationID uuid.UUID `json:"organization_id"`
	Name           string    `json:"name"`
	Slug           string    `json:"slug"`
	DBSchema       string    `json:"db_schema"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type APIKeyPublic struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	KeyPrefix string    `json:"key_prefix"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

type APIKeyWithSecret struct {
	APIKeyPublic
	Secret string `json:"secret"`
}

type CreateProjectResult struct {
	Project Project            `json:"project"`
	Keys    []APIKeyWithSecret `json:"api_keys"`
}

package provision

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/baas-app/control-plane/internal/model"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const defaultOrgID = "00000000-0000-0000-0000-000000000001"

var slugSanitizer = regexp.MustCompile(`[^a-z0-9]+`)

type Provisioner struct {
	pool         *pgxpool.Pool
	migrationDir string
	jwtSecret    string
}

func New(pool *pgxpool.Pool, migrationDir, jwtSecret string) *Provisioner {
	return &Provisioner{
		pool:         pool,
		migrationDir: migrationDir,
		jwtSecret:    jwtSecret,
	}
}

func (p *Provisioner) CreateProject(ctx context.Context, name string) (*model.CreateProjectResult, error) {
	projectID := uuid.New()
	slug := slugify(name)
	if slug == "" {
		slug = "project"
	}
	dbSchema := fmt.Sprintf("project_%s", strings.ReplaceAll(projectID.String(), "-", "")[:12])

	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	now := time.Now().UTC()
	var project model.Project
	err = tx.QueryRow(ctx, `
		INSERT INTO baas.projects (id, organization_id, name, slug, db_schema, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $6)
		RETURNING id, organization_id, name, slug, db_schema, status, created_at, updated_at
	`, projectID, defaultOrgID, name, uniqueSlug(slug, projectID), dbSchema, now).Scan(
		&project.ID, &project.OrganizationID, &project.Name, &project.Slug,
		&project.DBSchema, &project.Status, &project.CreatedAt, &project.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert project: %w", err)
	}

	bucket := fmt.Sprintf("project-%s", projectID.String())
	centrifugoNS := fmt.Sprintf("project:%s", projectID.String())
	_, err = tx.Exec(ctx, `
		INSERT INTO baas.project_secrets (project_id, jwt_secret, minio_bucket, centrifugo_ns)
		VALUES ($1, $2, $3, $4)
	`, projectID, p.jwtSecret, bucket, centrifugoNS)
	if err != nil {
		return nil, fmt.Errorf("insert secrets: %w", err)
	}

	keys, err := p.insertAPIKeys(ctx, tx, projectID)
	if err != nil {
		return nil, err
	}

	if err := p.applyTenantMigrations(ctx, tx, dbSchema); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &model.CreateProjectResult{
		Project: project,
		Keys:    keys,
	}, nil
}

func (p *Provisioner) insertAPIKeys(ctx context.Context, tx pgx.Tx, projectID uuid.UUID) ([]model.APIKeyWithSecret, error) {
	roles := []struct {
		name string
		role string
	}{
		{"anon", "anon"},
		{"service_role", "service_role"},
	}

	keys := make([]model.APIKeyWithSecret, 0, len(roles))
	for _, item := range roles {
		secret, prefix, hash, err := generateAPIKey()
		if err != nil {
			return nil, err
		}

		var key model.APIKeyWithSecret
		err = tx.QueryRow(ctx, `
			INSERT INTO baas.api_keys (project_id, name, key_hash, key_prefix, role)
			VALUES ($1, $2, $3, $4, $5)
			RETURNING id, name, key_prefix, role, created_at
		`, projectID, item.name, hash, prefix, item.role).Scan(
			&key.ID, &key.Name, &key.KeyPrefix, &key.Role, &key.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("insert api key: %w", err)
		}
		key.Secret = secret
		keys = append(keys, key)
	}

	return keys, nil
}

func (p *Provisioner) applyTenantMigrations(ctx context.Context, tx pgx.Tx, schema string) error {
	entries, err := os.ReadDir(p.migrationDir)
	if err != nil {
		return fmt.Errorf("read tenant migrations: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		content, err := os.ReadFile(filepath.Join(p.migrationDir, entry.Name()))
		if err != nil {
			return err
		}
		sql := strings.ReplaceAll(string(content), "{{SCHEMA}}", schema)
		if _, err := tx.Exec(ctx, sql); err != nil {
			return fmt.Errorf("apply %s: %w", entry.Name(), err)
		}
	}
	return nil
}

func slugify(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	s = slugSanitizer.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}

func uniqueSlug(base string, id uuid.UUID) string {
	return fmt.Sprintf("%s-%s", base, id.String()[:8])
}

func generateAPIKey() (secret, prefix, hash string, err error) {
	buf := make([]byte, 32)
	if _, err = rand.Read(buf); err != nil {
		return "", "", "", err
	}
	secret = "baas_" + hex.EncodeToString(buf)
	prefix = secret[:12]
	sum := sha256.Sum256([]byte(secret))
	hash = hex.EncodeToString(sum[:])
	return secret, prefix, hash, nil
}

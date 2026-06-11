package config

import "os"

type Config struct {
	Port                string
	DatabaseURL         string
	JWTSecret           string
	TenantMigrationPath string
}

func Load() Config {
	port := os.Getenv("CONTROL_PLANE_PORT")
	if port == "" {
		port = "8080"
	}

	tenantPath := os.Getenv("TENANT_MIGRATION_PATH")
	if tenantPath == "" {
		tenantPath = "../../migrations/tenant"
	}

	jwtSecret := os.Getenv("CONTROL_PLANE_JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "super-secret-jwt-token-with-at-least-32-characters-long"
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://baas:baas_dev_password@localhost:5432/baas?sslmode=disable"
	}

	return Config{
		Port:                port,
		DatabaseURL:         dbURL,
		JWTSecret:           jwtSecret,
		TenantMigrationPath: tenantPath,
	}
}

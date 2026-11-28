package platform

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/VladAluas/Aedile/internal/db"
	"github.com/VladAluas/Aedile/internal/openbao"
)

func (p *Platform) provisioningClient() (*openbao.Client, error) {
	token := os.Getenv("OPENBAO_TOKEN")
	if token == "" {
		credentials, err := openbao.LoadInitResponse()
		if err != nil {
			return nil, fmt.Errorf("load OpenBao provisioning credentials: %w", err)
		}
		token = credentials.RootToken
	}
	if token == "" {
		return nil, fmt.Errorf("OpenBao provisioning token is empty")
	}

	return openbao.New(p.cfg.OpenBao, token)
}

func (p *Platform) prepareCredentials(ctx context.Context) error {
	admin, err := p.provisioningClient()
	if err != nil {
		return err
	}
	dir := filepath.Join(filepath.Dir(p.cfg.Compose.File), "secrets")
	if err := admin.Configure(ctx, openbao.ConfigureOptions{
		RoleName:       p.cfg.OpenBao.AppRole,
		PolicyName:     p.cfg.OpenBao.Policy,
		ReadPaths:      p.cfg.OpenBao.ReadPaths,
		CredentialsDir: dir,
	}); err != nil {
		return err
	}

	for path, username := range map[string]string{
		"postgres-bootstrap": "aedile_admin",
		"storage":            "aedile_storage",
		"liquibase":          "aedile_migration",
		"metadata":           "aedile_metadata",
	} {
		if err := admin.EnsureCredentials(ctx, path, username); err != nil {
			return fmt.Errorf("provision %s credentials: %w", path, err)
		}
	}
	reader, err := admin.ScopedReader(ctx, "aedile-service-bootstrap", []string{"postgres-bootstrap", "storage"})
	if err != nil {
		return fmt.Errorf("issue bootstrap reader token: %w", err)
	}
	return reader.WriteRuntimeCredentials(ctx, dir, map[string]string{
		"postgres-bootstrap": "postgres",
		"storage":            "minio",
	})
}

func (p *Platform) databaseRoles(ctx context.Context, paths ...string) ([]db.Role, error) {
	admin, err := p.provisioningClient()
	if err != nil {
		return nil, err
	}
	reader, err := admin.ScopedReader(ctx, "aedile-db-"+paths[0], paths)
	if err != nil {
		return nil, err
	}
	roles := make([]db.Role, 0, len(paths))
	for _, path := range paths {
		credentials, err := reader.ReadCredentials(ctx, path)
		if err != nil {
			return nil, fmt.Errorf("read %s credentials: %w", path, err)
		}
		roles = append(roles, db.Role(credentials))
	}
	return roles, nil
}

func (p *Platform) provisionDatabaseRoles(ctx context.Context) error {
	roles, err := p.databaseRoles(ctx, "postgres-bootstrap", "liquibase", "metadata")
	if err != nil {
		return err
	}
	conn, err := db.ConnectRole(p.cfg.Metadata, roles[0])
	if err != nil {
		return err
	}
	defer conn.Close()
	return db.ProvisionRoles(ctx, conn, p.cfg.Metadata.Name, roles[1], roles[2])
}

package platform

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/VladAluas/Aedile/internal/openbao"
)

func (p *Platform) Run(ctx context.Context, args ...string) error {
	cmdArgs := []string{"run", "--rm"}
	if p.cfg.Secrets.Provider != "openbao" {
		cmdArgs = append(cmdArgs, "etl")
		return p.docker.Compose(ctx, append(cmdArgs, args...)...)
	}

	client, err := openbao.New(p.cfg.OpenBao, "")
	if err != nil {
		return err
	}
	dir := filepath.Join(filepath.Dir(p.cfg.Compose.File), "secrets")
	if err := client.LoginAppRole(ctx, dir); err != nil {
		return err
	}
	metadata, err := client.ReadCredentials(ctx, "metadata")
	if err != nil {
		return fmt.Errorf("read ETL metadata credentials: %w", err)
	}

	// Sisyphus 0.10.0 reads its database connection settings from the environment.
	env := []string{
		"METADATA_HOST=metadata_db",
		"METADATA_PORT=5432",
		"METADATA_NAME=" + p.cfg.Metadata.Name,
		"METADATA_USER=" + metadata.Username,
		"METADATA_PASSWORD=" + metadata.Password,
	}
	cmdArgs = append(cmdArgs,
		"-e", "METADATA_HOST",
		"-e", "METADATA_PORT",
		"-e", "METADATA_NAME",
		"-e", "METADATA_USER",
		"-e", "METADATA_PASSWORD",
		"etl",
	)
	return p.docker.ComposeWithEnv(ctx, env, append(cmdArgs, args...)...)
}

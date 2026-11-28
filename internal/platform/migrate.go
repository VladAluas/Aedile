package platform

import (
	"context"
	"fmt"
	"github.com/VladAluas/Aedile/internal/db"
)

func (p *Platform) Migrate(ctx context.Context) error {
	if p.cfg.Secrets.Provider == "openbao" {
		return p.migrateWithOpenBao(ctx)
	}
	return p.docker.Compose(
		ctx,
		"run",
		"--rm",
		"liquibase",
		"--defaults-file=/liquibase/liquibase.properties",
		"update",
	)
}

func (p *Platform) migrateWithOpenBao(ctx context.Context) error {
	roles, err := p.databaseRoles(ctx, "liquibase", "metadata")
	if err != nil {
		return err
	}
	migration := roles[0]
	env := []string{
		"LIQUIBASE_COMMAND_USERNAME=" + migration.Username,
		"LIQUIBASE_COMMAND_PASSWORD=" + migration.Password,
		"LIQUIBASE_COMMAND_URL=jdbc:postgresql://metadata_db:5432/" + p.cfg.Metadata.Name,
	}
	if err := p.docker.ComposeWithEnv(ctx, env,
		"run", "--rm",
		"-e", "LIQUIBASE_COMMAND_USERNAME",
		"-e", "LIQUIBASE_COMMAND_PASSWORD",
		"-e", "LIQUIBASE_COMMAND_URL",
		"liquibase", "--changelog-file=master-changelog.yaml", "update",
	); err != nil {
		return err
	}

	conn, err := db.ConnectRole(p.cfg.Metadata, migration)
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := db.GrantWorkloadAccess(ctx, conn, roles[1].Username); err != nil {
		return fmt.Errorf("grant metadata workload access: %w", err)
	}
	return nil
}

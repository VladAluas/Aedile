package db

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/lib/pq"
)

// Role holds the credentials for a PostgreSQL login.
type Role struct {
	Username string
	Password string
}

// ProvisionRoles creates or updates the logins using credentials supplied by OpenBao.
func ProvisionRoles(ctx context.Context, conn *sql.DB, database string, migration, workload Role) error {
	if !validIdentifier(database) || migration.Username == workload.Username {
		return fmt.Errorf("invalid database name or duplicate database role names")
	}
	for _, role := range []Role{migration, workload} {
		if !validIdentifier(role.Username) || role.Password == "" || strings.ContainsRune(role.Password, 0) {
			return fmt.Errorf("invalid database role credentials")
		}
	}

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Serialize the existence checks and role changes across initializers.
	if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(1435277821)"); err != nil {
		return err
	}
	for _, role := range []Role{migration, workload} {
		var exists bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT FROM pg_roles WHERE rolname = $1)", role.Username).Scan(&exists); err != nil {
			return err
		}
		command := "CREATE ROLE "
		if exists {
			command = "ALTER ROLE "
		}
		if _, err := tx.ExecContext(ctx, command+pq.QuoteIdentifier(role.Username)+" LOGIN PASSWORD "+pq.QuoteLiteral(role.Password)); err != nil {
			return fmt.Errorf("provision PostgreSQL role %q: %w", role.Username, err)
		}
	}

	migrationName := pq.QuoteIdentifier(migration.Username)
	workloadName := pq.QuoteIdentifier(workload.Username)
	databaseName := pq.QuoteIdentifier(database)
	for _, statement := range []string{
		"GRANT CONNECT, CREATE ON DATABASE " + databaseName + " TO " + migrationName,
		"GRANT USAGE, CREATE ON SCHEMA public TO " + migrationName,
		"GRANT CONNECT ON DATABASE " + databaseName + " TO " + workloadName,
	} {
		if _, err := tx.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("grant PostgreSQL login privileges: %w", err)
		}
	}
	return tx.Commit()
}

// GrantWorkloadAccess grants access to objects owned by the migration login.
func GrantWorkloadAccess(ctx context.Context, conn *sql.DB, username string) error {
	if !validIdentifier(username) {
		return fmt.Errorf("invalid workload role name")
	}
	role := pq.QuoteIdentifier(username)
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, schema := range []string{"dp_ctrl", "dp_meta", "dp_monitor"} {
		if _, err := tx.ExecContext(ctx, "GRANT USAGE ON SCHEMA "+schema+" TO "+role); err != nil {
			return fmt.Errorf("grant access to schema %s: %w", schema, err)
		}
		privileges := "SELECT"
		if schema != "dp_monitor" {
			privileges = "SELECT, INSERT, UPDATE, DELETE"
		}
		if _, err := tx.ExecContext(ctx, "GRANT "+privileges+" ON ALL TABLES IN SCHEMA "+schema+" TO "+role); err != nil {
			return fmt.Errorf("grant table access in schema %s: %w", schema, err)
		}
		if schema != "dp_monitor" {
			if _, err := tx.ExecContext(ctx, "GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA "+schema+" TO "+role); err != nil {
				return fmt.Errorf("grant sequence access in schema %s: %w", schema, err)
			}
		}
	}
	return tx.Commit()
}

func validIdentifier(value string) bool {
	return len(value) > 0 && len(value) <= 63 && !strings.ContainsRune(value, 0)
}

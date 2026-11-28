// Package db is used to connect to the metadata db and populate it with the configs
package db

import (
	"database/sql"
	"fmt"
	"net"
	"net/url"
	"strconv"

	_ "github.com/lib/pq"

	"github.com/VladAluas/Aedile/internal/config"
)

func Connect(cfg *config.Config) (*sql.DB, error) {
	return ConnectRole(cfg.Metadata, Role{Username: cfg.Metadata.User, Password: cfg.Metadata.Pass})
}

func ConnectRole(cfg config.MetadataConfig, role Role) (*sql.DB, error) {
	dsn := (&url.URL{
		Scheme:   "postgres",
		Host:     net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)),
		Path:     "/" + cfg.Name,
		User:     url.UserPassword(role.Username, role.Password),
		RawQuery: "sslmode=disable",
	}).String()

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("connect to metadata database: %w", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)

	return db, nil
}

package platform

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/VladAluas/Aedile/internal/config"
	"github.com/VladAluas/Aedile/internal/db"
	"github.com/VladAluas/Aedile/internal/docker"
	"github.com/VladAluas/Aedile/internal/openbao"
)

type Platform struct {
	cfg     *config.Config
	docker  docker.Client
	db      *sql.DB
	openbao *openbao.Client
}

func (p *Platform) DB(ctx context.Context) (*sql.DB, error) {
	if p.db != nil {
		return p.db, nil
	}

	var conn *sql.DB
	var err error
	if p.cfg.Secrets.Provider == "openbao" {
		roles, readErr := p.databaseRoles(ctx, "metadata")
		if readErr != nil {
			return nil, readErr
		}
		conn, err = db.ConnectRole(p.cfg.Metadata, roles[0])
	} else {
		conn, err = db.Connect(p.cfg)
	}
	if err != nil {
		return nil, err
	}

	p.db = conn
	return p.db, nil
}

func New(cfg *config.Config) (*Platform, error) {
	p := &Platform{}

	p.cfg = cfg
	p.docker = docker.New(cfg)

	if cfg.Secrets.Provider == "openbao" {
		client, err := openbao.New(cfg.OpenBao, "")
		if err != nil {
			return nil, fmt.Errorf("create OpenBao client: %w", err)
		}

		p.openbao = client
	}

	return p, nil
}

func (p *Platform) Close() error {
	if p.db == nil {
		return nil
	}

	return p.db.Close()
}

// Package platform orchestrates workflows
package platform

import (
	"context"
	"fmt"
	"os"

	"github.com/VladAluas/Aedile/internal/generator"
)

func (p *Platform) Init(ctx context.Context, skipCompose bool) error {
	if !skipCompose {
		if err := generator.GenerateCompose(p.cfg); err != nil {
			return fmt.Errorf("generate compose: %w", err)
		}
	} else {
		if _, err := os.Stat(p.cfg.Compose.File); err != nil {
			return fmt.Errorf("compose file %q: %w", p.cfg.Compose.File, err)
		}
	}

	if err := p.InitSecrets(ctx); err != nil {
		return fmt.Errorf("initialize secrets: %w", err)
	}

	if p.cfg.Secrets.Provider == "openbao" {
		if err := p.prepareCredentials(ctx); err != nil {
			return fmt.Errorf("prepare OpenBao credentials: %w", err)
		}
	}

	if err := p.InitServices(ctx); err != nil {
		return fmt.Errorf("initialize services: %w", err)
	}

	if p.cfg.Secrets.Provider == "openbao" {
		if err := p.provisionDatabaseRoles(ctx); err != nil {
			return fmt.Errorf("provision database roles: %w", err)
		}
	}
	return nil
}

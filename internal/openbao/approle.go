package openbao

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func (c *Client) LoginAppRole(ctx context.Context, dir string) error {
	values := make(map[string]any, 2)
	for _, key := range []string{"role_id", "secret_id"} {
		data, err := os.ReadFile(filepath.Join(dir, "openbao_"+key))
		if err != nil {
			return fmt.Errorf("read ETL AppRole %s: %w", key, err)
		}
		value := strings.TrimSpace(string(data))
		if value == "" {
			return fmt.Errorf("ETL AppRole %s is empty", key)
		}
		values[key] = value
	}

	response, err := c.client.Logical().WriteWithContext(ctx, "auth/approle/login", values)
	if err != nil {
		return fmt.Errorf("authenticate ETL AppRole: %w", err)
	}
	if response == nil || response.Auth == nil || response.Auth.ClientToken == "" {
		return fmt.Errorf("OpenBao returned no ETL AppRole token")
	}
	c.client.SetToken(response.Auth.ClientToken)
	return nil
}

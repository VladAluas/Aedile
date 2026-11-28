package openbao

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	bao "github.com/openbao/openbao/api/v2"
)

type Credentials struct {
	Username string
	Password string
}

// EnsureCredentials creates the initial value atomically and preserves it on retries.
func (c *Client) EnsureCredentials(ctx context.Context, path, username string) error {
	kv := c.client.KVv2(c.mount)
	_, err := kv.Get(ctx, path)
	if err == nil {
		return nil
	}
	if !errors.Is(err, bao.ErrSecretNotFound) {
		return err
	}

	_, err = kv.Put(ctx, path, map[string]any{
		"username": username,
		"password": rand.Text(),
	}, bao.WithCheckAndSet(0))
	if err != nil {
		// Another initializer may have created the credential first.
		if _, readErr := kv.Get(ctx, path); readErr == nil {
			return nil
		}
	}
	return err
}

func (c *Client) ReadCredentials(ctx context.Context, path string) (Credentials, error) {
	secret, err := c.client.KVv2(c.mount).Get(ctx, path)
	if err != nil {
		return Credentials{}, err
	}
	username, _ := secret.Data["username"].(string)
	password, _ := secret.Data["password"].(string)
	for _, value := range []string{username, password} {
		if strings.TrimSpace(value) != value || value == "" || strings.ContainsAny(value, "\r\n\x00") {
			return Credentials{}, fmt.Errorf("invalid username or password at %q", path)
		}
	}
	return Credentials{Username: username, Password: password}, nil
}

func (c *Client) WriteRuntimeCredentials(ctx context.Context, dir string, accounts map[string]string) error {
	for path, prefix := range accounts {
		credentials, err := c.ReadCredentials(ctx, path)
		if err != nil {
			return fmt.Errorf("read %s credentials: %w", path, err)
		}
		if err := writePrivateFile(filepath.Join(dir, prefix+"_username"), credentials.Username); err != nil {
			return err
		}
		if err := writePrivateFile(filepath.Join(dir, prefix+"_password"), credentials.Password); err != nil {
			return err
		}
	}
	return nil
}

func (c *Client) ScopedReader(ctx context.Context, policy string, paths []string) (*Client, error) {
	var rules strings.Builder
	for _, path := range paths {
		fmt.Fprintf(&rules, "path %q { capabilities = [\"read\"] }\n", c.mount+"/data/"+path)
	}
	if err := c.client.Sys().PutPolicyWithContext(ctx, policy, rules.String()); err != nil {
		return nil, err
	}
	secret, err := c.client.Auth().Token().CreateWithContext(ctx, &bao.TokenCreateRequest{
		Policies: []string{policy}, TTL: "5m", NoDefaultPolicy: true,
	})
	if err != nil {
		return nil, err
	}
	if secret == nil || secret.Auth == nil || secret.Auth.ClientToken == "" {
		return nil, fmt.Errorf("OpenBao returned no scoped token")
	}
	client, err := c.client.Clone()
	if err != nil {
		return nil, err
	}
	client.SetToken(secret.Auth.ClientToken)
	return &Client{client: client, mount: c.mount}, nil
}

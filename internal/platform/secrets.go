package platform

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/VladAluas/Aedile/internal/openbao"
)

func (p *Platform) InitSecrets(ctx context.Context) error {
	switch p.cfg.Secrets.Provider {
	case "none", "":
		fmt.Println("No secrets provider configured.")
		return nil

	case "openbao":
		fmt.Println("Starting OpenBao...")

		if err := p.docker.Compose(ctx, "up", "-d", "openbao"); err != nil {
			return fmt.Errorf("start OpenBao: %w", err)
		}

		// Wait until OpenBao's HTTP API responds.
		if err := p.WaitForOpenBao(ctx); err != nil {
			return err
		}

		status, err := p.openbao.Status(ctx)
		if err != nil {
			return fmt.Errorf("check OpenBao status: %w", err)
		}

		if !status.Initialized {
			fmt.Println("Initializing OpenBao...")

			result, err := p.openbao.Initialize(ctx, 5, 3, nil, "")
			if err != nil {
				return err
			}

			if err := openbao.SaveInitResponse(result); err != nil {
				return fmt.Errorf("OpenBao initialized but saving credentials failed: %w", err)
			}
			fmt.Println("OpenBao initialized. Credentials saved.")
			status, err = p.openbao.Status(ctx)
			if err != nil {
				return fmt.Errorf("check OpenBao status after initialization: %w", err)
			}
		}

		if status.Sealed {
			fmt.Println("Unsealing OpenBao...")

			credentials, err := openbao.LoadInitResponse()
			if err != nil {
				return err
			}

			fmt.Printf("Loaded %d unseal keys\n", len(credentials.KeysB64))
			for i, key := range credentials.KeysB64 {
				status, err = p.openbao.Unseal(ctx, key)
				if err != nil {
					return fmt.Errorf("unseal OpenBao: %w", err)
				}

				fmt.Printf(
					"Key %d: progress=%d/%d, sealed=%t\n",
					i+1,
					status.Progress,
					status.T,
					status.Sealed,
				)

				if !status.Sealed {
					break
				}
			}

			if status.Sealed {
				return fmt.Errorf("OpenBao remains sealed")
			}
		}

		fmt.Println("OpenBao is initialized and unsealed")

		return nil

	default:
		return fmt.Errorf("unsupported secrets provider: %s", p.cfg.Secrets.Provider)
	}
}

func (p *Platform) SeedSecrets(ctx context.Context) error {
	token := os.Getenv("OPENBAO_TOKEN")
	if token == "" {
		return fmt.Errorf("OPENBAO_TOKEN is not set")
	}

	client, err := openbao.New(
		p.cfg.OpenBao,
		token,
	)
	if err != nil {
		return err
	}

	return client.Seed(ctx, p.cfg.Secrets.Values)
}

func (p *Platform) WaitForOpenBao(ctx context.Context) error {
	address := p.cfg.OpenBao.Address
	if address == "" {
		address = fmt.Sprintf(
			"http://%s:%d",
			p.cfg.OpenBao.Host,
			p.cfg.OpenBao.Port,
		)
	}

	url := strings.TrimRight(address, "/") + "/v1/sys/health"

	client := &http.Client{Timeout: 2 * time.Second}

	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	timeout, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	for {
		req, err := http.NewRequestWithContext(timeout, http.MethodGet, url, nil)
		if err != nil {
			return err
		}

		resp, err := client.Do(req)
		if err == nil {
			resp.Body.Close()

			// OpenBao responds with 501 when uninitialized
			// and 503 when sealed. Both mean the API is ready.
			if resp.StatusCode == 200 ||
				resp.StatusCode == 429 ||
				resp.StatusCode == 501 ||
				resp.StatusCode == 503 {
				return nil
			}
		}

		select {
		case <-timeout.Done():
			return fmt.Errorf("OpenBao API not ready: %w", timeout.Err())
		case <-ticker.C:
		}
	}
}

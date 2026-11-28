package openbao

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	bao "github.com/openbao/openbao/api/v2"
)

const initFile = ".aedile/openbao/init.json"

func SaveInitResponse(result *bao.InitResponse) error {
	if result == nil {
		return fmt.Errorf("empty Openbao initialization response")
	}

	if err := os.MkdirAll(filepath.Dir(initFile), 0o700); err != nil {
		return err
	}

	data, err := json.MarshalIndent(result, "", " ")
	if err != nil {
		return err
	}

	file, err := os.OpenFile(
		initFile,
		os.O_WRONLY|os.O_CREATE|os.O_EXCL,
		0o600,
	)
	if err != nil {
		return fmt.Errorf("create OpenBao credentials file: %w", err)
	}
	defer file.Close()

	if _, err := file.Write(data); err != nil {
		return err
	}
	return file.Sync()
}

func LoadInitResponse() (*bao.InitResponse, error) {
	data, err := os.ReadFile(initFile)
	if err != nil {
		return nil, fmt.Errorf("read OpenBao credentials:%w", err)
	}

	var result bao.InitResponse

	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("decode OpenBao credentials: %w", err)
	}

	return &result, nil
}

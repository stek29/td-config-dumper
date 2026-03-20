package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/go-faster/errors"
)

const dcConfigURL = "https://api.telega.info/v1/dc-proxy"

type dcConfig struct {
	DCs []dcEntry `json:"dcs"`
}

type dcEntry struct {
	ID        int         `json:"id"`
	Addresses []dcAddress `json:"addresses"`
}

type dcAddress struct {
	Host string `json:"host"`
	Port int    `json:"port"`
}

func main() {
	if err := run(context.Background()); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "error: %+v\n", err)
		os.Exit(1)
	}
}

func run(parent context.Context) error {
	ctx, cancel := context.WithTimeout(parent, 15*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, dcConfigURL, nil)
	if err != nil {
		return errors.Wrap(err, "build request")
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return errors.Wrap(err, "fetch dc config")
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return errors.Errorf("unexpected status: %s", resp.Status)
	}

	var cfg dcConfig
	if err := json.NewDecoder(resp.Body).Decode(&cfg); err != nil {
		return errors.Wrap(err, "decode dc config")
	}

	for _, dc := range cfg.DCs {
		for _, addr := range dc.Addresses {
			fmt.Printf("dc_id=%d addr=%s:%d\n", dc.ID, addr.Host, addr.Port)
		}
	}

	return nil
}

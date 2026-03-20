package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/go-faster/errors"
	"go.uber.org/zap"

	tdcrypto "github.com/gotd/td/crypto"
	"github.com/gotd/td/exchange"
	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/dcs"
	"github.com/gotd/td/tg"
)

type config struct {
	addr    string
	appID   int
	appHash string
	dc      int
	testDC  bool
	ipv6    bool
	timeout time.Duration
	keyFiles string
	debug   bool
}

func main() {
	if err := run(context.Background(), readConfig()); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "error: %+v\n", err)
		os.Exit(1)
	}
}

func readConfig() config {
	cfg := config{}
	flag.StringVar(&cfg.addr, "addr", envOr("TG_DC_ADDR", telegram.AddrProduction), "Telegram DC address in host:port form")
	flag.IntVar(&cfg.appID, "app-id", envInt("APP_ID", 0), "Telegram app id")
	flag.StringVar(&cfg.appHash, "app-hash", envOr("APP_HASH", ""), "Telegram app hash")
	flag.IntVar(&cfg.dc, "dc", envInt("TG_DC_ID", 2), "Telegram DC id")
	flag.BoolVar(&cfg.testDC, "test", envBool("TG_TEST_DC", false), "use test DC mode")
	flag.BoolVar(&cfg.ipv6, "ipv6", envBool("TG_PREFER_IPV6", false), "prefer IPv6 DC addresses")
	flag.BoolVar(&cfg.debug, "debug", envBool("TG_DEBUG", false), "enable verbose gotd/td logs")
	flag.DurationVar(&cfg.timeout, "timeout", envDuration("TG_TIMEOUT", 20*time.Second), "connect and request timeout")
	flag.StringVar(&cfg.keyFiles, "public-keys", envOr("TG_PUBLIC_KEYS", ""), "comma-separated PEM/CRT files with MTProto RSA public keys")
	flag.Parse()
	return cfg
}

func run(parent context.Context, cfg config) error {
	if cfg.appID == 0 {
		return errors.New("missing app id: set -app-id or APP_ID")
	}
	if cfg.appHash == "" {
		return errors.New("missing app hash: set -app-hash or APP_HASH")
	}
	if _, _, err := net.SplitHostPort(cfg.addr); err != nil {
		return errors.Wrap(err, "parse -addr")
	}
	publicKeys, err := loadPublicKeys(cfg.keyFiles)
	if err != nil {
		return err
	}

	log := zap.NewNop()
	if cfg.debug {
		log, err = zap.NewDevelopment()
		if err != nil {
			return errors.Wrap(err, "create logger")
		}
	}
	defer func() { _ = log.Sync() }()

	client := telegram.NewClient(cfg.appID, cfg.appHash, telegram.Options{
		DC: cfg.dc,
		DCList: dcs.List{
			Test: cfg.testDC,
			Options: []tg.DCOption{
				{
					ID:        cfg.dc,
					IPAddress: host(cfg.addr),
					Port:      port(cfg.addr),
				},
			},
		},
		Resolver: dcs.Plain(dcs.PlainOptions{
			PreferIPv6: cfg.ipv6,
		}),
		Logger:     log,
		PublicKeys: publicKeys,
	})

	ctx, cancel := context.WithTimeout(parent, cfg.timeout)
	defer cancel()

	return client.Run(ctx, func(ctx context.Context) error {
		api := client.API()
		result, err := api.HelpGetConfig(ctx)
		if err != nil {
			return errors.Wrap(err, "help.getConfig")
		}

		return printConfig(cfg, publicKeys, result)
	})
}

func printConfig(cfg config, publicKeys []exchange.PublicKey, result *tg.Config) error {
	payload, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return errors.Wrap(err, "marshal config")
	}

	fmt.Println("=== Request ===")
	fmt.Printf("address: %s\n", cfg.addr)
	fmt.Printf("dc_id: %d\n", cfg.dc)
	fmt.Printf("test_mode: %t\n", cfg.testDC)
	fmt.Printf("prefer_ipv6: %t\n", cfg.ipv6)
	fmt.Printf("public_key_files: %s\n", cfg.keyFiles)

	fmt.Println()
	fmt.Println("=== Loaded MTProto Public Keys ===")
	for idx, key := range publicKeys {
		fmt.Printf("%d. fingerprint: %d\n", idx+1, key.Fingerprint())
	}

	fmt.Println()
	fmt.Println("=== Full help.getConfig ===")
	fmt.Println(string(payload))

	return nil
}

func loadPublicKeys(value string) ([]exchange.PublicKey, error) {
	if strings.TrimSpace(value) == "" {
		return nil, errors.New("missing MTProto public keys: set -public-keys or TG_PUBLIC_KEYS")
	}

	parts := strings.Split(value, ",")
	keys := make([]exchange.PublicKey, 0, len(parts))
	for _, part := range parts {
		path := strings.TrimSpace(part)
		if path == "" {
			continue
		}

		data, err := os.ReadFile(filepath.Clean(path))
		if err != nil {
			return nil, errors.Wrapf(err, "read public keys from %q", path)
		}
		rsaKeys, err := tdcrypto.ParseRSAPublicKeys(data)
		if err != nil {
			return nil, errors.Wrapf(err, "parse public keys from %q", path)
		}
		for _, key := range rsaKeys {
			keys = append(keys, exchange.PublicKey{RSA: key})
		}
	}

	if len(keys) == 0 {
		return nil, errors.New("no MTProto public keys loaded")
	}

	return keys, nil
}

func host(addr string) string {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		panic(err)
	}
	return host
}

func port(addr string) int {
	_, value, err := net.SplitHostPort(addr)
	if err != nil {
		panic(err)
	}

	n, err := strconv.Atoi(value)
	if err != nil {
		panic(err)
	}
	return n
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func envInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	n, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return n
}

func envBool(key string, fallback bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	ok, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return ok
}

func envDuration(key string, fallback time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	d, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}
	return d
}

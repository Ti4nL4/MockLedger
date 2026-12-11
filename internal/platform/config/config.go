// Package config loads process configuration from the environment.
// Load reads a local .env file first (working directory, then next to go.mod)
// and does not override variables the process already has.
package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Env      string
	LogLevel string

	HTTPAddr        string
	ShutdownTimeout time.Duration

	DatabaseURL string
	RedisURL    string

	ChainID        int64
	RPCURL         string
	RPCFallbackURL string
	GatewayAddress string
	HotWallet      string

	PublicBaseURL  string // web origin used to build /pay/{payment_id} links
	SandboxEnabled bool   // mounts /sandbox; local Anvil only
}

func Load() (Config, error) {
	if err := loadDotEnv(); err != nil {
		return Config{}, err
	}

	cfg := Config{
		Env:             getenv("MOCKLEDGER_ENV", "local"),
		LogLevel:        getenv("MOCKLEDGER_LOG_LEVEL", "info"),
		HTTPAddr:        getenv("MOCKLEDGER_HTTP_ADDR", ":8080"),
		DatabaseURL:     getenv("MOCKLEDGER_DATABASE_URL", ""),
		RedisURL:        getenv("MOCKLEDGER_REDIS_URL", ""),
		RPCURL:          getenv("MOCKLEDGER_RPC_URL", ""),
		RPCFallbackURL:  getenv("MOCKLEDGER_RPC_FALLBACK_URL", ""),
		GatewayAddress:  getenv("MOCKLEDGER_GATEWAY_ADDRESS", ""),
		HotWallet:       getenv("MOCKLEDGER_HOT_WALLET", ""),
		PublicBaseURL:   getenv("MOCKLEDGER_PUBLIC_BASE_URL", "http://localhost:3000"),
		ShutdownTimeout: 15 * time.Second,
	}

	if v := os.Getenv("MOCKLEDGER_SANDBOX_ENABLED"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return Config{}, fmt.Errorf("MOCKLEDGER_SANDBOX_ENABLED: %w", err)
		}
		cfg.SandboxEnabled = b
	}

	if v := os.Getenv("MOCKLEDGER_CHAIN_ID"); v != "" {
		id, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return Config{}, fmt.Errorf("MOCKLEDGER_CHAIN_ID: %w", err)
		}
		cfg.ChainID = id
	}

	if v := os.Getenv("MOCKLEDGER_SHUTDOWN_TIMEOUT"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return Config{}, fmt.Errorf("MOCKLEDGER_SHUTDOWN_TIMEOUT: %w", err)
		}
		cfg.ShutdownTimeout = d
	}

	return cfg, nil
}

func getenv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

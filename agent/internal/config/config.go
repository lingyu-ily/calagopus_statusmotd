package config

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

type Wings struct {
	UUID    string `yaml:"uuid"`
	TokenID string `yaml:"token_id"`
	Token   string `yaml:"token"`
	Remote  string `yaml:"remote"`
}

type Config struct {
	WingsPath      string
	PollInterval   string
	ProbeInterval  string
	SnapshotMaxAge string
	HealthAddress  string
	StopGrace      string
	Wings          Wings
}

func Load() (Config, error) {
	path := env("STATUSMOTD_WINGS_CONFIG", "/etc/calagopus-wings/config.yml")
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read Wings config: %w", err)
	}
	var wings Wings
	if err := yaml.Unmarshal(data, &wings); err != nil {
		return Config{}, fmt.Errorf("parse Wings config: %w", err)
	}
	if wings.UUID == "" || wings.TokenID == "" || wings.Token == "" || wings.Remote == "" {
		return Config{}, errors.New("Wings config requires uuid, token_id, token, and remote")
	}
	wings.Remote = strings.TrimRight(wings.Remote, "/")
	return Config{
		WingsPath: path, PollInterval: env("STATUSMOTD_POLL_INTERVAL", "2s"),
		ProbeInterval: env("STATUSMOTD_PROBE_INTERVAL", "1s"), SnapshotMaxAge: env("STATUSMOTD_SNAPSHOT_MAX_AGE", "5m"),
		HealthAddress: env("STATUSMOTD_HEALTH_ADDRESS", "127.0.0.1:9088"), StopGrace: env("STATUSMOTD_STOP_GRACE", "4s"), Wings: wings,
	}, nil
}

func env(name, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(name)); value != "" {
		return value
	}
	return fallback
}

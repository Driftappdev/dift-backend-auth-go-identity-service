package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"gopkg.in/yaml.v2"
)

type Config struct {
	Server struct {
		HTTPPort        int `yaml:"http_port"`
		GRPCPort        int `yaml:"grpc_port"`
		ReadTimeoutSec  int `yaml:"read_timeout_seconds"`
		WriteTimeoutSec int `yaml:"write_timeout_seconds"`
		IdleTimeoutSec  int `yaml:"idle_timeout_seconds"`
		ShutdownSec     int `yaml:"shutdown_timeout_seconds"`
	} `yaml:"server"`

	Postgres struct {
		Host         string `yaml:"host"`
		Port         int    `yaml:"port"`
		User         string `yaml:"user"`
		Password     string `yaml:"password"`
		DBName       string `yaml:"dbname"`
		SSLMode      string `yaml:"sslmode"`
		MaxOpenConns int    `yaml:"max_open_conns"`
		MaxIdleConns int    `yaml:"max_idle_conns"`
	} `yaml:"postgres"`

	Identity struct {
		DefaultRole string `yaml:"default_role"`
	} `yaml:"identity"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	cfg.applyEnvOverrides()
	cfg.applyDefaults()
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (c *Config) applyDefaults() {
	if c.Server.HTTPPort == 0 {
		c.Server.HTTPPort = 3011
	}
	if c.Server.GRPCPort == 0 {
		c.Server.GRPCPort = 9091
	}
	if c.Server.ReadTimeoutSec <= 0 {
		c.Server.ReadTimeoutSec = 10
	}
	if c.Server.WriteTimeoutSec <= 0 {
		c.Server.WriteTimeoutSec = 10
	}
	if c.Server.IdleTimeoutSec <= 0 {
		c.Server.IdleTimeoutSec = 60
	}
	if c.Server.ShutdownSec <= 0 {
		c.Server.ShutdownSec = 10
	}
	if c.Postgres.SSLMode == "" {
		c.Postgres.SSLMode = "disable"
	}
	if c.Postgres.MaxOpenConns <= 0 {
		c.Postgres.MaxOpenConns = 25
	}
	if c.Postgres.MaxIdleConns <= 0 {
		c.Postgres.MaxIdleConns = 10
	}
	if c.Identity.DefaultRole == "" {
		c.Identity.DefaultRole = "user"
	}
}

func (c *Config) applyEnvOverrides() {
	overrideInt(&c.Server.HTTPPort, "SERVER_PORT")
	overrideInt(&c.Server.GRPCPort, "SERVER_GRPC_PORT")
	overrideInt(&c.Server.ReadTimeoutSec, "SERVER_READ_TIMEOUT_SECONDS")
	overrideInt(&c.Server.WriteTimeoutSec, "SERVER_WRITE_TIMEOUT_SECONDS")
	overrideInt(&c.Server.IdleTimeoutSec, "SERVER_IDLE_TIMEOUT_SECONDS")
	overrideInt(&c.Server.ShutdownSec, "SERVER_SHUTDOWN_TIMEOUT_SECONDS")
	overrideString(&c.Postgres.Host, "DB_HOST")
	overrideInt(&c.Postgres.Port, "DB_PORT")
	overrideString(&c.Postgres.User, "DB_USER")
	overrideString(&c.Postgres.Password, "DB_PASSWORD")
	overrideString(&c.Postgres.DBName, "DB_NAME")
	overrideString(&c.Postgres.SSLMode, "DB_SSLMODE")
	overrideString(&c.Identity.DefaultRole, "IDENTITY_DEFAULT_ROLE")
}

func (c *Config) validate() error {
	if c.Postgres.Host == "" || c.Postgres.User == "" || c.Postgres.DBName == "" {
		return fmt.Errorf("postgres config requires host,user,dbname")
	}
	if c.Postgres.Port <= 0 {
		return fmt.Errorf("postgres.port must be greater than zero")
	}
	if c.Server.HTTPPort <= 0 || c.Server.GRPCPort <= 0 {
		return fmt.Errorf("server ports must be greater than zero")
	}
	return nil
}

func overrideString(dest *string, key string) {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		*dest = v
	}
}

func overrideInt(dest *int, key string) {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			*dest = n
		}
	}
}

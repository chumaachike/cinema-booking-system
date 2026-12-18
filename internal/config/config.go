package config

import "time"

type Config struct {
	Addr     string
	Env      string
	LogLevel string
	Database DatabaseConfig
	Redis    RedisConfig
}

type DatabaseConfig struct {
	URL               string
	MaxConns          int32
	MinConns          int32
	MaxConnLifetime   time.Duration
	MaxConnIdleTime   time.Duration
	HealthCheckPeriod time.Duration
	ConnectTimeout    time.Duration
	QueryTimeout      time.Duration
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

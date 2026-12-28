package config

import "time"

type Config struct {
	Addr     string
	Env      string
	LogLevel string
	JWT      JWTConfig
	Database DatabaseConfig
	Redis    RedisConfig
}

type JWTConfig struct {
	Secret         string
	Issuer         string
	Audience       string
	AccessTokenTTL time.Duration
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

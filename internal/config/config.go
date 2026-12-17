package config

type Config struct {
	Addr     string
	Env      string
	LogLevel string
	Database DatabaseConfig
	Redis    RedisConfig
}

type DatabaseConfig struct {
	URL string
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

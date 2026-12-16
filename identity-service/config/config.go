package config

import (
	_ "embed"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/Egor-Pomidor-pdf/db_project/common/configfile"
	"github.com/Egor-Pomidor-pdf/db_project/common/kafkaconfig"
)

//go:embed config.yaml
var defaults []byte

var (
	instance *Config
	once     sync.Once
)

// Instance returns singleton config instance
func Instance() *Config {
	once.Do(func() {
		instance = &Config{}

		if err := configfile.Load(defaults, instance); err != nil {
			log.Fatalf("config error: %s", err)
		}
		if err := instance.Kafka.Connection.Validate(); err != nil {
			log.Fatal(err)
		}
		if err := instance.Kafka.Analytics.Validate(); err != nil {
			log.Fatal(err)
		}
		if instance.Server.GRPCAddr == "" || instance.LogisticsGRPCAddr == "" || instance.LogisticsTimeout <= 0 {
			log.Fatal("invalid gRPC settings")
		}
	})

	return instance
}

// ServerConfig - HTTP and gRPC server configuration
type ServerConfig struct {
	GRPCAddr        string `yaml:"grpcAddr" env:"GRPC_ADDR"`
	HTTPAddr        string `yaml:"httpAddr"        env:"HTTP_ADDR"        env-default:":8080"`
	ShutdownTimeout string `yaml:"shutdownTimeout" env:"SHUTDOWN_TIMEOUT" env-default:"10s"`
}

// PostgresConfig - PostgreSQL configuration
type PostgresConfig struct {
	Host            string        `yaml:"host"            env:"POSTGRES_HOST"            env-default:"localhost"`
	Port            int           `yaml:"port"            env:"POSTGRES_PORT"            env-default:"5432"`
	User            string        `yaml:"user"            env:"POSTGRES_USER"            env-default:"postgres"`
	Password        string        `yaml:"password"        env:"POSTGRES_PASSWORD"        env-default:"postgres"`
	Database        string        `yaml:"database"        env:"POSTGRES_DATABASE"        env-default:"identity_service"`
	SSLMode         string        `yaml:"sslMode"         env:"POSTGRES_SSL_MODE"        env-default:"disable"`
	MaxConns        int32         `yaml:"maxConns"        env:"POSTGRES_MAX_CONNS"       env-default:"25"`
	MinConns        int32         `yaml:"minConns"        env:"POSTGRES_MIN_CONNS"       env-default:"5"`
	MaxConnLifetime time.Duration `yaml:"maxConnLifetime" env:"POSTGRES_MAX_CONN_LIFETIME" env-default:"5m"`
	MaxConnIdleTime time.Duration `yaml:"maxConnIdleTime" env:"POSTGRES_MAX_CONN_IDLE_TIME" env-default:"1m"`
	ConnectTimeout  time.Duration `yaml:"connectTimeout"  env:"POSTGRES_CONNECT_TIMEOUT" env-default:"10s"`
}

// DSN returns PostgreSQL connection string
func (c PostgresConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.Database, c.SSLMode,
	)
}

// RedisConfig - Redis configuration
type RedisConfig struct {
	Addr         string        `yaml:"addr"         env:"REDIS_ADDR"         env-default:"localhost:6379"`
	DB           int           `yaml:"db"           env:"REDIS_DB"           env-default:"0"`
	DialTimeout  time.Duration `yaml:"dialTimeout"  env:"REDIS_DIAL_TIMEOUT"  env-default:"5s"`
	ReadTimeout  time.Duration `yaml:"readTimeout"  env:"REDIS_READ_TIMEOUT"  env-default:"3s"`
	WriteTimeout time.Duration `yaml:"writeTimeout" env:"REDIS_WRITE_TIMEOUT" env-default:"3s"`
	PoolSize     int           `yaml:"poolSize"     env:"REDIS_POOL_SIZE"     env-default:"10"`
}

// JWTConfig - JWT configuration
type JWTConfig struct {
	SecretKey     string        `yaml:"secretKey"     env:"JWT_SECRET"         env-required:"true"`
	RefreshSecret string        `yaml:"refreshSecret" env:"JWT_REFRESH_SECRET" env-required:"true"`
	Issuer        string        `yaml:"issuer"        env:"JWT_ISSUER"         env-default:"identity-service"`
	AccessTTL     time.Duration `yaml:"accessTTL"     env:"JWT_ACCESS_TTL" env-default:"15m"`
	RefreshTTL    time.Duration `yaml:"refreshTTL"    env:"JWT_REFRESH_TTL" env-default:"720h"`
	GracePeriod   time.Duration `yaml:"gracePeriod"   env:"JWT_GRACE_PERIOD" env-default:"30s"`
}

// PassConfig - Password hashing configuration
type PassConfig struct {
	Cost int `yaml:"cost" env:"PASS_COST" env-default:"10"`
}

// ControllerConfig - HTTP controller configuration
type ControllerConfig struct {
	CookieDomain      string `yaml:"cookieDomain"      env:"COOKIE_DOMAIN"`
	CookieSecure      bool   `yaml:"cookieSecure"      env:"COOKIE_SECURE"       env-default:"false"`
	RefreshCookieName string `yaml:"refreshCookieName" env:"REFRESH_COOKIE_NAME" env-default:"refresh_token"`
}

// GracefulConfig - Graceful shutdown configuration
type GracefulConfig struct {
	Timeout time.Duration `yaml:"timeout" env:"GRACEFUL_TIMEOUT" env-default:"10s"`
}

// CORSConfig - CORS configuration
type CORSConfig struct {
	AllowOrigins     []string
	AllowMethods     []string
	AllowHeaders     []string
	AllowCredentials bool
	ExposeHeaders    []string
	MaxAge           time.Duration
}

// DefaultCORSConfig returns default CORS configuration
func DefaultCORSConfig() CORSConfig {
	return CORSConfig{
		AllowOrigins: []string{
			"http://localhost",
			"http://localhost:3000",
			"http://localhost:4173",
			"http://localhost:5173",
			"http://localhost:5174",
			"http://localhost:8080",
			"http://127.0.0.1",
			"http://127.0.0.1:3000",
			"http://127.0.0.1:5173",
			"http://127.0.0.1:5174",
		},
		AllowMethods: []string{
			"GET",
			"POST",
			"PUT",
			"DELETE",
			"PATCH",
			"OPTIONS",
		},
		AllowHeaders: []string{
			"Origin",
			"Content-Type",
			"Authorization",
			"X-Refresh-Token",
			"X-Device-Fingerprint",
			"Accept",
		},
		AllowCredentials: true,
		ExposeHeaders: []string{
			"Content-Length",
			"Authorization",
		},
		MaxAge: 12 * time.Hour,
	}
}

type KafkaConfig struct {
	kafkaconfig.Connection `yaml:",inline"`
	Analytics              kafkaconfig.Analytics `yaml:"analytics"`
}

// Config holds the Identity service configuration.
type Config struct {
	LogisticsGRPCAddr string           `yaml:"logisticsGRPCAddr" env:"LOGISTICS_GRPC_ADDR"`
	LogisticsTimeout  time.Duration    `yaml:"logisticsTimeout" env:"LOGISTICS_TIMEOUT"`
	Kafka             KafkaConfig      `yaml:"kafka"`
	Env               string           `yaml:"env"        env:"APP_ENV"        env-default:"local"`
	Server            ServerConfig     `yaml:"server"`
	Controller        ControllerConfig `yaml:"controller"`
	Postgres          PostgresConfig   `yaml:"postgres"`
	Redis             RedisConfig      `yaml:"redis"`
	JWT               JWTConfig        `yaml:"jwt"`
	Pass              PassConfig       `yaml:"pass"`

	Graceful GracefulConfig `yaml:"graceful"`
}

// ShutdownTimeout returns graceful shutdown timeout
func (c *Config) ShutdownTimeout() time.Duration {
	return c.Graceful.Timeout
}

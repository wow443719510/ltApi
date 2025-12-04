package config

import (
    "time"
    "github.com/spf13/viper"
)

type ServerConfig struct {
    ManageAddr string
    AppAddr    string
}

type JWTConfig struct {
    Secret        string
    ExpiresMinutes int
}

type DatabaseConfig struct {
    Host          string `mapstructure:"host"`
    Port          int    `mapstructure:"port"`
    Username      string `mapstructure:"username"`
    Password      string `mapstructure:"password"`
    Database      string `mapstructure:"database"`
    Charset       string `mapstructure:"charset"`
    MaxIdleConns  int    `mapstructure:"max_idle_conns"`
    MaxOpenConns  int    `mapstructure:"max_open_conns"`
    LogMode       bool   `mapstructure:"log_mode"`
}

type RedisConfig struct {
    Host     string `mapstructure:"host"`
    Port     int    `mapstructure:"port"`
    Password string `mapstructure:"password"`
    DB       int    `mapstructure:"db"`
    PoolSize int    `mapstructure:"pool_size"`
}

type Config struct {
    Server ServerConfig
    JWT    JWTConfig
    Database DatabaseConfig `mapstructure:"database"`
    Redis  RedisConfig
    LogLevel string
}

func Load() *Config {
    v := viper.New()
    v.SetConfigName("config")
    v.SetConfigType("yaml")
    v.AddConfigPath("configs")
    v.AutomaticEnv()

    _ = v.ReadInConfig()

    v.SetDefault("Server.ManageAddr", ":8080")
    v.SetDefault("Server.AppAddr", ":8081")
    v.SetDefault("JWT.Secret", "lantunzhipin")
    v.SetDefault("JWT.ExpiresMinutes", 120)
    v.SetDefault("LogLevel", "info")
    v.SetDefault("database.charset", "utf8mb4")

    c := &Config{}
    _ = v.Unmarshal(&c)
    if c.JWT.ExpiresMinutes <= 0 {
        c.JWT.ExpiresMinutes = int((2 * time.Hour).Minutes())
    }
    return c
}


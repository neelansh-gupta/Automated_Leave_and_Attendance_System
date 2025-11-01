package config

import (
    "os"
)

type Config struct {
    ServerAddress string
    JWTSecret     string
    DBPath        string
    DBDSN         string
}

func Load() Config {
    addr := os.Getenv("SERVER_ADDR")
    if addr == "" {
        addr = ":8080"
    }
    secret := os.Getenv("JWT_SECRET")
    if secret == "" {
        secret = "dev-secret-change-me"
    }
    dbPath := os.Getenv("DB_PATH")
    if dbPath == "" {
        dbPath = "app.db"
    }
    dsn := os.Getenv("DB_DSN")
    return Config{
        ServerAddress: addr,
        JWTSecret:     secret,
        DBPath:        dbPath,
        DBDSN:         dsn,
    }
}



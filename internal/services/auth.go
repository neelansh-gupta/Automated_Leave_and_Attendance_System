package services

import (
    "time"

    "github.com/golang-jwt/jwt/v5"
    "postman-task2/internal/config"
    "postman-task2/internal/models"
)

func GenerateJWT(cfg config.Config, user models.User) (string, error) {
    claims := jwt.MapClaims{
        "uid":  user.ID,
        "role": string(user.Role),
        "exp":  time.Now().Add(24 * time.Hour).Unix(),
        "iat":  time.Now().Unix(),
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString([]byte(cfg.JWTSecret))
}



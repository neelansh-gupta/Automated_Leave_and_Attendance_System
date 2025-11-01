package middleware

import (
    "net/http"
    "strings"

    "github.com/gin-gonic/gin"
    "github.com/golang-jwt/jwt/v5"
    "postman-task2/internal/config"
)

func AuthRequired(cfg config.Config) gin.HandlerFunc {
    return func(c *gin.Context) {
        header := c.GetHeader("Authorization")
        if header == "" || !strings.HasPrefix(header, "Bearer ") {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
            return
        }
        tokenStr := strings.TrimPrefix(header, "Bearer ")
        token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
            return []byte(cfg.JWTSecret), nil
        })
        if err != nil || !token.Valid {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
            return
        }
        claims, ok := token.Claims.(jwt.MapClaims)
        if !ok {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid claims"})
            return
        }
        c.Set("userId", uint(claims["uid"].(float64)))
        c.Set("role", claims["role"].(string))
        c.Next()
    }
}

func Roles(allowed ...string) gin.HandlerFunc {
    allowedSet := map[string]struct{}{}
    for _, r := range allowed { allowedSet[r] = struct{}{} }
    return func(c *gin.Context) {
        roleVal, exists := c.Get("role")
        if !exists { c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "no role"}); return }
        if _, ok := allowedSet[roleVal.(string)]; !ok {
            c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
            return
        }
        c.Next()
    }
}



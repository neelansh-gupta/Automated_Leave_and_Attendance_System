package handlers

import (
    "net/http"
    "strings"
    "time"

    "github.com/gin-gonic/gin"
    "golang.org/x/crypto/bcrypt"
    "gorm.io/gorm"
    "postman-task2/internal/config"
    "postman-task2/internal/models"
    "postman-task2/internal/services"
)

type AuthHandler struct {
    db  *gorm.DB
    cfg config.Config
}

func NewAuthHandler(db *gorm.DB, cfg config.Config) *AuthHandler { return &AuthHandler{db: db, cfg: cfg} }

type registerReq struct {
    Name     string `json:"name" binding:"required"`
    Email    string `json:"email" binding:"required"`
    Password string `json:"password" binding:"required"`
    Role     string `json:"role"`
    Department *string `json:"department"`
    Hostel     *string `json:"hostel"`
}

func (h *AuthHandler) Register(c *gin.Context) {
    var req registerReq
    if err := c.ShouldBindJSON(&req); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
    role := strings.ToUpper(strings.TrimSpace(req.Role))
    if role == "" { role = string(models.RoleStudent) }
    if role != string(models.RoleStudent) && role != string(models.RoleFaculty) && role != string(models.RoleWarden) && role != string(models.RoleAdmin) {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid role"}); return
    }
    hash, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
    user := models.User{Name: req.Name, Email: req.Email, Password: string(hash), Role: models.Role(role), Department: req.Department, Hostel: req.Hostel}
    if err := h.db.Create(&user).Error; err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
    c.JSON(http.StatusCreated, gin.H{"id": user.ID})
}

type loginReq struct { Email string `json:"email"`; Password string `json:"password"` }

func (h *AuthHandler) Login(c *gin.Context) {
    var req loginReq
    if err := c.ShouldBindJSON(&req); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
    var user models.User
    if err := h.db.Where("email = ?", req.Email).First(&user).Error; err != nil { c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"}); return }
    if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)) != nil { c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"}); return }
    token, err := services.GenerateJWT(h.cfg, user)
    if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": "token error"}); return }
    c.JSON(http.StatusOK, gin.H{"token": token, "expiresIn": int((24 * time.Hour).Seconds())})
}



package handlers

import (
    "net/http"

    "github.com/gin-gonic/gin"
    "golang.org/x/crypto/bcrypt"
    "gorm.io/gorm"
    "postman-task2/internal/models"
)

type UserHandler struct { db *gorm.DB }
func NewUserHandler(db *gorm.DB) *UserHandler { return &UserHandler{db: db} }

type upsertUserReq struct {
    Name     string `json:"name" binding:"required"`
    Email    string `json:"email" binding:"required"`
    Password string `json:"password"`
    Role     string `json:"role" binding:"required"`
    Department *string `json:"department"`
    Hostel     *string `json:"hostel"`
}

func (h *UserHandler) CreateUser(c *gin.Context) {
    var req upsertUserReq
    if err := c.ShouldBindJSON(&req); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
    hash := ""
    if req.Password != "" { b, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost); hash = string(b) }
    user := models.User{Name: req.Name, Email: req.Email, Password: hash, Role: models.Role(req.Role), Department: req.Department, Hostel: req.Hostel}
    if err := h.db.Create(&user).Error; err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
    c.JSON(http.StatusCreated, user)
}

func (h *UserHandler) ListUsers(c *gin.Context) {
    var users []models.User
    h.db.Find(&users)
    c.JSON(http.StatusOK, users)
}

func (h *UserHandler) GetUser(c *gin.Context) {
    var user models.User
    if err := h.db.First(&user, c.Param("id")).Error; err != nil { c.JSON(http.StatusNotFound, gin.H{"error": "not found"}); return }
    c.JSON(http.StatusOK, user)
}

func (h *UserHandler) UpdateUser(c *gin.Context) {
    var user models.User
    if err := h.db.First(&user, c.Param("id")).Error; err != nil { c.JSON(http.StatusNotFound, gin.H{"error": "not found"}); return }
    var req upsertUserReq
    if err := c.ShouldBindJSON(&req); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
    user.Name = req.Name
    user.Email = req.Email
    user.Role = models.Role(req.Role)
    user.Department = req.Department
    user.Hostel = req.Hostel
    if req.Password != "" { b, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost); user.Password = string(b) }
    if err := h.db.Save(&user).Error; err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
    c.JSON(http.StatusOK, user)
}

func (h *UserHandler) DeleteUser(c *gin.Context) {
    if err := h.db.Delete(&models.User{}, c.Param("id")).Error; err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
    c.Status(http.StatusNoContent)
}



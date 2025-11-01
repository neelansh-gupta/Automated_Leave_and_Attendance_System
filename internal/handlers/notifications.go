package handlers

import (
    "net/http"

    "github.com/gin-gonic/gin"
    "gorm.io/gorm"
    "postman-task2/internal/models"
)

type NotificationHandler struct { db *gorm.DB }
func NewNotificationHandler(db *gorm.DB) *NotificationHandler { return &NotificationHandler{db: db} }

func (h *NotificationHandler) ListMyNotifications(c *gin.Context) {
    uid := c.GetUint("userId")
    var ns []models.Notification
    h.db.Where("user_id = ?", uid).Order("created_at desc").Find(&ns)
    c.JSON(http.StatusOK, ns)
}



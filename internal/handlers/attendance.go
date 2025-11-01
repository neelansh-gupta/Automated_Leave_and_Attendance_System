package handlers

import (
    "net/http"
    "time"

    "github.com/gin-gonic/gin"
    "gorm.io/gorm"
    "postman-task2/internal/models"
)

type AttendanceHandler struct { db *gorm.DB }
func NewAttendanceHandler(db *gorm.DB) *AttendanceHandler { return &AttendanceHandler{db: db} }

type recordReq struct {
    StudentID  uint   `json:"studentId" binding:"required"`
    CourseCode string `json:"courseCode" binding:"required"`
    Date       string `json:"date" binding:"required"`
    Present    bool   `json:"present"`
}

func (h *AttendanceHandler) RecordAttendance(c *gin.Context) {
    var req recordReq
    if err := c.ShouldBindJSON(&req); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
    d, err := time.Parse(time.RFC3339, req.Date)
    if err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": "invalid date"}); return }
    // Determine if absence is excused by approved leave
    excused := false
    if !req.Present {
        var cnt int64
        h.db.Model(&models.LeaveRequest{}).
            Where("student_id = ? AND status = ? AND from_date <= ? AND to_date >= ?", req.StudentID, models.LeaveApproved, d, d).
            Count(&cnt)
        excused = cnt > 0
    }
    rec := models.Attendance{
        StudentID:  req.StudentID,
        CourseCode: req.CourseCode,
        Date:       d,
        Present:    req.Present,
        MarkedBy:   c.GetUint("userId"),
        Excused:    excused,
    }
    if err := h.db.Create(&rec).Error; err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
    c.JSON(http.StatusCreated, rec)
}

func (h *AttendanceHandler) MySummary(c *gin.Context) {
    uid := c.GetUint("userId")
    type row struct { CourseCode string; Total int64; Present int64; Excused int64; EffectivePresent int64 }
    var results []row
    // Aggregate by course
    var courses []string
    h.db.Model(&models.Attendance{}).Where("student_id = ?", uid).Distinct().Pluck("course_code", &courses)
    for _, course := range courses {
        var total int64
        var present int64
        var excused int64
        h.db.Model(&models.Attendance{}).Where("student_id = ? AND course_code = ?", uid, course).Count(&total)
        h.db.Model(&models.Attendance{}).Where("student_id = ? AND course_code = ? AND present = 1", uid, course).Count(&present)
        h.db.Model(&models.Attendance{}).Where("student_id = ? AND course_code = ? AND present = 0 AND excused = 1", uid, course).Count(&excused)
        results = append(results, row{CourseCode: course, Total: total, Present: present, Excused: excused, EffectivePresent: present + excused})
    }
    c.JSON(http.StatusOK, results)
}



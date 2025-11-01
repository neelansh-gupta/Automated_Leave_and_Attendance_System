package handlers

import (
	"net/http"
	"sort"
	"strconv"

	"postman-task2/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AnalyticsHandler struct{ db *gorm.DB }

func NewAnalyticsHandler(db *gorm.DB) *AnalyticsHandler { return &AnalyticsHandler{db: db} }

func (h *AnalyticsHandler) TopAbsentees(c *gin.Context) {
	limit := 5
	if v := c.Query("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			limit = n
		}
	}
	// Count absences per student
	type rec struct {
		StudentID uint
		Missed    int64
	}
	var studentIDs []uint
	h.db.Model(&models.Attendance{}).Distinct().Pluck("student_id", &studentIDs)
	var rows []rec
	for _, sid := range studentIDs {
		var missed int64
		// Count only unexcused absences
		h.db.Model(&models.Attendance{}).Where("student_id = ? AND present = 0 AND excused = 0", sid).Count(&missed)
		rows = append(rows, rec{StudentID: sid, Missed: missed})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Missed > rows[j].Missed })
	if len(rows) > limit {
		rows = rows[:limit]
	}
	c.JSON(http.StatusOK, rows)
}

func (h *AnalyticsHandler) CourseAttendanceRates(c *gin.Context) {
	type row struct {
		CourseCode string
		Total      int64
		Present    int64
		Rate       float64
	}
	var courses []string
	h.db.Model(&models.Attendance{}).Distinct().Pluck("course_code", &courses)
	var out []row
	for _, course := range courses {
		var total, present int64
		h.db.Model(&models.Attendance{}).Where("course_code = ?", course).Count(&total)
		h.db.Model(&models.Attendance{}).Where("course_code = ? AND present = 1", course).Count(&present)
		rate := 0.0
		if total > 0 {
			rate = float64(present) / float64(total)
		}
		out = append(out, row{CourseCode: course, Total: total, Present: present, Rate: rate})
	}
	c.JSON(http.StatusOK, out)
}

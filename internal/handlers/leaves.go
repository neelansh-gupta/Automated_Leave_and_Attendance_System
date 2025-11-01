package handlers

import (
    "net/http"
    "time"

    "github.com/gin-gonic/gin"
    "gorm.io/gorm"
    "postman-task2/internal/models"
)

type LeaveHandler struct { db *gorm.DB }
func NewLeaveHandler(db *gorm.DB) *LeaveHandler { return &LeaveHandler{db: db} }

type createLeaveReq struct {
    Reason   string `json:"reason" binding:"required"`
    FromDate string `json:"fromDate" binding:"required"`
    ToDate   string `json:"toDate" binding:"required"`
    Category string `json:"category" binding:"required"` // DEPARTMENT or HOSTEL
}

func (h *LeaveHandler) CreateLeave(c *gin.Context) {
    var req createLeaveReq
    if err := c.ShouldBindJSON(&req); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
    uid := c.GetUint("userId")
    from, err1 := time.Parse(time.RFC3339, req.FromDate)
    to, err2 := time.Parse(time.RFC3339, req.ToDate)
    if err1 != nil || err2 != nil { c.JSON(http.StatusBadRequest, gin.H{"error": "invalid dates"}); return }
    if to.Before(from) { c.JSON(http.StatusBadRequest, gin.H{"error": "toDate must be on/after fromDate"}); return }
    cat := req.Category
    if cat != "DEPARTMENT" && cat != "HOSTEL" { c.JSON(http.StatusBadRequest, gin.H{"error": "category must be DEPARTMENT or HOSTEL"}); return }
    // Overlap rule: reject if any existing PENDING/APPROVED leave overlaps the requested range
    var count int64
    h.db.Model(&models.LeaveRequest{}).
        Where("student_id = ? AND status IN ? AND NOT (to_date < ? OR from_date > ?)", uid, []models.LeaveStatus{models.LeavePending, models.LeaveApproved}, from, to).
        Count(&count)
    if count > 0 { c.JSON(http.StatusBadRequest, gin.H{"error": "overlapping leave exists"}); return }
    lr := models.LeaveRequest{StudentID: uid, Reason: req.Reason, FromDate: from, ToDate: to, Category: cat, Status: models.LeavePending}
    if err := h.db.Create(&lr).Error; err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
    c.JSON(http.StatusCreated, lr)
}

func (h *LeaveHandler) ListMyLeaves(c *gin.Context) {
    uid := c.GetUint("userId")
    var leaves []models.LeaveRequest
    h.db.Where("student_id = ?", uid).Order("created_at desc").Find(&leaves)
    c.JSON(http.StatusOK, leaves)
}

type decisionReq struct { Remarks string `json:"remarks"` }

func (h *LeaveHandler) ApproveLeave(c *gin.Context) {
    h.updateStatus(c, models.LeaveApproved)
}

func (h *LeaveHandler) RejectLeave(c *gin.Context) {
    h.updateStatus(c, models.LeaveRejected)
}

func (h *LeaveHandler) updateStatus(c *gin.Context, status models.LeaveStatus) {
    var leave models.LeaveRequest
    if err := h.db.First(&leave, c.Param("id")).Error; err != nil { c.JSON(http.StatusNotFound, gin.H{"error": "not found"}); return }
    if leave.Status != models.LeavePending { c.JSON(http.StatusBadRequest, gin.H{"error": "already decided"}); return }
    var req decisionReq
    _ = c.ShouldBindJSON(&req)
    role := c.GetString("role")
    // Enforce category-based approver
    if leave.Category == "DEPARTMENT" && role != string(models.RoleFaculty) { c.JSON(http.StatusForbidden, gin.H{"error": "only FACULTY can approve department leaves"}); return }
    if leave.Category == "HOSTEL" && role != string(models.RoleWarden) { c.JSON(http.StatusForbidden, gin.H{"error": "only WARDEN can approve hostel leaves"}); return }
    var approver models.Role = models.Role(role)
    // Use a transaction: save leave, create any auto attendance marks, and notification atomically
    tx := h.db.Begin()
    defer func() {
        if r := recover(); r != nil {
            tx.Rollback()
            c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
        }
    }()

    leave.Status = status
    leave.Approver = &approver
    if req.Remarks != "" { leave.Remarks = &req.Remarks }
    if err := tx.Save(&leave).Error; err != nil {
        tx.Rollback()
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // If approved, auto-create excused attendance records for each date in the range
    if status == models.LeaveApproved {
        from := leave.FromDate.Truncate(24 * time.Hour)
        to := leave.ToDate.Truncate(24 * time.Hour)
        // iterate inclusive
        for d := from; !d.After(to); d = d.Add(24 * time.Hour) {
            // check if any attendance record exists for this student & date with empty course_code
            var cnt int64
            if err := tx.Model(&models.Attendance{}).
                Where("student_id = ? AND date = ? AND course_code = ?", leave.StudentID, d, "").
                Count(&cnt).Error; err != nil {
                tx.Rollback()
                c.JSON(http.StatusInternalServerError, gin.H{"error": "db error"})
                return
            }
            if cnt == 0 {
                rec := models.Attendance{
                    StudentID:  leave.StudentID,
                    CourseCode: "",
                    Date:       d,
                    Present:    false,
                    MarkedBy:   c.GetUint("userId"),
                    Excused:    true,
                }
                if err := tx.Create(&rec).Error; err != nil {
                    tx.Rollback()
                    c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create attendance"})
                    return
                }
            }
        }
    }

    // Create notification to student
    msg := "Your leave request #" + c.Param("id") + " is " + string(status)
    if err := tx.Create(&models.Notification{UserID: leave.StudentID, Message: msg, Read: false}).Error; err != nil {
        tx.Rollback()
        c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create notification"})
        return
    }

    if err := tx.Commit().Error; err != nil {
        tx.Rollback()
        c.JSON(http.StatusInternalServerError, gin.H{"error": "transaction failed"})
        return
    }

    c.JSON(http.StatusOK, leave)
}



package models

import "time"

type Role string

const (
    RoleAdmin   Role = "ADMIN"
    RoleFaculty Role = "FACULTY"
    RoleWarden  Role = "WARDEN"
    RoleStudent Role = "STUDENT"
)

type User struct {
    ID        uint      `gorm:"primaryKey" json:"id"`
    CreatedAt time.Time `json:"createdAt"`
    UpdatedAt time.Time `json:"updatedAt"`

    Name     string `json:"name"`
    Email    string `gorm:"uniqueIndex" json:"email"`
    Password string `json:"-"`
    Role     Role   `json:"role"`
    Department *string `json:"department,omitempty"`
    Hostel     *string `json:"hostel,omitempty"`
}

type LeaveStatus string

const (
    LeavePending  LeaveStatus = "PENDING"
    LeaveApproved LeaveStatus = "APPROVED"
    LeaveRejected LeaveStatus = "REJECTED"
)

type LeaveRequest struct {
    ID        uint        `gorm:"primaryKey" json:"id"`
    CreatedAt time.Time   `json:"createdAt"`
    UpdatedAt time.Time   `json:"updatedAt"`
    StudentID uint        `json:"studentId"`
    Reason    string      `json:"reason"`
    FromDate  time.Time   `json:"fromDate"`
    ToDate    time.Time   `json:"toDate"`
    Category  string      `json:"category"` // DEPARTMENT or HOSTEL
    Status    LeaveStatus `json:"status"`
    Approver  *Role       `json:"approver,omitempty"`
    Remarks   *string     `json:"remarks,omitempty"`
}

type Attendance struct {
    ID         uint      `gorm:"primaryKey" json:"id"`
    CreatedAt  time.Time `json:"createdAt"`
    UpdatedAt  time.Time `json:"updatedAt"`
    StudentID  uint      `json:"studentId"`
    CourseCode string    `json:"courseCode"`
    Date       time.Time `json:"date"`
    Present    bool      `json:"present"`
    MarkedBy   uint      `json:"markedBy"`
    Excused    bool      `json:"excused"` // true if absence is covered by approved leave
}

type Notification struct {
    ID        uint      `gorm:"primaryKey" json:"id"`
    CreatedAt time.Time `json:"createdAt"`
    UpdatedAt time.Time `json:"updatedAt"`
    UserID    uint      `json:"userId"`
    Message   string    `json:"message"`
    Read      bool      `json:"read"`
}



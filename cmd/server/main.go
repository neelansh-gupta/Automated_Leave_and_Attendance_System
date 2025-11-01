package main

import (
	"log"
	"net/http"

	"postman-task2/internal/config"
	"postman-task2/internal/database"
	"postman-task2/internal/handlers"
	"postman-task2/internal/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration and init DB
	cfg := config.Load()
	db, err := database.Init(cfg)
	if err != nil {
		log.Fatalf("failed to init database: %v", err)
	}

	r := gin.Default()
	// Do not trust any proxies by default (removes Gin proxy warning)
	if err := r.SetTrustedProxies(nil); err != nil {
		log.Fatalf("failed to set trusted proxies: %v", err)
	}

	// Health
	r.GET("/health", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })

	// Handlers
	authHandler := handlers.NewAuthHandler(db, cfg)
	userHandler := handlers.NewUserHandler(db)
	leaveHandler := handlers.NewLeaveHandler(db)
	attendanceHandler := handlers.NewAttendanceHandler(db)
	notificationHandler := handlers.NewNotificationHandler(db)
	analyticsHandler := handlers.NewAnalyticsHandler(db)

	// Public auth routes
	auth := r.Group("/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
	}

	// Protected routes
	api := r.Group("/api")
	api.Use(middleware.AuthRequired(cfg))
	{
		// Users (admin only)
		admin := api.Group("/users")
		admin.Use(middleware.Roles("ADMIN"))
		{
			admin.POST("", userHandler.CreateUser)
			admin.GET("", userHandler.ListUsers)
			admin.GET(":id", userHandler.GetUser)
			admin.PUT(":id", userHandler.UpdateUser)
			admin.DELETE(":id", userHandler.DeleteUser)
		}

		// Leaves
		leaves := api.Group("/leaves")
		{
			leaves.POST("", leaveHandler.CreateLeave)
			leaves.GET("", leaveHandler.ListMyLeaves)
			// Approvals
			approvals := leaves.Group(":id")
			approvals.Use(middleware.Roles("FACULTY", "WARDEN"))
			{
				approvals.POST("/approve", leaveHandler.ApproveLeave)
				approvals.POST("/reject", leaveHandler.RejectLeave)
			}
		}

		// Attendance
		attendance := api.Group("/attendance")
		{
			faculty := attendance.Group("")
			faculty.Use(middleware.Roles("FACULTY"))
			{
				faculty.POST("", attendanceHandler.RecordAttendance)
			}
			attendance.GET("/summary", attendanceHandler.MySummary)
		}

		// Notifications
		api.GET("/notifications", notificationHandler.ListMyNotifications)

		// Analytics (admin/faculty/warden)
		an := api.Group("/analytics")
		an.Use(middleware.Roles("ADMIN", "FACULTY", "WARDEN"))
		{
			an.GET("/absentees", analyticsHandler.TopAbsentees)
			an.GET("/attendance-rates", analyticsHandler.CourseAttendanceRates)
		}
	}

	if err := r.Run(cfg.ServerAddress); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}

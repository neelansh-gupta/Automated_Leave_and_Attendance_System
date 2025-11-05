package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"os"

	"postman-task2/internal/config"
	"postman-task2/internal/database"
	"postman-task2/internal/handlers"
	"postman-task2/internal/middleware"

	"github.com/gin-gonic/gin"
)

// printLog ensures immediate output visibility by writing to stderr and flushing
func printLog(msg string) {
	fmt.Fprintln(os.Stderr, msg)
	os.Stderr.Sync()
}

// checkPortAvailable checks if a port is available
func checkPortAvailable(addr string) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("port %s is already in use - stop the other process first", addr)
	}
	ln.Close()
	return nil
}

func main() {
	// Use unbuffered output for immediate visibility
	printLog("Starting server...")

	// Load configuration
	printLog("Loading configuration...")
	cfg := config.Load()
	printLog(fmt.Sprintf("Server address: %s", cfg.ServerAddress))

	// Check port availability FIRST (before doing expensive initialization)
	printLog(fmt.Sprintf("Checking if port %s is available...", cfg.ServerAddress))
	if err := checkPortAvailable(cfg.ServerAddress); err != nil {
		printLog(fmt.Sprintf("ERROR: %v", err))
		printLog(fmt.Sprintf("Tip: Run 'netstat -ano | findstr %s' to find what's using the port", cfg.ServerAddress))
		printLog("Then run 'taskkill /PID <PID> /F' to stop the process")
		log.Fatalf("port unavailable: %v", err)
	}
	printLog("Port is available ✓")

	printLog("Initializing database...")
	db, err := database.Init(cfg)
	if err != nil {
		printLog(fmt.Sprintf("ERROR: failed to init database: %v", err))
		log.Fatalf("failed to init database: %v", err)
	}
	printLog("Database initialized successfully")

	r := gin.Default()
	// Do not trust any proxies by default (removes Gin proxy warning)
	if err := r.SetTrustedProxies(nil); err != nil {
		printLog(fmt.Sprintf("ERROR: failed to set trusted proxies: %v", err))
		log.Fatalf("failed to set trusted proxies: %v", err)
	}
	printLog("Setting up routes...")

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

	printLog("Routes configured")

	// Create HTTP server
	srv := &http.Server{
		Addr:    cfg.ServerAddress,
		Handler: r,
	}

	// Log startup message
	startMsg := fmt.Sprintf("🚀 Server listening on %s", cfg.ServerAddress)
	printLog(startMsg)

	// Start server (blocking call)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		printLog(fmt.Sprintf("ERROR: server failed: %v", err))
		log.Fatalf("server failed: %v", err)
	}
}

package main

import (
	"os"

	"face-scan-system/api"
	"face-scan-system/handlers"
	"face-scan-system/storage"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/sirupsen/logrus"
)

func main() {
	// Initialize logger
	logger := logrus.New()
	logger.SetFormatter(&logrus.JSONFormatter{})
	logger.SetOutput(os.Stdout)
	logger.SetLevel(logrus.InfoLevel)

	// Load environment variables (using godotenv if needed)
	// err := godotenv.Load()
	// if err != nil {
	//   logger.Warn("Error loading .env.example file")
	// }

	// Initialize database
	dbConnectionString := "postgresql://postgres:123040069@localhost:5432/postgres"
	if connStr := os.Getenv("DB_CONNECTION_STRING"); connStr != "" {
		dbConnectionString = connStr
	}

	db, err := storage.NewDatabase(dbConnectionString)
	if err != nil {
		logger.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Initialize handlers
	faceHandler := handlers.NewFaceHandler(db.Queries, logger)

	// Initialize Echo
	e := echo.New()

	// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	// Routes
	e.POST("/api/v1/register", faceHandler.RegisterUser)
	e.POST("/api/v1/attendance", faceHandler.MarkAttendance)

	// Register generated API handlers
	api.RegisterHandlers(e, &ServerInterfaceWrapper{
		FaceHandler: faceHandler,
	})

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	logger.Infof("Starting server on port %s", port)
	if err := e.Start(":" + port); err != nil {
		logger.Fatalf("Failed to start server: %v", err)
	}
}

// ServerInterfaceWrapper untuk mengimplementasikan interface yang digenerate
type ServerInterfaceWrapper struct {
	FaceHandler *handlers.FaceHandler
}

func (w *ServerInterfaceWrapper) RegisterUser(ctx echo.Context) error {
	return w.FaceHandler.RegisterUser(ctx)
}

func (w *ServerInterfaceWrapper) MarkAttendance(ctx echo.Context) error {
	return w.FaceHandler.MarkAttendance(ctx)
}

package handlers

import (
	"face-scan-system/db/sqlc"
	"face-scan-system/utils"
	"github.com/jackc/pgx/v5/pgtype"
	"io"
	"mime/multipart"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/sirupsen/logrus"
)

type FaceHandler struct {
	queries *db.Queries
	logger  *logrus.Logger
}

func NewFaceHandler(q *db.Queries, l *logrus.Logger) *FaceHandler {
	return &FaceHandler{
		queries: q,
		logger:  l,
	}
}

// RegisterUser handler untuk registrasi pengguna
func (h *FaceHandler) RegisterUser(ctx echo.Context) error {
	h.logger.Info("Processing registration request")

	// Parse multipart form
	form, err := ctx.MultipartForm()
	if err != nil {
		h.logger.Errorf("Error parsing multipart form: %v", err)
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid form data"})
	}

	// Extract form values
	name := getFormValue(form, "name")
	email := getFormValue(form, "email")
	faceImage := getFirstFile(form, "face_image")

	if name == "" || email == "" || faceImage == nil {
		h.logger.Error("Missing required fields")
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "Name, email, and face image are required"})
	}

	// Process face image
	src, err := faceImage.Open()
	if err != nil {
		h.logger.Errorf("Error opening face image: %v", err)
		return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to process image"})
	}
	defer src.Close()

	// Read image data
	imageData, err := io.ReadAll(src)
	if err != nil {
		h.logger.Errorf("Error reading image data: %v", err)
		return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to read image"})
	}

	// Simpan ke database
	user, err := h.queries.CreateUser(ctx.Request().Context(), db.CreateUserParams{
		Name:          name,
		Email:         email,
		FaceEmbedding: imageData, // Simpan sebagai byte array
	})

	if err != nil {
		h.logger.Errorf("Error creating user: %v", err)
		return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to create user"})
	}

	h.logger.Infof("User registered successfully: %s", user.Email)
	return ctx.JSON(http.StatusCreated, user)
}

// MarkAttendance handler untuk absensi
func (h *FaceHandler) MarkAttendance(ctx echo.Context) error {
	h.logger.Info("Processing attendance request")

	// Parse multipart form
	form, err := ctx.MultipartForm()
	if err != nil {
		h.logger.Errorf("Error parsing multipart form: %v", err)
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid form data"})
	}

	// Extract form values
	location := getFormValue(form, "location")
	faceImage := getFirstFile(form, "face_image")

	if faceImage == nil {
		h.logger.Error("Face image is required")
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "Face image is required"})
	}

	// Process face image
	src, err := faceImage.Open()
	if err != nil {
		h.logger.Errorf("Error opening face image: %v", err)
		return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to process image"})
	}
	defer src.Close()

	// Read image data
	imageData, err := io.ReadAll(src)
	if err != nil {
		h.logger.Errorf("Error reading image data: %v", err)
		return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to read image"})
	}

	// Untuk implementasi sederhana, kita bandingkan dengan semua user
	// Di production, gunakan algoritma face recognition yang proper
	users, err := h.queries.ListUsers(ctx.Request().Context())
	if err != nil {
		h.logger.Errorf("Error listing users: %v", err)
		return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to search users"})
	}

	var recognizedUser *db.User
	highestSimilarity := 0.8 // Threshold minimum

	for _, user := range users {
		// Di implementasi real, gunakan library face recognition untuk membandingkan embedding
		similarity := h.compareFaceEmbeddings(imageData, user.FaceEmbedding)
		if similarity > highestSimilarity {
			highestSimilarity = similarity
			recognizedUser = &user
		}
	}

	if recognizedUser == nil {
		h.logger.Info("No matching face found")
		return ctx.JSON(http.StatusNotFound, map[string]string{"error": "Face not recognized"})
	}

	// Catat absensi
	attendance, err := h.queries.CreateAttendance(ctx.Request().Context(), db.CreateAttendanceParams{
		UserID:     utils.ConvertGoogleUUIDToPgtypeUUID(recognizedUser.ID),
		Location:   pgtype.Text{String: location, Valid: true},
		Confidence: utils.Float64ToPgFloat8(highestSimilarity),
	})

	if err != nil {
		h.logger.Errorf("Error creating attendance record: %v", err)
		return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to record attendance"})
	}

	h.logger.Infof("Attendance recorded for user: %s", recognizedUser.Email)
	return ctx.JSON(http.StatusOK, attendance)
}

// Helper functions
func (h *FaceHandler) compareFaceEmbeddings(embedding1, embedding2 []byte) float64 {
	// Implementasi sederhana - di production gunakan library face recognition
	// Untuk sekarang return nilai dummy
	return 0.95
}

func getFormValue(form *multipart.Form, field string) string {
	if values := form.Value[field]; len(values) > 0 {
		return values[0]
	}
	return ""
}

func getFirstFile(form *multipart.Form, field string) *multipart.FileHeader {
	if files := form.File[field]; len(files) > 0 {
		return files[0]
	}
	return nil
}

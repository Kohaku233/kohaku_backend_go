package handler

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/Kohaku233/kohaku_backend_go/config"
	"github.com/Kohaku233/kohaku_backend_go/internal/model"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type UploadHandler struct{}

func NewUploadHandler() *UploadHandler {
	return &UploadHandler{}
}

var allowedImageExts = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".gif":  true,
	".webp": true,
	".svg":  true,
}

func (h *UploadHandler) UploadImage(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Error(400, "no file uploaded"))
		return
	}

	maxSize := config.AppConfig.Upload.MaxSize * 1024 * 1024
	if file.Size > maxSize {
		c.JSON(http.StatusBadRequest, model.Error(400, fmt.Sprintf("file size exceeds %dMB limit", config.AppConfig.Upload.MaxSize)))
		return
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !allowedImageExts[ext] {
		c.JSON(http.StatusBadRequest, model.Error(400, "unsupported file type"))
		return
	}

	savePath := config.AppConfig.Upload.SavePath
	if err := os.MkdirAll(savePath, 0755); err != nil {
		c.JSON(http.StatusInternalServerError, model.Error(500, "failed to create upload directory"))
		return
	}

	filename := uuid.New().String() + ext
	fullPath := filepath.Join(savePath, filename)

	if err := c.SaveUploadedFile(file, fullPath); err != nil {
		c.JSON(http.StatusInternalServerError, model.Error(500, "failed to save file"))
		return
	}

	url := "/uploads/" + filename
	c.JSON(http.StatusOK, model.Success(gin.H{
		"url":      url,
		"filename": filename,
		"size":     file.Size,
	}))
}

package http

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/Kohaku233/kohaku_backend_go/internal/model"
	"github.com/Kohaku233/kohaku_backend_go/internal/service"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	posts   *service.PostService
	imports *service.ImportService
}

type postPayload struct {
	Title           string     `json:"title"`
	Slug            string     `json:"slug"`
	Excerpt         string     `json:"excerpt"`
	ContentMarkdown string     `json:"content_markdown"`
	CoverImage      string     `json:"cover_image"`
	Status          string     `json:"status"`
	Category        string     `json:"category"`
	Tags            []string   `json:"tags"`
	PublishedAt     *time.Time `json:"published_at"`
}

type importPayload struct {
	Dir           string `json:"dir"`
	DefaultStatus string `json:"default_status"`
}

func NewHandler(posts *service.PostService, imports *service.ImportService) *Handler {
	return &Handler{
		posts:   posts,
		imports: imports,
	}
}

func (h *Handler) Healthz(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *Handler) ListPublicPosts(c *gin.Context) {
	page, pageSize := parsePage(c)
	posts, total, err := h.posts.ListPosts(c.Request.Context(), service.PostQuery{
		Page:          page,
		PageSize:      pageSize,
		Tag:           c.Query("tag"),
		Category:      c.Query("category"),
		Keyword:       c.Query("keyword"),
		OnlyPublished: true,
	})
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": posts,
		"meta": paginationMeta(page, pageSize, total),
	})
}

func (h *Handler) GetPublicPost(c *gin.Context) {
	post, err := h.posts.GetPostBySlug(c.Request.Context(), c.Param("slug"), true, true)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": post})
}

func (h *Handler) ListCategories(c *gin.Context) {
	items, err := h.posts.ListCategories(c.Request.Context())
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *Handler) ListTags(c *gin.Context) {
	items, err := h.posts.ListTags(c.Request.Context())
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *Handler) ListAdminPosts(c *gin.Context) {
	page, pageSize := parsePage(c)
	posts, total, err := h.posts.ListPosts(c.Request.Context(), service.PostQuery{
		Page:     page,
		PageSize: pageSize,
		Status:   c.Query("status"),
		Tag:      c.Query("tag"),
		Category: c.Query("category"),
		Keyword:  c.Query("keyword"),
	})
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": posts,
		"meta": paginationMeta(page, pageSize, total),
	})
}

func (h *Handler) GetAdminPost(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	post, err := h.posts.GetPostByID(c.Request.Context(), id)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": post})
}

func (h *Handler) CreatePost(c *gin.Context) {
	var payload postPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid request body", "error": err.Error()})
		return
	}

	post, err := h.posts.CreatePost(c.Request.Context(), toPostInput(payload))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "post created", "data": post})
}

func (h *Handler) UpdatePost(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	var payload postPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid request body", "error": err.Error()})
		return
	}

	post, err := h.posts.UpdatePost(c.Request.Context(), id, toPostInput(payload))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "post updated", "data": post})
}

func (h *Handler) DeletePost(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	if err := h.posts.DeletePost(c.Request.Context(), id); err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "post deleted"})
}

func (h *Handler) ImportMarkdown(c *gin.Context) {
	var payload importPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid request body", "error": err.Error()})
		return
	}
	if payload.Dir == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "dir is required"})
		return
	}

	if payload.DefaultStatus == "" {
		payload.DefaultStatus = model.PostStatusPublished
	}

	result, err := h.imports.ImportDirectory(c.Request.Context(), payload.Dir, payload.DefaultStatus)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "markdown import completed", "data": result})
}

func toPostInput(payload postPayload) service.PostInput {
	return service.PostInput{
		Title:           payload.Title,
		Slug:            payload.Slug,
		Excerpt:         payload.Excerpt,
		ContentMarkdown: payload.ContentMarkdown,
		CoverImage:      payload.CoverImage,
		Status:          payload.Status,
		Category:        payload.Category,
		Tags:            payload.Tags,
		PublishedAt:     payload.PublishedAt,
	}
}

func parsePage(c *gin.Context) (int, int) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	return page, pageSize
}

func parseUintParam(c *gin.Context, key string) (uint, bool) {
	value, err := strconv.ParseUint(c.Param(key), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid id"})
		return 0, false
	}
	return uint(value), true
}

func paginationMeta(page int, pageSize int, total int64) gin.H {
	totalPages := 0
	if pageSize > 0 && total > 0 {
		totalPages = int((total + int64(pageSize) - 1) / int64(pageSize))
	}
	return gin.H{
		"page":        page,
		"page_size":   pageSize,
		"total":       total,
		"total_pages": totalPages,
	}
}

func respondError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrPostNotFound):
		c.JSON(http.StatusNotFound, gin.H{"message": "post not found"})
	case errors.Is(err, service.ErrInvalidInput):
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"message": "internal server error"})
	}
}

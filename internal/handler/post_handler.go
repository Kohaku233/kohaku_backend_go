package handler

import (
	"net/http"
	"strconv"

	"github.com/Kohaku233/kohaku_backend_go/internal/model"
	"github.com/Kohaku233/kohaku_backend_go/internal/service"
	"github.com/gin-gonic/gin"
)

type PostHandler struct {
	postService *service.PostService
}

func NewPostHandler() *PostHandler {
	return &PostHandler{postService: service.NewPostService()}
}

func (h *PostHandler) Create(c *gin.Context) {
	var req model.CreatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.Error(400, err.Error()))
		return
	}

	authorID := c.GetUint("user_id")
	post, err := h.postService.Create(authorID, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Error(400, err.Error()))
		return
	}

	c.JSON(http.StatusCreated, model.Success(post))
}

func (h *PostHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Error(400, "invalid post id"))
		return
	}

	post, err := h.postService.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, model.Error(404, "post not found"))
		return
	}

	c.JSON(http.StatusOK, model.Success(post))
}

func (h *PostHandler) GetBySlug(c *gin.Context) {
	slug := c.Param("slug")
	post, err := h.postService.GetBySlug(slug)
	if err != nil {
		c.JSON(http.StatusNotFound, model.Error(404, "post not found"))
		return
	}
	c.JSON(http.StatusOK, model.Success(post))
}

func (h *PostHandler) List(c *gin.Context) {
	var query model.PostQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, model.Error(400, err.Error()))
		return
	}

	posts, total, err := h.postService.List(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.Error(500, "failed to list posts"))
		return
	}

	c.JSON(http.StatusOK, model.Paginated(posts, total, query.Page, query.PageSize))
}

func (h *PostHandler) ListPublished(c *gin.Context) {
	var query model.PostQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, model.Error(400, err.Error()))
		return
	}
	query.Status = model.PostStatusPublished

	posts, total, err := h.postService.List(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.Error(500, "failed to list posts"))
		return
	}

	c.JSON(http.StatusOK, model.Paginated(posts, total, query.Page, query.PageSize))
}

func (h *PostHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Error(400, "invalid post id"))
		return
	}

	var req model.UpdatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.Error(400, err.Error()))
		return
	}

	post, err := h.postService.Update(uint(id), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Error(400, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.Success(post))
}

func (h *PostHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Error(400, "invalid post id"))
		return
	}

	if err := h.postService.Delete(uint(id)); err != nil {
		c.JSON(http.StatusBadRequest, model.Error(400, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessMessage("post deleted successfully"))
}

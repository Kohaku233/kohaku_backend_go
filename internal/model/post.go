package model

import (
	"time"

	"gorm.io/gorm"
)

type Post struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	Title       string         `json:"title" gorm:"size:200;not null"`
	Slug        string         `json:"slug" gorm:"uniqueIndex;size:200;not null"`
	Content     string         `json:"content" gorm:"type:text"`
	Summary     string         `json:"summary" gorm:"size:500"`
	CoverImage  string         `json:"cover_image" gorm:"size:255"`
	Status      string         `json:"status" gorm:"size:20;default:draft;index"`
	AuthorID    uint           `json:"author_id" gorm:"index"`
	Author      User           `json:"author" gorm:"foreignKey:AuthorID"`
	CategoryID  *uint          `json:"category_id" gorm:"index"`
	Category    *Category      `json:"category,omitempty" gorm:"foreignKey:CategoryID"`
	Tags        []Tag          `json:"tags" gorm:"many2many:post_tags;"`
	PublishedAt *time.Time     `json:"published_at"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

const (
	PostStatusDraft     = "draft"
	PostStatusPublished = "published"
	PostStatusArchived  = "archived"
)

type CreatePostRequest struct {
	Title      string `json:"title" binding:"required,max=200"`
	Slug       string `json:"slug" binding:"required,max=200"`
	Content    string `json:"content"`
	Summary    string `json:"summary" binding:"max=500"`
	CoverImage string `json:"cover_image"`
	Status     string `json:"status" binding:"omitempty,oneof=draft published archived"`
	CategoryID *uint  `json:"category_id"`
	TagIDs     []uint `json:"tag_ids"`
}

type UpdatePostRequest struct {
	Title      *string `json:"title" binding:"omitempty,max=200"`
	Slug       *string `json:"slug" binding:"omitempty,max=200"`
	Content    *string `json:"content"`
	Summary    *string `json:"summary" binding:"omitempty,max=500"`
	CoverImage *string `json:"cover_image"`
	Status     *string `json:"status" binding:"omitempty,oneof=draft published archived"`
	CategoryID *uint   `json:"category_id"`
	TagIDs     []uint  `json:"tag_ids"`
}

type PostQuery struct {
	Page       int    `form:"page,default=1"`
	PageSize   int    `form:"page_size,default=10"`
	Status     string `form:"status"`
	CategoryID uint   `form:"category_id"`
	TagID      uint   `form:"tag_id"`
	Keyword    string `form:"keyword"`
	AuthorID   uint   `form:"author_id"`
}

package model

import "time"

const (
	PostStatusDraft     = "draft"
	PostStatusPublished = "published"
)

type Post struct {
	ID              uint       `json:"id" gorm:"primaryKey"`
	Title           string     `json:"title" gorm:"size:255;not null"`
	Slug            string     `json:"slug" gorm:"size:255;not null;uniqueIndex"`
	Excerpt         string     `json:"excerpt" gorm:"type:text"`
	ContentMarkdown string     `json:"content_markdown" gorm:"type:text;not null"`
	ContentHTML     string     `json:"content_html" gorm:"type:text;not null"`
	CoverImage      string     `json:"cover_image" gorm:"size:512"`
	Status          string     `json:"status" gorm:"size:32;not null;default:'draft';index"`
	Views           uint       `json:"views" gorm:"not null;default:0"`
	SourcePath      string     `json:"source_path" gorm:"size:512"`
	CategoryID      *uint      `json:"-" gorm:"index"`
	Category        *Category  `json:"category,omitempty"`
	Tags            []Tag      `json:"tags,omitempty" gorm:"many2many:post_tags;constraint:OnDelete:CASCADE;"`
	PublishedAt     *time.Time `json:"published_at,omitempty" gorm:"index"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type Category struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Name        string    `json:"name" gorm:"size:128;not null;uniqueIndex"`
	Slug        string    `json:"slug" gorm:"size:128;not null;uniqueIndex"`
	Description string    `json:"description" gorm:"type:text"`
	Posts       []Post    `json:"-" gorm:"constraint:OnDelete:SET NULL;"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Tag struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name" gorm:"size:64;not null;uniqueIndex"`
	Slug      string    `json:"slug" gorm:"size:64;not null;uniqueIndex"`
	Posts     []Post    `json:"-" gorm:"many2many:post_tags;"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

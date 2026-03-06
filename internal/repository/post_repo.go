package repository

import (
	"github.com/Kohaku233/kohaku_backend_go/internal/database"
	"github.com/Kohaku233/kohaku_backend_go/internal/model"
	"gorm.io/gorm"
)

type PostRepository struct{}

func NewPostRepository() *PostRepository {
	return &PostRepository{}
}

func (r *PostRepository) Create(post *model.Post) error {
	return database.DB.Create(post).Error
}

func (r *PostRepository) FindByID(id uint) (*model.Post, error) {
	var post model.Post
	err := database.DB.Preload("Author").Preload("Category").Preload("Tags").First(&post, id).Error
	return &post, err
}

func (r *PostRepository) FindBySlug(slug string) (*model.Post, error) {
	var post model.Post
	err := database.DB.Preload("Author").Preload("Category").Preload("Tags").
		Where("slug = ?", slug).First(&post).Error
	return &post, err
}

func (r *PostRepository) List(query model.PostQuery) ([]model.Post, int64, error) {
	var posts []model.Post
	var total int64

	db := database.DB.Model(&model.Post{})

	if query.Status != "" {
		db = db.Where("status = ?", query.Status)
	}
	if query.CategoryID > 0 {
		db = db.Where("category_id = ?", query.CategoryID)
	}
	if query.AuthorID > 0 {
		db = db.Where("author_id = ?", query.AuthorID)
	}
	if query.Keyword != "" {
		keyword := "%" + query.Keyword + "%"
		db = db.Where("title LIKE ? OR content LIKE ?", keyword, keyword)
	}
	if query.TagID > 0 {
		db = db.Where("id IN (SELECT post_id FROM post_tags WHERE tag_id = ?)", query.TagID)
	}

	db.Count(&total)

	offset := (query.Page - 1) * query.PageSize
	err := db.Preload("Author").Preload("Category").Preload("Tags").
		Order("created_at DESC").
		Offset(offset).Limit(query.PageSize).
		Find(&posts).Error

	return posts, total, err
}

func (r *PostRepository) Update(post *model.Post) error {
	return database.DB.Save(post).Error
}

func (r *PostRepository) Delete(id uint) error {
	return database.DB.Delete(&model.Post{}, id).Error
}

func (r *PostRepository) ReplaceTags(post *model.Post, tags []model.Tag) error {
	return database.DB.Model(post).Association("Tags").Replace(tags)
}

func (r *PostRepository) Transaction(fn func(tx *gorm.DB) error) error {
	return database.DB.Transaction(fn)
}

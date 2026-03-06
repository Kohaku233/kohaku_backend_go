package repository

import (
	"github.com/Kohaku233/kohaku_backend_go/internal/database"
	"github.com/Kohaku233/kohaku_backend_go/internal/model"
)

type CategoryRepository struct{}

func NewCategoryRepository() *CategoryRepository {
	return &CategoryRepository{}
}

func (r *CategoryRepository) Create(category *model.Category) error {
	return database.DB.Create(category).Error
}

func (r *CategoryRepository) FindByID(id uint) (*model.Category, error) {
	var category model.Category
	err := database.DB.Preload("Children").First(&category, id).Error
	return &category, err
}

func (r *CategoryRepository) FindBySlug(slug string) (*model.Category, error) {
	var category model.Category
	err := database.DB.Where("slug = ?", slug).First(&category).Error
	return &category, err
}

func (r *CategoryRepository) List() ([]model.Category, error) {
	var categories []model.Category
	err := database.DB.Preload("Children").Where("parent_id IS NULL").
		Order("sort_order ASC, id ASC").Find(&categories).Error
	return categories, err
}

func (r *CategoryRepository) ListAll() ([]model.Category, error) {
	var categories []model.Category
	err := database.DB.Order("sort_order ASC, id ASC").Find(&categories).Error
	return categories, err
}

func (r *CategoryRepository) Update(category *model.Category) error {
	return database.DB.Save(category).Error
}

func (r *CategoryRepository) Delete(id uint) error {
	return database.DB.Delete(&model.Category{}, id).Error
}

func (r *CategoryRepository) CountPosts(id uint) (int64, error) {
	var count int64
	err := database.DB.Model(&model.Post{}).Where("category_id = ?", id).Count(&count).Error
	return count, err
}

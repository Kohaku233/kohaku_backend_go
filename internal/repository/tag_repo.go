package repository

import (
	"github.com/Kohaku233/kohaku_backend_go/internal/database"
	"github.com/Kohaku233/kohaku_backend_go/internal/model"
)

type TagRepository struct{}

func NewTagRepository() *TagRepository {
	return &TagRepository{}
}

func (r *TagRepository) Create(tag *model.Tag) error {
	return database.DB.Create(tag).Error
}

func (r *TagRepository) FindByID(id uint) (*model.Tag, error) {
	var tag model.Tag
	err := database.DB.First(&tag, id).Error
	return &tag, err
}

func (r *TagRepository) FindByIDs(ids []uint) ([]model.Tag, error) {
	var tags []model.Tag
	err := database.DB.Where("id IN ?", ids).Find(&tags).Error
	return tags, err
}

func (r *TagRepository) FindBySlug(slug string) (*model.Tag, error) {
	var tag model.Tag
	err := database.DB.Where("slug = ?", slug).First(&tag).Error
	return &tag, err
}

func (r *TagRepository) List() ([]model.Tag, error) {
	var tags []model.Tag
	err := database.DB.Order("name ASC").Find(&tags).Error
	return tags, err
}

func (r *TagRepository) Update(tag *model.Tag) error {
	return database.DB.Save(tag).Error
}

func (r *TagRepository) Delete(id uint) error {
	return database.DB.Delete(&model.Tag{}, id).Error
}

package service

import (
	"errors"

	"github.com/Kohaku233/kohaku_backend_go/internal/model"
	"github.com/Kohaku233/kohaku_backend_go/internal/repository"
	"gorm.io/gorm"
)

type CategoryService struct {
	categoryRepo *repository.CategoryRepository
}

func NewCategoryService() *CategoryService {
	return &CategoryService{categoryRepo: repository.NewCategoryRepository()}
}

func (s *CategoryService) Create(req model.CreateCategoryRequest) (*model.Category, error) {
	if _, err := s.categoryRepo.FindBySlug(req.Slug); err == nil {
		return nil, errors.New("category slug already exists")
	}

	category := &model.Category{
		Name:        req.Name,
		Slug:        req.Slug,
		Description: req.Description,
		ParentID:    req.ParentID,
		SortOrder:   req.SortOrder,
	}

	if err := s.categoryRepo.Create(category); err != nil {
		return nil, err
	}
	return category, nil
}

func (s *CategoryService) GetByID(id uint) (*model.Category, error) {
	return s.categoryRepo.FindByID(id)
}

func (s *CategoryService) List() ([]model.Category, error) {
	return s.categoryRepo.List()
}

func (s *CategoryService) ListAll() ([]model.Category, error) {
	return s.categoryRepo.ListAll()
}

func (s *CategoryService) Update(id uint, req model.UpdateCategoryRequest) (*model.Category, error) {
	category, err := s.categoryRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("category not found")
		}
		return nil, err
	}

	if req.Name != nil {
		category.Name = *req.Name
	}
	if req.Slug != nil {
		existing, err := s.categoryRepo.FindBySlug(*req.Slug)
		if err == nil && existing.ID != id {
			return nil, errors.New("category slug already exists")
		}
		category.Slug = *req.Slug
	}
	if req.Description != nil {
		category.Description = *req.Description
	}
	if req.ParentID != nil {
		category.ParentID = req.ParentID
	}
	if req.SortOrder != nil {
		category.SortOrder = *req.SortOrder
	}

	if err := s.categoryRepo.Update(category); err != nil {
		return nil, err
	}
	return category, nil
}

func (s *CategoryService) Delete(id uint) error {
	count, err := s.categoryRepo.CountPosts(id)
	if err != nil {
		return err
	}
	if count > 0 {
		return errors.New("cannot delete category with existing posts")
	}
	return s.categoryRepo.Delete(id)
}

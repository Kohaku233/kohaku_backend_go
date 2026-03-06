package service

import (
	"errors"

	"github.com/Kohaku233/kohaku_backend_go/internal/model"
	"github.com/Kohaku233/kohaku_backend_go/internal/repository"
	"gorm.io/gorm"
)

type TagService struct {
	tagRepo *repository.TagRepository
}

func NewTagService() *TagService {
	return &TagService{tagRepo: repository.NewTagRepository()}
}

func (s *TagService) Create(req model.CreateTagRequest) (*model.Tag, error) {
	if _, err := s.tagRepo.FindBySlug(req.Slug); err == nil {
		return nil, errors.New("tag slug already exists")
	}

	tag := &model.Tag{
		Name: req.Name,
		Slug: req.Slug,
	}

	if err := s.tagRepo.Create(tag); err != nil {
		return nil, err
	}
	return tag, nil
}

func (s *TagService) GetByID(id uint) (*model.Tag, error) {
	return s.tagRepo.FindByID(id)
}

func (s *TagService) List() ([]model.Tag, error) {
	return s.tagRepo.List()
}

func (s *TagService) Update(id uint, req model.UpdateTagRequest) (*model.Tag, error) {
	tag, err := s.tagRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("tag not found")
		}
		return nil, err
	}

	if req.Name != nil {
		tag.Name = *req.Name
	}
	if req.Slug != nil {
		existing, err := s.tagRepo.FindBySlug(*req.Slug)
		if err == nil && existing.ID != id {
			return nil, errors.New("tag slug already exists")
		}
		tag.Slug = *req.Slug
	}

	if err := s.tagRepo.Update(tag); err != nil {
		return nil, err
	}
	return tag, nil
}

func (s *TagService) Delete(id uint) error {
	return s.tagRepo.Delete(id)
}

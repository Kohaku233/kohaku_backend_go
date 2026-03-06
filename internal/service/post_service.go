package service

import (
	"errors"
	"time"

	"github.com/Kohaku233/kohaku_backend_go/internal/model"
	"github.com/Kohaku233/kohaku_backend_go/internal/repository"
	"gorm.io/gorm"
)

type PostService struct {
	postRepo *repository.PostRepository
	tagRepo  *repository.TagRepository
}

func NewPostService() *PostService {
	return &PostService{
		postRepo: repository.NewPostRepository(),
		tagRepo:  repository.NewTagRepository(),
	}
}

func (s *PostService) Create(authorID uint, req model.CreatePostRequest) (*model.Post, error) {
	if _, err := s.postRepo.FindBySlug(req.Slug); err == nil {
		return nil, errors.New("slug already exists")
	}

	post := &model.Post{
		Title:      req.Title,
		Slug:       req.Slug,
		Content:    req.Content,
		Summary:    req.Summary,
		CoverImage: req.CoverImage,
		Status:     req.Status,
		AuthorID:   authorID,
		CategoryID: req.CategoryID,
	}
	if post.Status == "" {
		post.Status = model.PostStatusDraft
	}
	if post.Status == model.PostStatusPublished {
		now := time.Now()
		post.PublishedAt = &now
	}

	if err := s.postRepo.Create(post); err != nil {
		return nil, err
	}

	if len(req.TagIDs) > 0 {
		tags, err := s.tagRepo.FindByIDs(req.TagIDs)
		if err != nil {
			return nil, err
		}
		if err := s.postRepo.ReplaceTags(post, tags); err != nil {
			return nil, err
		}
	}

	return s.postRepo.FindByID(post.ID)
}

func (s *PostService) GetByID(id uint) (*model.Post, error) {
	return s.postRepo.FindByID(id)
}

func (s *PostService) GetBySlug(slug string) (*model.Post, error) {
	return s.postRepo.FindBySlug(slug)
}

func (s *PostService) List(query model.PostQuery) ([]model.Post, int64, error) {
	if query.Page < 1 {
		query.Page = 1
	}
	if query.PageSize < 1 || query.PageSize > 100 {
		query.PageSize = 10
	}
	return s.postRepo.List(query)
}

func (s *PostService) Update(id uint, req model.UpdatePostRequest) (*model.Post, error) {
	post, err := s.postRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("post not found")
		}
		return nil, err
	}

	if req.Title != nil {
		post.Title = *req.Title
	}
	if req.Slug != nil {
		existing, err := s.postRepo.FindBySlug(*req.Slug)
		if err == nil && existing.ID != id {
			return nil, errors.New("slug already exists")
		}
		post.Slug = *req.Slug
	}
	if req.Content != nil {
		post.Content = *req.Content
	}
	if req.Summary != nil {
		post.Summary = *req.Summary
	}
	if req.CoverImage != nil {
		post.CoverImage = *req.CoverImage
	}
	if req.Status != nil {
		if *req.Status == model.PostStatusPublished && post.PublishedAt == nil {
			now := time.Now()
			post.PublishedAt = &now
		}
		post.Status = *req.Status
	}
	if req.CategoryID != nil {
		post.CategoryID = req.CategoryID
	}

	if err := s.postRepo.Update(post); err != nil {
		return nil, err
	}

	if req.TagIDs != nil {
		tags, err := s.tagRepo.FindByIDs(req.TagIDs)
		if err != nil {
			return nil, err
		}
		if err := s.postRepo.ReplaceTags(post, tags); err != nil {
			return nil, err
		}
	}

	return s.postRepo.FindByID(id)
}

func (s *PostService) Delete(id uint) error {
	if _, err := s.postRepo.FindByID(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("post not found")
		}
		return err
	}
	return s.postRepo.Delete(id)
}

package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Kohaku233/kohaku_backend_go/internal/content"
	"github.com/Kohaku233/kohaku_backend_go/internal/model"
	slugify "github.com/gosimple/slug"
	"gorm.io/gorm"
)

var (
	ErrPostNotFound = errors.New("post not found")
	ErrInvalidInput = errors.New("invalid input")
)

type PostInput struct {
	Title           string
	Slug            string
	Excerpt         string
	ContentMarkdown string
	CoverImage      string
	Status          string
	Category        string
	Tags            []string
	PublishedAt     *time.Time
	SourcePath      string
}

type PostQuery struct {
	Page          int
	PageSize      int
	Status        string
	Tag           string
	Category      string
	Keyword       string
	OnlyPublished bool
}

type PostService struct {
	db *gorm.DB
}

func NewPostService(db *gorm.DB) *PostService {
	return &PostService{db: db}
}

func (s *PostService) CreatePost(ctx context.Context, input PostInput) (*model.Post, error) {
	normalized, err := s.normalizeInput(input)
	if err != nil {
		return nil, err
	}

	post := &model.Post{
		Title:           normalized.Title,
		Slug:            normalized.Slug,
		Excerpt:         normalized.Excerpt,
		ContentMarkdown: normalized.ContentMarkdown,
		ContentHTML:     normalized.ContentHTML,
		CoverImage:      normalized.CoverImage,
		Status:          normalized.Status,
		PublishedAt:     normalized.PublishedAt,
		SourcePath:      normalized.SourcePath,
	}

	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		category, err := getOrCreateCategory(tx, normalized.Category)
		if err != nil {
			return err
		}
		tags, err := getOrCreateTags(tx, normalized.Tags)
		if err != nil {
			return err
		}

		if category != nil {
			post.CategoryID = &category.ID
		}
		if err := tx.Create(post).Error; err != nil {
			return fmt.Errorf("create post: %w", err)
		}
		if err := tx.Model(post).Association("Tags").Replace(tags); err != nil {
			return fmt.Errorf("replace tags: %w", err)
		}
		return nil
	}); err != nil {
		return nil, err
	}

	return s.GetPostByID(ctx, post.ID)
}

func (s *PostService) UpsertPostBySlug(ctx context.Context, input PostInput) (*model.Post, bool, error) {
	normalized, err := s.normalizeInput(input)
	if err != nil {
		return nil, false, err
	}

	var existing model.Post
	result := s.db.WithContext(ctx).Where("slug = ?", normalized.Slug).Limit(1).Find(&existing)
	switch {
	case result.Error != nil:
		return nil, false, fmt.Errorf("lookup post by slug: %w", result.Error)
	case result.RowsAffected > 0:
		post, updateErr := s.UpdatePost(ctx, existing.ID, input)
		return post, false, updateErr
	default:
		post, createErr := s.CreatePost(ctx, input)
		return post, true, createErr
	}
}

func (s *PostService) UpdatePost(ctx context.Context, id uint, input PostInput) (*model.Post, error) {
	normalized, err := s.normalizeInput(input)
	if err != nil {
		return nil, err
	}

	var post model.Post
	if err := s.db.WithContext(ctx).Preload("Tags").First(&post, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPostNotFound
		}
		return nil, fmt.Errorf("find post: %w", err)
	}

	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		category, err := getOrCreateCategory(tx, normalized.Category)
		if err != nil {
			return err
		}
		tags, err := getOrCreateTags(tx, normalized.Tags)
		if err != nil {
			return err
		}

		post.Title = normalized.Title
		post.Slug = normalized.Slug
		post.Excerpt = normalized.Excerpt
		post.ContentMarkdown = normalized.ContentMarkdown
		post.ContentHTML = normalized.ContentHTML
		post.CoverImage = normalized.CoverImage
		post.Status = normalized.Status
		post.PublishedAt = normalized.PublishedAt
		post.SourcePath = normalized.SourcePath
		post.CategoryID = nil
		if category != nil {
			post.CategoryID = &category.ID
		}

		if err := tx.Save(&post).Error; err != nil {
			return fmt.Errorf("update post: %w", err)
		}
		if err := tx.Model(&post).Association("Tags").Replace(tags); err != nil {
			return fmt.Errorf("replace tags: %w", err)
		}
		return nil
	}); err != nil {
		return nil, err
	}

	return s.GetPostByID(ctx, post.ID)
}

func (s *PostService) DeletePost(ctx context.Context, id uint) error {
	result := s.db.WithContext(ctx).Delete(&model.Post{}, id)
	if result.Error != nil {
		return fmt.Errorf("delete post: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrPostNotFound
	}
	return nil
}

func (s *PostService) GetPostByID(ctx context.Context, id uint) (*model.Post, error) {
	var post model.Post
	if err := s.basePostQuery(ctx).First(&post, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPostNotFound
		}
		return nil, fmt.Errorf("get post by id: %w", err)
	}
	return &post, nil
}

func (s *PostService) GetPostBySlug(ctx context.Context, slug string, onlyPublished bool, incrementViews bool) (*model.Post, error) {
	query := s.basePostQuery(ctx).Where("posts.slug = ?", strings.TrimSpace(slug))
	if onlyPublished {
		query = query.Where("posts.status = ?", model.PostStatusPublished)
	}

	var post model.Post
	if err := query.First(&post).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPostNotFound
		}
		return nil, fmt.Errorf("get post by slug: %w", err)
	}

	if incrementViews {
		if err := s.db.WithContext(ctx).
			Model(&model.Post{}).
			Where("id = ?", post.ID).
			UpdateColumn("views", gorm.Expr("views + 1")).Error; err != nil {
			return nil, fmt.Errorf("increment post views: %w", err)
		}
		post.Views++
	}

	return &post, nil
}

func (s *PostService) ListPosts(ctx context.Context, query PostQuery) ([]model.Post, int64, error) {
	page := query.Page
	if page <= 0 {
		page = 1
	}
	pageSize := query.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}

	dbQuery := s.db.WithContext(ctx).Model(&model.Post{})

	if query.OnlyPublished {
		dbQuery = dbQuery.Where("posts.status = ?", model.PostStatusPublished)
	} else if query.Status != "" {
		dbQuery = dbQuery.Where("posts.status = ?", normalizeStatus(query.Status))
	}

	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		dbQuery = dbQuery.Where("posts.title LIKE ? OR posts.excerpt LIKE ? OR posts.content_markdown LIKE ?", like, like, like)
	}

	if category := strings.TrimSpace(query.Category); category != "" {
		dbQuery = dbQuery.Joins("LEFT JOIN categories ON categories.id = posts.category_id").
			Where("categories.slug = ? OR categories.name = ?", slugify.Make(category), category)
	}

	if tag := strings.TrimSpace(query.Tag); tag != "" {
		dbQuery = dbQuery.
			Joins("JOIN post_tags ON post_tags.post_id = posts.id").
			Joins("JOIN tags ON tags.id = post_tags.tag_id").
			Where("tags.slug = ? OR tags.name = ?", slugify.Make(tag), tag)
	}

	var total int64
	if err := dbQuery.Session(&gorm.Session{}).Distinct("posts.id").Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count posts: %w", err)
	}

	var ids []uint
	if err := dbQuery.
		Select("posts.id").
		Distinct().
		Order("COALESCE(posts.published_at, posts.created_at) DESC").
		Limit(pageSize).
		Offset((page-1)*pageSize).
		Pluck("posts.id", &ids).Error; err != nil {
		return nil, 0, fmt.Errorf("list posts: %w", err)
	}

	if len(ids) == 0 {
		return []model.Post{}, total, nil
	}

	posts := make([]model.Post, 0, len(ids))
	if err := s.basePostQuery(ctx).
		Where("posts.id IN ?", ids).
		Find(&posts).Error; err != nil {
		return nil, 0, fmt.Errorf("load posts: %w", err)
	}

	postMap := make(map[uint]model.Post, len(posts))
	for _, post := range posts {
		postMap[post.ID] = post
	}

	orderedPosts := make([]model.Post, 0, len(ids))
	for _, id := range ids {
		if post, ok := postMap[id]; ok {
			orderedPosts = append(orderedPosts, post)
		}
	}

	return orderedPosts, total, nil
}

func (s *PostService) ListCategories(ctx context.Context) ([]model.Category, error) {
	items := make([]model.Category, 0)
	if err := s.db.WithContext(ctx).Order("name ASC").Find(&items).Error; err != nil {
		return nil, fmt.Errorf("list categories: %w", err)
	}
	return items, nil
}

func (s *PostService) ListTags(ctx context.Context) ([]model.Tag, error) {
	items := make([]model.Tag, 0)
	if err := s.db.WithContext(ctx).Order("name ASC").Find(&items).Error; err != nil {
		return nil, fmt.Errorf("list tags: %w", err)
	}
	return items, nil
}

func (s *PostService) basePostQuery(ctx context.Context) *gorm.DB {
	return s.db.WithContext(ctx).Model(&model.Post{}).Preload("Category").Preload("Tags")
}

type normalizedPostInput struct {
	Title           string
	Slug            string
	Excerpt         string
	ContentMarkdown string
	ContentHTML     string
	CoverImage      string
	Status          string
	Category        string
	Tags            []string
	PublishedAt     *time.Time
	SourcePath      string
}

func (s *PostService) normalizeInput(input PostInput) (normalizedPostInput, error) {
	title := strings.TrimSpace(input.Title)
	if title == "" {
		return normalizedPostInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	contentMarkdown := strings.TrimSpace(input.ContentMarkdown)
	if contentMarkdown == "" {
		return normalizedPostInput{}, fmt.Errorf("%w: content_markdown is required", ErrInvalidInput)
	}

	postSlug := strings.TrimSpace(input.Slug)
	if postSlug == "" {
		postSlug = slugify.Make(title)
	}
	if postSlug == "" {
		return normalizedPostInput{}, fmt.Errorf("%w: slug could not be generated", ErrInvalidInput)
	}

	contentHTML, err := content.RenderMarkdown(contentMarkdown)
	if err != nil {
		return normalizedPostInput{}, err
	}

	status := normalizeStatus(input.Status)
	publishedAt := input.PublishedAt
	if status == model.PostStatusPublished && publishedAt == nil {
		now := time.Now()
		publishedAt = &now
	}

	excerpt := strings.TrimSpace(input.Excerpt)
	if excerpt == "" {
		excerpt = content.GenerateExcerpt(contentMarkdown, 160)
	}

	return normalizedPostInput{
		Title:           title,
		Slug:            postSlug,
		Excerpt:         excerpt,
		ContentMarkdown: contentMarkdown,
		ContentHTML:     contentHTML,
		CoverImage:      strings.TrimSpace(input.CoverImage),
		Status:          status,
		Category:        strings.TrimSpace(input.Category),
		Tags:            uniqueStrings(input.Tags),
		PublishedAt:     publishedAt,
		SourcePath:      strings.TrimSpace(input.SourcePath),
	}, nil
}

func getOrCreateCategory(tx *gorm.DB, name string) (*model.Category, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, nil
	}

	category := &model.Category{
		Name: name,
		Slug: slugify.Make(name),
	}
	if err := tx.Where("slug = ?", category.Slug).FirstOrCreate(category).Error; err != nil {
		return nil, fmt.Errorf("get or create category: %w", err)
	}
	return category, nil
}

func getOrCreateTags(tx *gorm.DB, names []string) ([]model.Tag, error) {
	tags := make([]model.Tag, 0, len(names))
	for _, name := range uniqueStrings(names) {
		tag := model.Tag{
			Name: name,
			Slug: slugify.Make(name),
		}
		if err := tx.Where("slug = ?", tag.Slug).FirstOrCreate(&tag).Error; err != nil {
			return nil, fmt.Errorf("get or create tag %q: %w", name, err)
		}
		tags = append(tags, tag)
	}
	return tags, nil
}

func normalizeStatus(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case model.PostStatusPublished:
		return model.PostStatusPublished
	default:
		return model.PostStatusDraft
	}
}

func uniqueStrings(input []string) []string {
	seen := map[string]struct{}{}
	result := make([]string, 0, len(input))
	for _, item := range input {
		trimmed := strings.TrimSpace(item)
		if trimmed == "" {
			continue
		}
		key := strings.ToLower(trimmed)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, trimmed)
	}
	return result
}

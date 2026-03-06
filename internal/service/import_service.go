package service

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/Kohaku233/kohaku_backend_go/internal/content"
	"github.com/Kohaku233/kohaku_backend_go/internal/model"
)

type ImportService struct {
	posts *PostService
}

type ImportedFile struct {
	Path   string `json:"path"`
	Slug   string `json:"slug"`
	Action string `json:"action"`
}

type ImportResult struct {
	Imported int            `json:"imported"`
	Created  int            `json:"created"`
	Updated  int            `json:"updated"`
	Skipped  int            `json:"skipped"`
	Files    []ImportedFile `json:"files"`
}

func NewImportService(posts *PostService) *ImportService {
	return &ImportService{posts: posts}
}

func (s *ImportService) ImportDirectory(ctx context.Context, dir string, defaultStatus string) (ImportResult, error) {
	info, err := os.Stat(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return ImportResult{}, fmt.Errorf("%w: import dir does not exist", ErrInvalidInput)
		}
		return ImportResult{}, fmt.Errorf("stat import dir: %w", err)
	}
	if !info.IsDir() {
		return ImportResult{}, fmt.Errorf("%w: import path %q is not a directory", ErrInvalidInput, dir)
	}

	result := ImportResult{
		Files: make([]ImportedFile, 0),
	}

	err = filepath.WalkDir(dir, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		if entry.IsDir() {
			if strings.HasPrefix(entry.Name(), ".") && path != dir {
				return filepath.SkipDir
			}
			return nil
		}

		ext := strings.ToLower(filepath.Ext(entry.Name()))
		if ext != ".md" && ext != ".mdx" {
			return nil
		}

		fileBytes, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read file %q: %w", path, err)
		}

		document, err := content.ParseMarkdownDocument(fileBytes)
		if err != nil {
			return fmt.Errorf("parse markdown %q: %w", path, err)
		}

		title := document.FrontMatter.Title
		if strings.TrimSpace(title) == "" {
			title = strings.TrimSuffix(entry.Name(), ext)
		}

		status := document.FrontMatter.Status
		if document.FrontMatter.Draft {
			status = model.PostStatusDraft
		}
		if strings.TrimSpace(status) == "" {
			status = defaultStatus
		}

		category := document.FrontMatter.Category
		if category == "" {
			category = inferCategoryFromPath(dir, path)
		}

		post, created, err := s.posts.UpsertPostBySlug(ctx, PostInput{
			Title:           title,
			Slug:            document.FrontMatter.Slug,
			Excerpt:         document.FrontMatter.Excerpt,
			ContentMarkdown: document.Body,
			CoverImage:      document.FrontMatter.CoverImage,
			Status:          status,
			Category:        category,
			Tags:            document.FrontMatter.Tags,
			PublishedAt:     document.FrontMatter.PublishedAt,
			SourcePath:      path,
		})
		if err != nil {
			return fmt.Errorf("import post from %q: %w", path, err)
		}

		result.Imported++
		action := "updated"
		if created {
			result.Created++
			action = "created"
		} else {
			result.Updated++
		}

		result.Files = append(result.Files, ImportedFile{
			Path:   path,
			Slug:   post.Slug,
			Action: action,
		})
		return nil
	})
	if err != nil {
		return ImportResult{}, err
	}

	return result, nil
}

func inferCategoryFromPath(root string, path string) string {
	relative, err := filepath.Rel(root, path)
	if err != nil {
		return ""
	}
	parts := strings.Split(relative, string(filepath.Separator))
	if len(parts) <= 1 {
		return ""
	}
	return strings.TrimSpace(parts[0])
}

package content

import (
	"bytes"
	"fmt"
	"html"
	"regexp"
	"strings"
	"time"

	"github.com/yuin/goldmark"
	"gopkg.in/yaml.v3"
)

var (
	markdownRenderer = goldmark.New()
	whitespaceRE     = regexp.MustCompile(`\s+`)
	markupRE         = regexp.MustCompile("[#>*_`\\[\\]\\(\\)!-]")
)

type FrontMatter struct {
	Title       string
	Slug        string
	Excerpt     string
	Tags        []string
	Category    string
	Status      string
	Draft       bool
	PublishedAt *time.Time
	CoverImage  string
}

type ParsedDocument struct {
	FrontMatter FrontMatter
	Body        string
}

func ParseMarkdownDocument(input []byte) (ParsedDocument, error) {
	text := strings.ReplaceAll(string(input), "\r\n", "\n")
	meta, body, ok := splitFrontMatter(text)
	if !ok {
		return ParsedDocument{
			Body: strings.TrimSpace(text),
		}, nil
	}

	frontMatter, err := decodeFrontMatter(meta)
	if err != nil {
		return ParsedDocument{}, err
	}

	return ParsedDocument{
		FrontMatter: frontMatter,
		Body:        strings.TrimSpace(body),
	}, nil
}

func RenderMarkdown(input string) (string, error) {
	var buffer bytes.Buffer
	if err := markdownRenderer.Convert([]byte(input), &buffer); err != nil {
		return "", fmt.Errorf("render markdown: %w", err)
	}
	return buffer.String(), nil
}

func GenerateExcerpt(markdown string, limit int) string {
	plain := markupRE.ReplaceAllString(markdown, " ")
	plain = html.UnescapeString(plain)
	plain = whitespaceRE.ReplaceAllString(strings.TrimSpace(plain), " ")
	if limit <= 0 || len(plain) <= limit {
		return plain
	}
	return strings.TrimSpace(plain[:limit]) + "..."
}

func splitFrontMatter(text string) (meta string, body string, ok bool) {
	if !strings.HasPrefix(text, "---\n") {
		return "", text, false
	}

	rest := text[len("---\n"):]
	end := strings.Index(rest, "\n---\n")
	if end < 0 {
		return "", text, false
	}

	meta = rest[:end]
	body = rest[end+len("\n---\n"):]
	return meta, body, true
}

func decodeFrontMatter(meta string) (FrontMatter, error) {
	raw := map[string]any{}
	if err := yaml.Unmarshal([]byte(meta), &raw); err != nil {
		return FrontMatter{}, fmt.Errorf("parse front matter: %w", err)
	}

	publishedAt := firstTime(
		raw["published_at"],
		raw["publishedAt"],
		raw["date"],
		raw["datetime"],
	)

	return FrontMatter{
		Title:       firstString(raw["title"]),
		Slug:        firstString(raw["slug"]),
		Excerpt:     firstString(raw["excerpt"], raw["summary"], raw["description"]),
		Tags:        normalizeStringSlice(raw["tags"], raw["tag"]),
		Category:    firstString(raw["category"], raw["categories"]),
		Status:      strings.ToLower(strings.TrimSpace(firstString(raw["status"]))),
		Draft:       firstBool(raw["draft"]),
		PublishedAt: publishedAt,
		CoverImage:  firstString(raw["cover_image"], raw["cover"], raw["image"]),
	}, nil
}

func firstString(values ...any) string {
	for _, value := range values {
		switch typed := value.(type) {
		case string:
			if trimmed := strings.TrimSpace(typed); trimmed != "" {
				return trimmed
			}
		case []any:
			for _, item := range typed {
				if result := firstString(item); result != "" {
					return result
				}
			}
		case []string:
			for _, item := range typed {
				if trimmed := strings.TrimSpace(item); trimmed != "" {
					return trimmed
				}
			}
		}
	}
	return ""
}

func normalizeStringSlice(values ...any) []string {
	seen := map[string]struct{}{}
	result := make([]string, 0)

	appendValue := func(value string) {
		trimmed := strings.TrimSpace(value)
		if trimmed == "" {
			return
		}
		key := strings.ToLower(trimmed)
		if _, ok := seen[key]; ok {
			return
		}
		seen[key] = struct{}{}
		result = append(result, trimmed)
	}

	for _, value := range values {
		switch typed := value.(type) {
		case string:
			if strings.Contains(typed, ",") {
				for _, part := range strings.Split(typed, ",") {
					appendValue(part)
				}
				continue
			}
			appendValue(typed)
		case []string:
			for _, item := range typed {
				appendValue(item)
			}
		case []any:
			for _, item := range typed {
				appendValue(firstString(item))
			}
		}
	}

	return result
}

func firstBool(value any) bool {
	switch typed := value.(type) {
	case bool:
		return typed
	case string:
		return strings.EqualFold(strings.TrimSpace(typed), "true")
	default:
		return false
	}
}

func firstTime(values ...any) *time.Time {
	layouts := []string{
		time.RFC3339,
		"2006-01-02 15:04:05",
		"2006-01-02 15:04",
		"2006-01-02",
	}

	for _, value := range values {
		switch typed := value.(type) {
		case time.Time:
			t := typed
			return &t
		case string:
			candidate := strings.TrimSpace(typed)
			if candidate == "" {
				continue
			}
			for _, layout := range layouts {
				if parsed, err := time.Parse(layout, candidate); err == nil {
					return &parsed
				}
			}
		}
	}

	return nil
}

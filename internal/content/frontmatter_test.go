package content

import (
	"strings"
	"testing"
)

func TestParseMarkdownDocument(t *testing.T) {
	input := []byte(`---
title: 从 SSG 导入的第一篇文章
slug: first-post
summary: 这是摘要
tags:
  - Go
  - Backend
category: Engineering
date: 2026-03-06
cover_image: /images/cover.png
---

# Hello

This is the **body**.`)

	doc, err := ParseMarkdownDocument(input)
	if err != nil {
		t.Fatalf("ParseMarkdownDocument() error = %v", err)
	}

	if doc.FrontMatter.Title != "从 SSG 导入的第一篇文章" {
		t.Fatalf("unexpected title: %q", doc.FrontMatter.Title)
	}
	if doc.FrontMatter.Slug != "first-post" {
		t.Fatalf("unexpected slug: %q", doc.FrontMatter.Slug)
	}
	if len(doc.FrontMatter.Tags) != 2 {
		t.Fatalf("unexpected tag count: %d", len(doc.FrontMatter.Tags))
	}
	if doc.FrontMatter.Category != "Engineering" {
		t.Fatalf("unexpected category: %q", doc.FrontMatter.Category)
	}
	if doc.FrontMatter.PublishedAt == nil {
		t.Fatal("expected published_at to be parsed")
	}
	if !strings.Contains(doc.Body, "This is the **body**.") {
		t.Fatalf("unexpected body: %q", doc.Body)
	}
}

func TestGenerateExcerpt(t *testing.T) {
	excerpt := GenerateExcerpt("# Title\n\nThis is **markdown** content for excerpt generation.", 24)
	if excerpt == "" {
		t.Fatal("expected excerpt to be generated")
	}
	if strings.Contains(excerpt, "**") {
		t.Fatalf("excerpt still contains markdown markers: %q", excerpt)
	}
}

package service

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/model"
)

func TestMapNovelUsesFrontendCompatibleFields(t *testing.T) {
	novel := &model.Novel{
		Base: model.Base{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		Title:         "Test Novel",
		Slug:          "test-novel",
		Description:   "Desc",
		Author:        "Author",
		Status:        "ongoing",
		TotalChapters: 10,
		TotalViews:    100,
		MonthlyViews:  50,
		DailyViews:    5,
		Rating:        4,
		CoverImage: &model.FileMetadata{
			FileURL: "https://cdn.example.com/cover.jpg",
		},
		Categories: []model.Category{
			{Name: "Fantasy", Description: "Fantasy stories"},
		},
		Genres: []model.Genre{
			{Name: "Action", Description: "Action genre"},
		},
		Tags: []model.Tag{
			{Name: "Cultivation", Description: "Cultivation tag"},
		},
	}

	mapped := mapNovel(novel)

	if mapped.ImageURL != "https://cdn.example.com/cover.jpg" {
		t.Fatalf("expected imageUrl to mirror cover image url, got %q", mapped.ImageURL)
	}
	if len(mapped.Categories) != 1 || mapped.Categories[0].Description != "Fantasy stories" {
		t.Fatalf("expected category description mapping, got %+v", mapped.Categories)
	}
	if len(mapped.Genres) != 1 || mapped.Genres[0].Description != "Action genre" {
		t.Fatalf("expected genre description mapping, got %+v", mapped.Genres)
	}
	if len(mapped.Tags) != 1 || mapped.Tags[0].Description != "Cultivation tag" {
		t.Fatalf("expected tag description mapping, got %+v", mapped.Tags)
	}
}

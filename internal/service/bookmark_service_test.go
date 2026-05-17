package service

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/model"
)

func TestMapBookmarkUsesFrontendCompatibleFields(t *testing.T) {
	progress := 37
	chapterID := uuid.New()
	bookmark := &model.Bookmark{
		Base: model.Base{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			IsActive:  true,
		},
		UserID:    uuid.New(),
		NovelID:   uuid.New(),
		ChapterID: &chapterID,
		Note:      "keep reading",
		Progress:  &progress,
		Novel: &model.Novel{
			Title: "Novel Title",
		},
		Chapter: &model.Chapter{
			Title: "Chapter Title",
		},
	}

	mapped := mapBookmark(bookmark)
	if mapped.ChapterTitle != "Chapter Title" {
		t.Fatalf("expected chapter title mapping, got %q", mapped.ChapterTitle)
	}
	if mapped.NovelTitle != "Novel Title" {
		t.Fatalf("expected novel title mapping, got %q", mapped.NovelTitle)
	}
	if mapped.Progress != 37 {
		t.Fatalf("expected progress to be exposed, got %d", mapped.Progress)
	}
}

package service

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/model"
)

func TestMapCommentUsesFrontendCompatibleFields(t *testing.T) {
	novelID := uuid.New()
	chapterID := uuid.New()
	parentID := uuid.New()
	comment := &model.Comment{
		Base: model.Base{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			IsActive:  true,
		},
		Content:   "hello",
		UserID:    uuid.New(),
		NovelID:   &novelID,
		ChapterID: &chapterID,
		ParentID:  &parentID,
		IsEdited:  true,
		User: &model.User{
			Username: "reader1",
		},
	}

	mapped := mapComment(comment)
	if mapped.Username != "reader1" {
		t.Fatalf("expected username mapping, got %q", mapped.Username)
	}
	if !mapped.Edited {
		t.Fatal("expected edited flag to be exposed")
	}
	if mapped.ParentID == nil || *mapped.ParentID != parentID {
		t.Fatalf("expected parent id mapping, got %+v", mapped.ParentID)
	}
}

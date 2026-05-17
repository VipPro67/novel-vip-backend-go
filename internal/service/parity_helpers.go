package service

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/dto"
	"github.com/vippro67/novel-vip-backend-go/internal/model"
	resp "github.com/vippro67/novel-vip-backend-go/pkg/response"
)

func hasRole(user *model.User, role model.ERole) bool {
	if user == nil {
		return false
	}
	for _, item := range user.Roles {
		if item.Name == role {
			return true
		}
	}
	return false
}

func toPage[T any](content []T, total int64, page, size int) *resp.PageResponse[T] {
	totalPages := 0
	if size > 0 {
		totalPages = int(math.Ceil(float64(total) / float64(size)))
	}
	return &resp.PageResponse[T]{
		Content:       content,
		TotalElements: total,
		TotalPages:    totalPages,
		PageNumber:    page,
		PageSize:      size,
	}
}

func mapExtendedFileMetadata(file *model.FileMetadata) *dto.FileMetadataDTO {
	if file == nil {
		return nil
	}
	return &dto.FileMetadataDTO{
		ID:             file.ID,
		ContentType:    file.ContentType,
		PublicID:       file.StorageKey,
		FileURL:        file.FileURL,
		UploadedAt:     file.CreatedAt,
		LastModifiedAt: file.UpdatedAt,
		FileName:       file.FileName,
		Type:           file.Type,
		Size:           file.Size,
	}
}

func parseParagraphIndices(raw string) []int {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]int, 0, len(parts))
	for _, part := range parts {
		n, err := strconv.Atoi(strings.TrimSpace(part))
		if err == nil {
			out = append(out, n)
		}
	}
	return out
}

func serializeParagraphIndices(indices []int) string {
	if len(indices) == 0 {
		return ""
	}
	parts := make([]string, 0, len(indices))
	for _, idx := range indices {
		parts = append(parts, strconv.Itoa(idx))
	}
	return strings.Join(parts, ",")
}

func derefUUID(id *uuid.UUID) uuid.UUID {
	if id == nil {
		return uuid.Nil
	}
	return *id
}

func derefTime(ts *time.Time) time.Time {
	if ts == nil {
		return time.Time{}
	}
	return *ts
}

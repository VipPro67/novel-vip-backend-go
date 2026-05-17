package service

import (
	"errors"
	"io"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/dto"
	"github.com/vippro67/novel-vip-backend-go/internal/model"
	"github.com/vippro67/novel-vip-backend-go/internal/repository"
	"github.com/vippro67/novel-vip-backend-go/internal/storage"
	resp "github.com/vippro67/novel-vip-backend-go/pkg/response"
)

type FileService struct {
	repo  *repository.FileMetadataRepository
	store storage.Provider
}

func NewFileService(repo *repository.FileMetadataRepository, store storage.Provider) *FileService {
	return &FileService{repo: repo, store: store}
}

func (s *FileService) Upload(data []byte, fileName, contentType, fileType string) (*dto.FileMetadataDTO, error) {
	url, key, err := s.store.Upload(data, fileName, contentType, "uploads")
	if err != nil {
		return nil, err
	}
	item := &model.FileMetadata{
		FileName:    fileName,
		FileURL:     url,
		ContentType: contentType,
		StorageKey:  key,
		Type:        fileType,
		Size:        int64(len(data)),
	}
	if err := s.repo.Save(item); err != nil {
		return nil, err
	}
	return mapExtendedFileMetadata(item), nil
}

func (s *FileService) UploadMany(files []UploadFileInput, fileType string) ([]dto.FileMetadataDTO, error) {
	out := make([]dto.FileMetadataDTO, 0, len(files))
	for _, file := range files {
		uploaded, err := s.Upload(file.Data, file.FileName, file.ContentType, fileType)
		if err != nil {
			return nil, err
		}
		out = append(out, *uploaded)
	}
	return out, nil
}

type UploadFileInput struct {
	Data        []byte
	FileName    string
	ContentType string
}

func (s *FileService) Download(id uuid.UUID) (*model.FileMetadata, []byte, error) {
	item, err := s.repo.FindByID(id)
	if err != nil {
		return nil, nil, err
	}
	rc, err := s.store.Download(item.StorageKey)
	if err != nil {
		return nil, nil, err
	}
	defer rc.Close()
	body, err := io.ReadAll(rc)
	if err != nil {
		return nil, nil, err
	}
	return item, body, nil
}

func (s *FileService) Delete(id uuid.UUID) error {
	item, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	if item.StorageKey != "" {
		if err := s.store.Delete(item.StorageKey); err != nil {
			return err
		}
	}
	return s.repo.Delete(item)
}

func (s *FileService) GetMetadata(id uuid.UUID) (*dto.FileMetadataDTO, error) {
	item, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	return mapExtendedFileMetadata(item), nil
}

func (s *FileService) UpdateMetadata(id uuid.UUID, req dto.FileMetadataUpdateDTO) (*dto.FileMetadataDTO, error) {
	item, err := s.repo.Update(id, req.FileName, req.Type)
	if err != nil {
		return nil, err
	}
	return mapExtendedFileMetadata(item), nil
}

type NovelSourceService struct {
	repo      *repository.NovelSourceRepository
	novelRepo *repository.NovelRepository
}

func NewNovelSourceService(repo *repository.NovelSourceRepository, novelRepo *repository.NovelRepository) *NovelSourceService {
	return &NovelSourceService{repo: repo, novelRepo: novelRepo}
}

func mapNovelSource(item *model.NovelSource) dto.NovelSourceDTO {
	out := dto.NovelSourceDTO{
		ID:                  item.ID,
		NovelID:             item.NovelID,
		SourceURL:           item.SourceURL,
		SourceID:            item.SourceID,
		SourcePlatform:      item.SourcePlatform,
		Enabled:             item.Enabled,
		LastSyncedChapter:   item.LastSyncedChapter,
		LastSyncTime:        item.LastSyncTime,
		SyncStatus:          string(item.SyncStatus),
		NextSyncTime:        item.NextSyncTime,
		SyncIntervalMinutes: item.SyncIntervalMinutes,
		ErrorMessage:        item.ErrorMessage,
		ConsecutiveFailures: item.ConsecutiveFailures,
		CreatedAt:           item.CreatedAt,
		UpdatedAt:           item.UpdatedAt,
	}
	if item.CreatedBy != nil {
		out.CreatedBy = *item.CreatedBy
	}
	if item.UpdatedBy != nil {
		out.UpdatedBy = *item.UpdatedBy
	}
	if item.Novel != nil {
		out.NovelTitle = item.Novel.Title
	}
	return out
}

func (s *NovelSourceService) Create(req dto.CreateNovelSourceDTO) (*dto.NovelSourceDTO, error) {
	novel, err := s.novelRepo.FindByID(req.NovelID)
	if err != nil {
		return nil, err
	}
	if s.repo.ExistsByNovelIDAndSourceURL(req.NovelID, req.SourceURL) {
		return nil, errors.New("novel source already exists for this URL")
	}
	interval := 60
	if req.SyncIntervalMinutes != nil && *req.SyncIntervalMinutes > 0 {
		interval = *req.SyncIntervalMinutes
	}
	now := time.Now()
	item := &model.NovelSource{
		NovelID:             req.NovelID,
		Novel:               novel,
		SourceURL:           req.SourceURL,
		SourceID:            req.SourceID,
		SourcePlatform:      defaultString(req.SourcePlatform, "69shuba"),
		Enabled:             true,
		SyncStatus:          model.SyncStatusIdle,
		NextSyncTime:        &now,
		SyncIntervalMinutes: interval,
		ConsecutiveFailures: 0,
	}
	if err := s.repo.Save(item); err != nil {
		return nil, err
	}
	out := mapNovelSource(item)
	return &out, nil
}

func (s *NovelSourceService) Update(id uuid.UUID, req dto.UpdateNovelSourceDTO) (*dto.NovelSourceDTO, error) {
	item, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if req.Enabled != nil {
		item.Enabled = *req.Enabled
	}
	if req.SyncIntervalMinutes != nil && *req.SyncIntervalMinutes > 0 {
		item.SyncIntervalMinutes = *req.SyncIntervalMinutes
	}
	if strings.TrimSpace(req.SourceID) != "" {
		item.SourceID = req.SourceID
	}
	if err := s.repo.Save(item); err != nil {
		return nil, err
	}
	out := mapNovelSource(item)
	return &out, nil
}

func (s *NovelSourceService) GetByID(id uuid.UUID) (*dto.NovelSourceDTO, error) {
	item, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	out := mapNovelSource(item)
	return &out, nil
}

func (s *NovelSourceService) GetByNovelID(novelID uuid.UUID) ([]dto.NovelSourceDTO, error) {
	items, err := s.repo.FindByNovelID(novelID)
	if err != nil {
		return nil, err
	}
	out := make([]dto.NovelSourceDTO, 0, len(items))
	for i := range items {
		out = append(out, mapNovelSource(&items[i]))
	}
	return out, nil
}

func (s *NovelSourceService) GetAll() ([]dto.NovelSourceDTO, error) {
	items, err := s.repo.FindAll()
	if err != nil {
		return nil, err
	}
	out := make([]dto.NovelSourceDTO, 0, len(items))
	for i := range items {
		out = append(out, mapNovelSource(&items[i]))
	}
	return out, nil
}

func (s *NovelSourceService) Delete(id uuid.UUID) error {
	item, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	return s.repo.Delete(item)
}

type VideoSeriesService struct {
	repo *repository.VideoSeriesRepository
}

func NewVideoSeriesService(repo *repository.VideoSeriesRepository) *VideoSeriesService {
	return &VideoSeriesService{repo: repo}
}

func mapVideoSeries(item *model.VideoSeries) dto.VideoSeriesDTO {
	return dto.VideoSeriesDTO{
		ID:          item.ID,
		Title:       item.Title,
		Description: item.Description,
		CreatedAt:   item.CreatedAt,
		UpdatedAt:   item.UpdatedAt,
	}
}

func (s *VideoSeriesService) Create(req dto.CreateVideoSeriesDTO) (*dto.VideoSeriesDTO, error) {
	item := &model.VideoSeries{Title: req.Title, Description: req.Description}
	if err := s.repo.Save(item); err != nil {
		return nil, err
	}
	out := mapVideoSeries(item)
	return &out, nil
}

func (s *VideoSeriesService) Update(id uuid.UUID, req dto.UpdateVideoSeriesDTO) (*dto.VideoSeriesDTO, error) {
	item, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	item.Title = req.Title
	item.Description = req.Description
	if err := s.repo.Save(item); err != nil {
		return nil, err
	}
	out := mapVideoSeries(item)
	return &out, nil
}

func (s *VideoSeriesService) Delete(id uuid.UUID) error {
	item, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	return s.repo.Delete(item)
}

func (s *VideoSeriesService) GetList(search string, page, size int, orderBy, dir string) (*resp.PageResponse[dto.VideoSeriesDTO], error) {
	items, total, err := s.repo.Search(search, page*size, size, orderBy, dir)
	if err != nil {
		return nil, err
	}
	out := make([]dto.VideoSeriesDTO, 0, len(items))
	for i := range items {
		out = append(out, mapVideoSeries(&items[i]))
	}
	return toPage(out, total, page, size), nil
}

func (s *VideoSeriesService) GetByID(id uuid.UUID) (*dto.VideoSeriesDTO, error) {
	item, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	out := mapVideoSeries(item)
	return &out, nil
}

type VideoService struct {
	repo       *repository.VideoRepository
	seriesRepo *repository.VideoSeriesRepository
}

func NewVideoService(repo *repository.VideoRepository, seriesRepo *repository.VideoSeriesRepository) *VideoService {
	return &VideoService{repo: repo, seriesRepo: seriesRepo}
}

func mapVideo(item *model.Video) dto.VideoDTO {
	return dto.VideoDTO{
		ID:            item.ID,
		Title:         item.Title,
		Description:   item.Description,
		VideoURL:      item.VideoURL,
		EmbedURL:      item.EmbedURL,
		Platform:      item.Platform,
		ExternalID:    item.ExternalID,
		VideoSeriesID: item.VideoSeriesID,
		CreatedAt:     item.CreatedAt,
		UpdatedAt:     item.UpdatedAt,
	}
}

func (s *VideoService) Create(req dto.CreateVideoDTO) (*dto.VideoDTO, error) {
	videoURL := strings.TrimSpace(req.VideoURL)
	existing, err := s.repo.FindByVideoURL(videoURL)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("video with this URL already exists")
	}
	platform, embedURL, externalID, err := deriveVideoMetadata(videoURL)
	if err != nil {
		return nil, err
	}
	item := &model.Video{
		Title:         req.Title,
		Description:   req.Description,
		VideoURL:      videoURL,
		Platform:      platform,
		EmbedURL:      embedURL,
		ExternalID:    externalID,
		VideoSeriesID: req.VideoSeriesID,
	}
	if req.VideoSeriesID != nil {
		if _, err := s.seriesRepo.FindByID(*req.VideoSeriesID); err != nil {
			return nil, err
		}
	}
	if err := s.repo.Save(item); err != nil {
		return nil, err
	}
	out := mapVideo(item)
	return &out, nil
}

func (s *VideoService) Update(id uuid.UUID, req dto.UpdateVideoDTO) (*dto.VideoDTO, error) {
	item, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	videoURL := strings.TrimSpace(req.VideoURL)
	if !strings.EqualFold(item.VideoURL, videoURL) {
		existing, err := s.repo.FindByVideoURL(videoURL)
		if err != nil {
			return nil, err
		}
		if existing != nil && existing.ID != id {
			return nil, errors.New("video with this URL already exists")
		}
		platform, embedURL, externalID, err := deriveVideoMetadata(videoURL)
		if err != nil {
			return nil, err
		}
		item.VideoURL = videoURL
		item.Platform = platform
		item.EmbedURL = embedURL
		item.ExternalID = externalID
	}
	item.Title = req.Title
	item.Description = req.Description
	item.VideoSeriesID = req.VideoSeriesID
	if req.VideoSeriesID != nil {
		if _, err := s.seriesRepo.FindByID(*req.VideoSeriesID); err != nil {
			return nil, err
		}
	}
	if err := s.repo.Save(item); err != nil {
		return nil, err
	}
	out := mapVideo(item)
	return &out, nil
}

func (s *VideoService) Delete(id uuid.UUID) error {
	item, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	return s.repo.Delete(item)
}

func (s *VideoService) GetList(search string, page, size int, orderBy, dir string) (*resp.PageResponse[dto.VideoDTO], error) {
	items, total, err := s.repo.Search(search, page*size, size, orderBy, dir)
	if err != nil {
		return nil, err
	}
	out := make([]dto.VideoDTO, 0, len(items))
	for i := range items {
		out = append(out, mapVideo(&items[i]))
	}
	return toPage(out, total, page, size), nil
}

func (s *VideoService) GetByID(id uuid.UUID) (*dto.VideoDTO, error) {
	item, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	out := mapVideo(item)
	return &out, nil
}

func deriveVideoMetadata(raw string) (platform string, embedURL string, externalID string, err error) {
	parsed, err := url.Parse(raw)
	if err != nil {
		return "", "", "", errors.New("invalid video URL")
	}
	host := strings.ToLower(parsed.Host)
	switch {
	case strings.Contains(host, "youtube.com") || strings.Contains(host, "youtu.be"):
		platform = "YOUTUBE"
		externalID = extractYouTubeID(parsed)
		if externalID == "" {
			return "", "", "", errors.New("unable to extract youtube video id")
		}
		embedURL = "https://www.youtube.com/embed/" + externalID
	case strings.Contains(host, "facebook.com") || strings.Contains(host, "fb.watch"):
		platform = "FACEBOOK"
		embedURL = "https://www.facebook.com/plugins/video.php?href=" + url.QueryEscape(raw) + "&show_text=false&width=500"
	default:
		return "", "", "", errors.New("only YouTube and Facebook video URLs are supported")
	}
	return platform, embedURL, externalID, nil
}

func extractYouTubeID(parsed *url.URL) string {
	if strings.Contains(parsed.Host, "youtu.be") {
		return strings.TrimPrefix(parsed.Path, "/")
	}
	if id := parsed.Query().Get("v"); id != "" {
		return id
	}
	parts := strings.Split(strings.Trim(parsed.Path, "/"), "/")
	for idx, part := range parts {
		if part == "embed" || part == "shorts" {
			if idx+1 < len(parts) {
				return parts[idx+1]
			}
		}
	}
	if len(parts) > 0 {
		last := parts[len(parts)-1]
		if last != "" && !strings.Contains(last, ".") && path.Base(parsed.Path) == last {
			return last
		}
	}
	return ""
}

func defaultString(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

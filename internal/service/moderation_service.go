package service

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/dto"
	"github.com/vippro67/novel-vip-backend-go/internal/model"
	"github.com/vippro67/novel-vip-backend-go/internal/repository"
	"github.com/vippro67/novel-vip-backend-go/internal/storage"
	resp "github.com/vippro67/novel-vip-backend-go/pkg/response"
)

type FeatureRequestService struct {
	repo     *repository.FeatureRequestRepository
	userRepo *repository.UserRepository
}

func NewFeatureRequestService(repo *repository.FeatureRequestRepository, userRepo *repository.UserRepository) *FeatureRequestService {
	return &FeatureRequestService{repo: repo, userRepo: userRepo}
}

func mapFeatureRequest(item *model.FeatureRequest) dto.FeatureRequestDTO {
	result := dto.FeatureRequestDTO{
		ID:          item.ID,
		IsActive:    item.IsActive,
		IsDeleted:   item.IsDeleted,
		CreatedAt:   item.CreatedAt,
		UpdatedAt:   item.UpdatedAt,
		Title:       item.Title,
		Description: item.Description,
		Status:      item.Status,
		VoteCount:   item.VoteCount,
	}
	if item.CreatedBy != nil {
		result.CreatedBy = *item.CreatedBy
	}
	if item.UpdatedBy != nil {
		result.UpdatedBy = *item.UpdatedBy
	}
	if item.Requester != nil {
		result.UserID = item.Requester.ID
		result.Username = item.Requester.Username
		result.FullName = item.Requester.FullName
	}
	return result
}

func (s *FeatureRequestService) Create(userID uuid.UUID, req dto.CreateFeatureRequestDTO) (*dto.FeatureRequestDTO, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, err
	}
	item := &model.FeatureRequest{
		Title:       req.Title,
		Description: req.Description,
		Status:      "VOTING",
		RequesterID: user.ID,
		Requester:   user,
		VoteCount:   0,
	}
	if err := s.repo.Save(item); err != nil {
		return nil, err
	}
	out := mapFeatureRequest(item)
	return &out, nil
}

func (s *FeatureRequestService) GetByID(id uuid.UUID) (*dto.FeatureRequestDTO, error) {
	item, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	out := mapFeatureRequest(item)
	return &out, nil
}

func (s *FeatureRequestService) GetAll(page, size int, orderBy, dir string) (*resp.PageResponse[dto.FeatureRequestDTO], error) {
	items, total, err := s.repo.FindAll(page*size, size, orderBy, dir)
	if err != nil {
		return nil, err
	}
	out := make([]dto.FeatureRequestDTO, 0, len(items))
	for i := range items {
		out = append(out, mapFeatureRequest(&items[i]))
	}
	return toPage(out, total, page, size), nil
}

func (s *FeatureRequestService) GetByStatus(status string, page, size int, orderBy, dir string) (*resp.PageResponse[dto.FeatureRequestDTO], error) {
	items, total, err := s.repo.FindByStatus(status, page*size, size, orderBy, dir)
	if err != nil {
		return nil, err
	}
	out := make([]dto.FeatureRequestDTO, 0, len(items))
	for i := range items {
		out = append(out, mapFeatureRequest(&items[i]))
	}
	return toPage(out, total, page, size), nil
}

func (s *FeatureRequestService) Vote(userID, id uuid.UUID) (*dto.FeatureRequestDTO, error) {
	item, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if item.RequesterID == userID {
		return nil, errors.New("cannot vote for your own feature request")
	}
	voted, err := s.repo.HasUserVoted(id, userID)
	if err != nil {
		return nil, err
	}
	if voted {
		return nil, errors.New("user has already voted for this feature request")
	}
	if err := s.repo.AddVote(id, userID); err != nil {
		return nil, err
	}
	item.VoteCount++
	if err := s.repo.Save(item); err != nil {
		return nil, err
	}
	out := mapFeatureRequest(item)
	return &out, nil
}

func (s *FeatureRequestService) UpdateStatus(id uuid.UUID, newStatus string) (*dto.FeatureRequestDTO, error) {
	item, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	item.Status = strings.ToUpper(newStatus)
	if err := s.repo.Save(item); err != nil {
		return nil, err
	}
	out := mapFeatureRequest(item)
	return &out, nil
}

func (s *FeatureRequestService) Delete(userID, id uuid.UUID, isAdmin bool) error {
	item, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	if item.RequesterID != userID && !isAdmin {
		return errors.New("only creator or admin can delete feature request")
	}
	return s.repo.Delete(item)
}

type ReviewService struct {
	repo      *repository.ReviewRepository
	novelRepo *repository.NovelRepository
	userRepo  *repository.UserRepository
}

func NewReviewService(repo *repository.ReviewRepository, novelRepo *repository.NovelRepository, userRepo *repository.UserRepository) *ReviewService {
	return &ReviewService{repo: repo, novelRepo: novelRepo, userRepo: userRepo}
}

func mapReview(item *model.Review) dto.ReviewDTO {
	out := dto.ReviewDTO{
		ID:               item.ID,
		IsActive:         item.IsActive,
		IsDeleted:        item.IsDeleted,
		CreatedAt:        item.CreatedAt,
		UpdatedAt:        item.UpdatedAt,
		NovelID:          item.NovelID,
		Title:            item.Title,
		Content:          item.Content,
		Rating:           item.Rating,
		VerifiedPurchase: item.VerifiedPurchase,
		HelpfulVotes:     item.HelpfulVotes,
		UnhelpfulVotes:   item.UnhelpfulVotes,
		Edited:           item.IsEdited,
		UserID:           item.UserID,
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
	if item.User != nil {
		out.Username = item.User.Username
		out.UserAvatar = item.User.Avatar
	}
	return out
}

func (s *ReviewService) GetAll(page, size int, orderBy, dir string) (*resp.PageResponse[dto.ReviewDTO], error) {
	items, total, err := s.repo.FindAll(page*size, size, orderBy, dir)
	if err != nil {
		return nil, err
	}
	out := make([]dto.ReviewDTO, 0, len(items))
	for i := range items {
		out = append(out, mapReview(&items[i]))
	}
	return toPage(out, total, page, size), nil
}

func (s *ReviewService) GetByNovel(novelID uuid.UUID, page, size int, orderBy, dir string) (*resp.PageResponse[dto.ReviewDTO], error) {
	items, total, err := s.repo.FindByNovel(novelID, page*size, size)
	if err != nil {
		return nil, err
	}
	out := make([]dto.ReviewDTO, 0, len(items))
	for i := range items {
		out = append(out, mapReview(&items[i]))
	}
	return toPage(out, total, page, size), nil
}

func (s *ReviewService) GetByUser(userID uuid.UUID, page, size int, orderBy, dir string) (*resp.PageResponse[dto.ReviewDTO], error) {
	items, total, err := s.repo.FindByUser(userID, page*size, size, orderBy, dir)
	if err != nil {
		return nil, err
	}
	out := make([]dto.ReviewDTO, 0, len(items))
	for i := range items {
		out = append(out, mapReview(&items[i]))
	}
	return toPage(out, total, page, size), nil
}

func (s *ReviewService) Create(userID uuid.UUID, req dto.ReviewCreateRequest) (*dto.ReviewDTO, error) {
	if _, err := s.novelRepo.FindByID(req.NovelID); err != nil {
		return nil, err
	}
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, err
	}
	existing, err := s.repo.FindByNovelAndUser(req.NovelID, userID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("user has already reviewed this novel")
	}
	item := &model.Review{
		NovelID:          req.NovelID,
		UserID:           userID,
		User:             user,
		Title:            req.Title,
		Content:          req.Content,
		Rating:           req.Rating,
		VerifiedPurchase: false,
		HelpfulVotes:     0,
		UnhelpfulVotes:   0,
		IsEdited:         false,
	}
	if err := s.repo.Save(item); err != nil {
		return nil, err
	}
	item, _ = s.repo.FindByID(item.ID)
	out := mapReview(item)
	return &out, nil
}

func (s *ReviewService) Update(userID, id uuid.UUID, req dto.ReviewUpdateDTO) (*dto.ReviewDTO, error) {
	item, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if item.UserID != userID {
		return nil, errors.New("not authorized to update this review")
	}
	item.Title = req.Title
	item.Content = req.Content
	item.Rating = req.Rating
	item.IsEdited = true
	if err := s.repo.Save(item); err != nil {
		return nil, err
	}
	item, _ = s.repo.FindByID(item.ID)
	out := mapReview(item)
	return &out, nil
}

func (s *ReviewService) Delete(userID, id uuid.UUID) error {
	item, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	if item.UserID != userID {
		return errors.New("not authorized to delete this review")
	}
	return s.repo.Delete(item)
}

func (s *ReviewService) GetSummary(novelID uuid.UUID) (*dto.ReviewSummaryDTO, error) {
	if _, err := s.novelRepo.FindByID(novelID); err != nil {
		return nil, err
	}
	out := &dto.ReviewSummaryDTO{
		AverageRating:      s.repo.AverageRating(novelID),
		TotalReviews:       s.repo.CountByNovelID(novelID),
		RatingDistribution: s.repo.RatingDistribution(novelID),
		VerifiedPurchases:  s.repo.CountVerifiedPurchases(novelID),
	}
	if latest, _ := s.repo.FindLatestByNovel(novelID); latest != nil {
		review := mapReview(latest)
		out.LatestReview = &review
	}
	if helpful, _ := s.repo.FindMostHelpfulByNovel(novelID); helpful != nil {
		review := mapReview(helpful)
		out.MostHelpfulReview = &review
	}
	return out, nil
}

type ReportService struct {
	repo        *repository.ReportRepository
	novelRepo   *repository.NovelRepository
	chapterRepo *repository.ChapterRepository
	commentRepo *repository.CommentRepository
	userRepo    *repository.UserRepository
}

func NewReportService(repo *repository.ReportRepository, novelRepo *repository.NovelRepository, chapterRepo *repository.ChapterRepository, commentRepo *repository.CommentRepository, userRepo *repository.UserRepository) *ReportService {
	return &ReportService{repo: repo, novelRepo: novelRepo, chapterRepo: chapterRepo, commentRepo: commentRepo, userRepo: userRepo}
}

func mapReport(item *model.Report) dto.ReportDTO {
	out := dto.ReportDTO{
		ID:            item.ID,
		IsActive:      item.IsActive,
		IsDeleted:     item.IsDeleted,
		CreatedAt:     item.CreatedAt,
		UpdatedAt:     item.UpdatedAt,
		Reason:        item.Reason,
		Description:   item.Description,
		Status:        item.Status,
		AdminResponse: item.AdminResponse,
	}
	if item.CreatedBy != nil {
		out.CreatedBy = *item.CreatedBy
	}
	if item.UpdatedBy != nil {
		out.UpdatedBy = *item.UpdatedBy
	}
	if item.Reporter != nil {
		reporter := mapUserToDTO(item.Reporter)
		out.Reporter = &reporter
	}
	if item.Novel != nil {
		novel := mapNovel(item.Novel)
		out.Novel = &novel
	}
	if item.Chapter != nil {
		chapter := dto.ChapterDTO{
			ID:            item.Chapter.ID,
			IsActive:      item.Chapter.IsActive,
			IsDeleted:     item.Chapter.IsDeleted,
			CreatedAt:     item.Chapter.CreatedAt,
			UpdatedAt:     item.Chapter.UpdatedAt,
			ChapterNumber: item.Chapter.ChapterNumber,
			Title:         item.Chapter.Title,
			NovelID:       item.Chapter.NovelID,
			Views:         item.Chapter.Views,
			Price:         item.Chapter.Price,
			IsLocked:      item.Chapter.Price > 0,
		}
		out.Chapter = &chapter
	}
	if item.Comment != nil {
		comment := mapComment(item.Comment)
		out.Comment = &comment
	}
	return out
}

func (s *ReportService) GetAll(page, size int, orderBy, dir string) (*resp.PageResponse[dto.ReportDTO], error) {
	items, total, err := s.repo.FindAll(page*size, size, orderBy, dir)
	if err != nil {
		return nil, err
	}
	out := make([]dto.ReportDTO, 0, len(items))
	for i := range items {
		out = append(out, mapReport(&items[i]))
	}
	return toPage(out, total, page, size), nil
}

func (s *ReportService) GetPending(page, size int, orderBy, dir string) (*resp.PageResponse[dto.ReportDTO], error) {
	items, total, err := s.repo.FindByStatus("PENDING", page*size, size, orderBy, dir)
	if err != nil {
		return nil, err
	}
	out := make([]dto.ReportDTO, 0, len(items))
	for i := range items {
		out = append(out, mapReport(&items[i]))
	}
	return toPage(out, total, page, size), nil
}

func (s *ReportService) GetByUser(userID uuid.UUID, page, size int, orderBy, dir string) (*resp.PageResponse[dto.ReportDTO], error) {
	items, total, err := s.repo.FindByReporter(userID, page*size, size, orderBy, dir)
	if err != nil {
		return nil, err
	}
	out := make([]dto.ReportDTO, 0, len(items))
	for i := range items {
		out = append(out, mapReport(&items[i]))
	}
	return toPage(out, total, page, size), nil
}

func (s *ReportService) GetByNovel(novelID uuid.UUID, page, size int, orderBy, dir string) (*resp.PageResponse[dto.ReportDTO], error) {
	items, total, err := s.repo.FindByNovel(novelID, page*size, size, orderBy, dir)
	if err != nil {
		return nil, err
	}
	out := make([]dto.ReportDTO, 0, len(items))
	for i := range items {
		out = append(out, mapReport(&items[i]))
	}
	return toPage(out, total, page, size), nil
}

func (s *ReportService) GetByID(id uuid.UUID) (*dto.ReportDTO, error) {
	item, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	out := mapReport(item)
	return &out, nil
}

func (s *ReportService) Create(userID uuid.UUID, req dto.ReportCreateDTO) (*dto.ReportDTO, error) {
	reporter, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, err
	}
	item := &model.Report{
		ReporterID:  userID,
		Reporter:    reporter,
		Reason:      req.Reason,
		Description: req.Description,
		Status:      "PENDING",
	}
	if req.NovelID != nil {
		if _, err := s.novelRepo.FindByID(*req.NovelID); err != nil {
			return nil, err
		}
		if s.repo.ExistsPendingByReporterAndNovel(userID, *req.NovelID) {
			return nil, errors.New("you have already reported this novel")
		}
		item.NovelID = req.NovelID
	}
	if req.ChapterID != nil {
		if _, err := s.chapterRepo.FindByID(*req.ChapterID); err != nil {
			return nil, err
		}
		if s.repo.ExistsPendingByReporterAndChapter(userID, *req.ChapterID) {
			return nil, errors.New("you have already reported this chapter")
		}
		item.ChapterID = req.ChapterID
	}
	if req.CommentID != nil {
		if _, err := s.commentRepo.FindByID(*req.CommentID); err != nil {
			return nil, err
		}
		if s.repo.ExistsPendingByReporterAndComment(userID, *req.CommentID) {
			return nil, errors.New("you have already reported this comment")
		}
		item.CommentID = req.CommentID
	}
	if err := s.repo.Save(item); err != nil {
		return nil, err
	}
	item, _ = s.repo.FindByID(item.ID)
	out := mapReport(item)
	return &out, nil
}

func (s *ReportService) UpdateStatus(id uuid.UUID, req dto.ReportUpdateDTO) (*dto.ReportDTO, error) {
	item, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	item.Status = strings.ToUpper(req.Status)
	item.AdminResponse = req.AdminResponse
	item.ResolvedAt = &now
	if err := s.repo.Save(item); err != nil {
		return nil, err
	}
	item, _ = s.repo.FindByID(item.ID)
	out := mapReport(item)
	return &out, nil
}

type CorrectionRequestService struct {
	repo        *repository.CorrectionRequestRepository
	userRepo    *repository.UserRepository
	novelRepo   *repository.NovelRepository
	chapterRepo *repository.ChapterRepository
	fileRepo    *repository.FileMetadataRepository
	store       storage.Provider
}

func NewCorrectionRequestService(repo *repository.CorrectionRequestRepository, userRepo *repository.UserRepository, novelRepo *repository.NovelRepository, chapterRepo *repository.ChapterRepository, fileRepo *repository.FileMetadataRepository, store storage.Provider) *CorrectionRequestService {
	return &CorrectionRequestService{repo: repo, userRepo: userRepo, novelRepo: novelRepo, chapterRepo: chapterRepo, fileRepo: fileRepo, store: store}
}

func mapCorrection(item *model.CorrectionRequest) dto.CorrectionRequestDTO {
	return dto.CorrectionRequestDTO{
		ID:                item.ID,
		UserID:            item.UserID,
		NovelID:           item.NovelID,
		ChapterID:         item.ChapterID,
		ChapterNumber:     item.ChapterNumber,
		CharIndex:         item.CharIndex,
		ParagraphIndex:    item.ParagraphIndex,
		ParagraphIndices:  parseParagraphIndices(item.ParagraphsRaw),
		OriginalText:      item.OriginalText,
		SuggestedText:     item.SuggestedText,
		Reason:            item.Reason,
		Status:            item.Status,
		RejectionReason:   item.RejectionReason,
		PreviousParagraph: item.PreviousParagraph,
		ParagraphText:     item.ParagraphText,
		NextParagraph:     item.NextParagraph,
		CreatedAt:         item.CreatedAt,
		UpdatedAt:         item.UpdatedAt,
	}
}

func (s *CorrectionRequestService) withDetails(item *model.CorrectionRequest) dto.CorrectionRequestWithDetailsDTO {
	out := dto.CorrectionRequestWithDetailsDTO{CorrectionRequestDTO: mapCorrection(item)}
	if item.User != nil {
		user := mapUserToDTO(item.User)
		out.User = &user
	}
	if item.Novel != nil {
		novel := mapNovel(item.Novel)
		out.Novel = &novel
	}
	if item.Chapter != nil {
		chapter := dto.ChapterDTO{
			ID:            item.Chapter.ID,
			IsActive:      item.Chapter.IsActive,
			IsDeleted:     item.Chapter.IsDeleted,
			CreatedAt:     item.Chapter.CreatedAt,
			UpdatedAt:     item.Chapter.UpdatedAt,
			ChapterNumber: item.Chapter.ChapterNumber,
			Title:         item.Chapter.Title,
			NovelID:       item.Chapter.NovelID,
			Views:         item.Chapter.Views,
			Price:         item.Chapter.Price,
			IsLocked:      item.Chapter.Price > 0,
		}
		out.Chapter = &chapter
	}
	return out
}

func (s *CorrectionRequestService) Submit(userID uuid.UUID, req dto.CreateCorrectionRequestDTO) (*dto.CorrectionRequestDTO, error) {
	if _, err := s.userRepo.FindByID(userID); err != nil {
		return nil, err
	}
	if _, err := s.novelRepo.FindByID(req.NovelID); err != nil {
		return nil, err
	}
	chapter, err := s.chapterRepo.FindByID(req.ChapterID)
	if err != nil {
		return nil, err
	}
	item := &model.CorrectionRequest{
		UserID:         userID,
		NovelID:        req.NovelID,
		ChapterID:      req.ChapterID,
		Chapter:        chapter,
		ChapterNumber:  req.ChapterNumber,
		ParagraphIndex: req.ParagraphIndex,
		ParagraphsRaw:  serializeParagraphIndices(req.ParagraphIndices),
		CharIndex:      req.CharIndex,
		OriginalText:   req.OriginalText,
		SuggestedText:  req.SuggestedText,
		Reason:         req.Reason,
		Status:         "PENDING",
	}
	if err := s.repo.Save(item); err != nil {
		return nil, err
	}
	out := mapCorrection(item)
	return &out, nil
}

func (s *CorrectionRequestService) GetPending(page, size int) (*resp.PageResponse[dto.CorrectionRequestWithDetailsDTO], error) {
	items, total, err := s.repo.FindPending(page*size, size)
	if err != nil {
		return nil, err
	}
	out := make([]dto.CorrectionRequestWithDetailsDTO, 0, len(items))
	for i := range items {
		out = append(out, s.withDetails(&items[i]))
	}
	return toPage(out, total, page, size), nil
}

func (s *CorrectionRequestService) GetByStatus(status string, page, size int) (*resp.PageResponse[dto.CorrectionRequestWithDetailsDTO], error) {
	items, total, err := s.repo.FindByStatus(status, page*size, size)
	if err != nil {
		return nil, err
	}
	out := make([]dto.CorrectionRequestWithDetailsDTO, 0, len(items))
	for i := range items {
		out = append(out, s.withDetails(&items[i]))
	}
	return toPage(out, total, page, size), nil
}

func (s *CorrectionRequestService) GetByID(id uuid.UUID) (*dto.CorrectionRequestDTO, error) {
	item, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	out := mapCorrection(item)
	return &out, nil
}

func (s *CorrectionRequestService) GetByUser(userID uuid.UUID, page, size int) (*resp.PageResponse[dto.CorrectionRequestDTO], error) {
	items, total, err := s.repo.FindByUser(userID, page*size, size)
	if err != nil {
		return nil, err
	}
	out := make([]dto.CorrectionRequestDTO, 0, len(items))
	for i := range items {
		out = append(out, mapCorrection(&items[i]))
	}
	return toPage(out, total, page, size), nil
}

func (s *CorrectionRequestService) Approve(id uuid.UUID) (*dto.CorrectionRequestWithDetailsDTO, error) {
	item, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if item.Status != "PENDING" {
		return nil, errors.New("only pending corrections can be approved")
	}
	chapter, err := s.chapterRepo.FindByID(item.ChapterID)
	if err != nil {
		return nil, err
	}
	if chapter.JsonFile != nil && chapter.JsonFile.StorageKey != "" && s.store != nil {
		rc, err := s.store.Download(chapter.JsonFile.StorageKey)
		if err != nil {
			return nil, err
		}
		defer rc.Close()
		var payload chapterContent
		if err := json.NewDecoder(rc).Decode(&payload); err != nil {
			return nil, err
		}
		payload.HTML = strings.Replace(payload.HTML, item.OriginalText, item.SuggestedText, 1)
		body, err := json.Marshal(payload)
		if err != nil {
			return nil, err
		}
		url, err := s.store.UploadWithKey(body, chapter.JsonFile.StorageKey, chapter.JsonFile.FileName, chapter.JsonFile.ContentType)
		if err != nil {
			return nil, err
		}
		chapter.JsonFile.FileURL = url
		chapter.JsonFile.Size = int64(len(body))
		if err := s.fileRepo.Save(chapter.JsonFile); err != nil {
			return nil, err
		}
	}
	item.Status = "APPROVED"
	item.RejectionReason = ""
	if err := s.repo.Save(item); err != nil {
		return nil, err
	}
	updated, _ := s.repo.FindByID(item.ID)
	out := s.withDetails(updated)
	return &out, nil
}

func (s *CorrectionRequestService) Reject(id uuid.UUID, reason string) (*dto.CorrectionRequestWithDetailsDTO, error) {
	item, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if item.Status != "PENDING" {
		return nil, errors.New("only pending corrections can be rejected")
	}
	item.Status = "REJECTED"
	item.RejectionReason = reason
	if err := s.repo.Save(item); err != nil {
		return nil, err
	}
	updated, _ := s.repo.FindByID(item.ID)
	out := s.withDetails(updated)
	return &out, nil
}

type RoleApprovalService struct {
	repo     *repository.RoleApprovalRequestRepository
	userRepo *repository.UserRepository
	roleRepo *repository.RoleRepository
}

func NewRoleApprovalService(repo *repository.RoleApprovalRequestRepository, userRepo *repository.UserRepository, roleRepo *repository.RoleRepository) *RoleApprovalService {
	return &RoleApprovalService{repo: repo, userRepo: userRepo, roleRepo: roleRepo}
}

func mapRoleApproval(item *model.RoleApprovalRequest) dto.RoleApprovalDTO {
	out := dto.RoleApprovalDTO{
		ID:              item.ID,
		Status:          item.Status,
		CreatedAt:       item.CreatedAt,
		UpdatedAt:       item.UpdatedAt,
		ProcessedBy:     item.ProcessedBy,
		RejectionReason: item.RejectionReason,
	}
	if item.User != nil {
		out.UserID = item.User.ID
		out.Username = item.User.Username
	} else {
		out.UserID = item.UserID
	}
	if item.RequestedRole != nil {
		out.RequestedRole = string(item.RequestedRole.Name)
	}
	return out
}

func (s *RoleApprovalService) Create(userID uuid.UUID, req dto.RoleRequestDTO) (*dto.RoleApprovalDTO, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, err
	}
	role, err := s.roleRepo.FindByName(model.ERole(strings.ToUpper(req.RequestedRole)))
	if err != nil {
		return nil, err
	}
	if hasRole(user, role.Name) {
		return nil, errors.New("you already have this role")
	}
	existing, err := s.repo.FindPendingByUserAndRole(userID, role.ID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("you already have a pending request for this role")
	}
	item := &model.RoleApprovalRequest{
		UserID:          userID,
		User:            user,
		RequestedRoleID: role.ID,
		RequestedRole:   role,
		Status:          "PENDING",
		Reason:          req.Reason,
	}
	if err := s.repo.Save(item); err != nil {
		return nil, err
	}
	out := mapRoleApproval(item)
	return &out, nil
}

func (s *RoleApprovalService) Approve(id uuid.UUID, adminUsername string) (*dto.RoleApprovalDTO, error) {
	item, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if item.Status != "PENDING" {
		return nil, errors.New("request is not pending")
	}
	user, err := s.userRepo.FindByID(item.UserID)
	if err != nil {
		return nil, err
	}
	roles := append([]model.Role{}, user.Roles...)
	already := false
	for _, role := range roles {
		if item.RequestedRole != nil && role.ID == item.RequestedRole.ID {
			already = true
			break
		}
	}
	if !already && item.RequestedRole != nil {
		roles = append(roles, *item.RequestedRole)
		if err := s.userRepo.UpdateRoles(user, roles); err != nil {
			return nil, err
		}
	}
	item.Status = "APPROVED"
	item.ProcessedBy = adminUsername
	if err := s.repo.Save(item); err != nil {
		return nil, err
	}
	out := mapRoleApproval(item)
	return &out, nil
}

func (s *RoleApprovalService) Reject(id uuid.UUID, adminUsername, reason string) (*dto.RoleApprovalDTO, error) {
	item, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if item.Status != "PENDING" {
		return nil, errors.New("request is not pending")
	}
	item.Status = "REJECTED"
	item.ProcessedBy = adminUsername
	item.RejectionReason = reason
	if err := s.repo.Save(item); err != nil {
		return nil, err
	}
	out := mapRoleApproval(item)
	return &out, nil
}

func (s *RoleApprovalService) GetPending(page, size int, orderBy, dir string) (*resp.PageResponse[dto.RoleApprovalDTO], error) {
	items, total, err := s.repo.FindByStatus("PENDING", page*size, size, orderBy, dir)
	if err != nil {
		return nil, err
	}
	out := make([]dto.RoleApprovalDTO, 0, len(items))
	for i := range items {
		out = append(out, mapRoleApproval(&items[i]))
	}
	return toPage(out, total, page, size), nil
}

func (s *RoleApprovalService) GetByUser(userID uuid.UUID, page, size int, orderBy, dir string) (*resp.PageResponse[dto.RoleApprovalDTO], error) {
	items, total, err := s.repo.FindByUser(userID, page*size, size, orderBy, dir)
	if err != nil {
		return nil, err
	}
	out := make([]dto.RoleApprovalDTO, 0, len(items))
	for i := range items {
		out = append(out, mapRoleApproval(&items[i]))
	}
	return toPage(out, total, page, size), nil
}

func overwriteStoredJSON(store storage.Provider, key, fileName, contentType string, payload chapterContent) (string, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	return store.UploadWithKey(bytes.Clone(body), key, fileName, contentType)
}

func checkReportOwnership(item *dto.ReportDTO, userID uuid.UUID) bool {
	return item != nil && item.Reporter != nil && item.Reporter.ID == userID
}

func formatCorrectionApprovalMessage(item *model.CorrectionRequest) string {
	return fmt.Sprintf("Correction %s for chapter %d", item.ID.String(), item.ChapterNumber)
}

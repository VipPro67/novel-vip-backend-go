package handler

import (
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/dto"
	"github.com/vippro67/novel-vip-backend-go/internal/middleware"
	"github.com/vippro67/novel-vip-backend-go/internal/model"
	"github.com/vippro67/novel-vip-backend-go/internal/repository"
	"github.com/vippro67/novel-vip-backend-go/internal/service"
	resp "github.com/vippro67/novel-vip-backend-go/pkg/response"
)

type FileHandler struct{ svc *service.FileService }

func NewFileHandler(svc *service.FileService) *FileHandler { return &FileHandler{svc: svc} }

func (h *FileHandler) Upload(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "File is required")
		return
	}
	src, err := file.Open()
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, "Failed to open file")
		return
	}
	defer src.Close()
	body, err := io.ReadAll(src)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, "Failed to read file")
		return
	}
	data, err := h.svc.Upload(body, file.Filename, file.Header.Get("Content-Type"), c.PostForm("type"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	resp.OK(c, "File uploaded successfully", data)
}

func (h *FileHandler) UploadMany(c *gin.Context) {
	form, err := c.MultipartForm()
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid multipart request")
		return
	}
	files := form.File["files"]
	inputs := make([]service.UploadFileInput, 0, len(files))
	for _, file := range files {
		src, err := file.Open()
		if err != nil {
			resp.Fail(c, http.StatusInternalServerError, "Failed to open uploaded file")
			return
		}
		body, err := io.ReadAll(src)
		src.Close()
		if err != nil {
			resp.Fail(c, http.StatusInternalServerError, "Failed to read uploaded file")
			return
		}
		inputs = append(inputs, service.UploadFileInput{
			Data:        body,
			FileName:    file.Filename,
			ContentType: file.Header.Get("Content-Type"),
		})
	}
	data, err := h.svc.UploadMany(inputs, c.PostForm("type"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	resp.OK(c, "Files uploaded successfully", data)
}

func (h *FileHandler) Download(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid file ID")
		return
	}
	meta, body, err := h.svc.Download(id)
	if err != nil {
		resp.Fail(c, http.StatusNotFound, "File not found")
		return
	}
	c.Header("Content-Type", meta.ContentType)
	c.Header("Content-Disposition", `attachment; filename="`+meta.FileName+`"`)
	c.Data(http.StatusOK, meta.ContentType, body)
}

func (h *FileHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid file ID")
		return
	}
	if err := h.svc.Delete(id); err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	resp.OK[any](c, "File deleted successfully", nil)
}

func (h *FileHandler) GetMetadata(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid file ID")
		return
	}
	data, err := h.svc.GetMetadata(id)
	if err != nil {
		resp.Fail(c, http.StatusNotFound, "File not found")
		return
	}
	resp.OK(c, "File metadata retrieved successfully", data)
}

func (h *FileHandler) UpdateMetadata(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid file ID")
		return
	}
	var req dto.FileMetadataUpdateDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	data, err := h.svc.UpdateMetadata(id, req)
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	resp.OK(c, "File metadata updated successfully", data)
}

type NovelSourceHandler struct {
	svc     *service.NovelSourceService
	jobRepo *repository.SystemJobRepository
}

func NewNovelSourceHandler(svc *service.NovelSourceService, jobRepo *repository.SystemJobRepository) *NovelSourceHandler {
	return &NovelSourceHandler{svc: svc, jobRepo: jobRepo}
}

func (h *NovelSourceHandler) Create(c *gin.Context) {
	var req dto.CreateNovelSourceDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	data, err := h.svc.Create(req)
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	resp.OK(c, "Novel source created successfully", data)
}

func (h *NovelSourceHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid novel source ID")
		return
	}
	var req dto.UpdateNovelSourceDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	data, err := h.svc.Update(id, req)
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	resp.OK(c, "Novel source updated successfully", data)
}

func (h *NovelSourceHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid novel source ID")
		return
	}
	data, err := h.svc.GetByID(id)
	if err != nil {
		resp.Fail(c, http.StatusNotFound, "Novel source not found")
		return
	}
	resp.OK(c, "Novel source retrieved successfully", data)
}

func (h *NovelSourceHandler) GetByNovelID(c *gin.Context) {
	novelID, err := uuid.Parse(c.Param("novelId"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid novel ID")
		return
	}
	data, err := h.svc.GetByNovelID(novelID)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Novel sources retrieved successfully", data)
}

func (h *NovelSourceHandler) GetAll(c *gin.Context) {
	data, err := h.svc.GetAll()
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Novel sources retrieved successfully", data)
}

func (h *NovelSourceHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid novel source ID")
		return
	}
	if err := h.svc.Delete(id); err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	resp.OK[any](c, "Novel source deleted successfully", nil)
}

func (h *NovelSourceHandler) TriggerSync(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid novel source ID")
		return
	}
	source, err := h.svc.GetByID(id)
	if err != nil {
		resp.Fail(c, http.StatusNotFound, "Novel source not found")
		return
	}
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}
	job := &model.SystemJob{
		Type:          model.SystemJobTypeNovelSync,
		Status:        model.SystemJobStatusQueued,
		UserID:        userID,
		NovelID:       &source.NovelID,
		StatusMessage: "Queued for import",
	}
	if err := h.jobRepo.Save(job); err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Sync job queued successfully", job.ID)
}

func (h *NovelSourceHandler) QuickImport(c *gin.Context) {
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}
	var req dto.CreateNovelSourceDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	source, err := h.svc.Create(req)
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	job := &model.SystemJob{
		Type:          model.SystemJobTypeNovelSync,
		Status:        model.SystemJobStatusQueued,
		UserID:        userID,
		NovelID:       &source.NovelID,
		StatusMessage: "Queued for initial import",
	}
	if err := h.jobRepo.Save(job); err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Import job queued successfully", job.ID)
}

type VideoSeriesHandler struct{ svc *service.VideoSeriesService }

func NewVideoSeriesHandler(svc *service.VideoSeriesService) *VideoSeriesHandler {
	return &VideoSeriesHandler{svc: svc}
}

func (h *VideoSeriesHandler) Create(c *gin.Context) {
	var req dto.CreateVideoSeriesDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	data, err := h.svc.Create(req)
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	resp.OK(c, "Video series created successfully", data)
}

func (h *VideoSeriesHandler) GetAll(c *gin.Context) {
	page, size, orderBy, dir := pagingParams(c)
	data, err := h.svc.GetList(c.Query("search"), page, size, orderBy, dir)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Video series retrieved successfully", data)
}

func (h *VideoSeriesHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid video series ID")
		return
	}
	data, err := h.svc.GetByID(id)
	if err != nil {
		resp.Fail(c, http.StatusNotFound, "Video series not found")
		return
	}
	resp.OK(c, "Video series retrieved successfully", data)
}

func (h *VideoSeriesHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid video series ID")
		return
	}
	var req dto.UpdateVideoSeriesDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	data, err := h.svc.Update(id, req)
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	resp.OK(c, "Video series updated successfully", data)
}

func (h *VideoSeriesHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid video series ID")
		return
	}
	if err := h.svc.Delete(id); err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	resp.OK[any](c, "Video series deleted successfully", nil)
}

type VideoHandler struct{ svc *service.VideoService }

func NewVideoHandler(svc *service.VideoService) *VideoHandler { return &VideoHandler{svc: svc} }

func (h *VideoHandler) Create(c *gin.Context) {
	var req dto.CreateVideoDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	data, err := h.svc.Create(req)
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	resp.OK(c, "Video created successfully", data)
}

func (h *VideoHandler) GetAll(c *gin.Context) {
	page, size, orderBy, dir := pagingParams(c)
	data, err := h.svc.GetList(c.Query("search"), page, size, orderBy, dir)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Videos retrieved successfully", data)
}

func (h *VideoHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid video ID")
		return
	}
	data, err := h.svc.GetByID(id)
	if err != nil {
		resp.Fail(c, http.StatusNotFound, "Video not found")
		return
	}
	resp.OK(c, "Video retrieved successfully", data)
}

func (h *VideoHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid video ID")
		return
	}
	var req dto.UpdateVideoDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	data, err := h.svc.Update(id, req)
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	resp.OK(c, "Video updated successfully", data)
}

func (h *VideoHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid video ID")
		return
	}
	if err := h.svc.Delete(id); err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	resp.OK[any](c, "Video deleted successfully", nil)
}

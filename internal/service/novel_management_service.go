package service

import (
	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/dto"
	"github.com/vippro67/novel-vip-backend-go/internal/model"
	"github.com/vippro67/novel-vip-backend-go/internal/repository"
	"github.com/vippro67/novel-vip-backend-go/internal/util"
)

type NovelManagementService struct {
	categoryRepo *repository.CategoryRepository
	genreRepo    *repository.GenreRepository
	tagRepo      *repository.TagRepository
}

func NewNovelManagementService(
	categoryRepo *repository.CategoryRepository,
	genreRepo *repository.GenreRepository,
	tagRepo *repository.TagRepository,
) *NovelManagementService {
	return &NovelManagementService{
		categoryRepo: categoryRepo,
		genreRepo:    genreRepo,
		tagRepo:      tagRepo,
	}
}

func (s *NovelManagementService) GetAllCategories() ([]dto.CategoryDTO, error) {
	categories, err := s.categoryRepo.FindAll()
	if err != nil {
		return nil, err
	}

	result := make([]dto.CategoryDTO, 0, len(categories))
	for _, category := range categories {
		result = append(result, dto.CategoryDTO{
			ID:          category.ID,
			Name:        category.Name,
			Description: category.Description,
		})
	}
	return result, nil
}

func (s *NovelManagementService) CreateCategory(req dto.CategoryDTO) (*dto.CategoryDTO, error) {
	category := &model.Category{
		Name:        req.Name,
		Description: req.Description,
		Slug:        util.Slugify(req.Name),
	}
	if err := s.categoryRepo.Save(category); err != nil {
		return nil, err
	}
	return &dto.CategoryDTO{
		ID:          category.ID,
		Name:        category.Name,
		Description: category.Description,
	}, nil
}

func (s *NovelManagementService) UpdateCategory(id uuid.UUID, req dto.CategoryDTO) (*dto.CategoryDTO, error) {
	category, err := s.categoryRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	category.Name = req.Name
	category.Description = req.Description
	category.Slug = util.Slugify(req.Name)
	if err := s.categoryRepo.Save(category); err != nil {
		return nil, err
	}
	return &dto.CategoryDTO{
		ID:          category.ID,
		Name:        category.Name,
		Description: category.Description,
	}, nil
}

func (s *NovelManagementService) DeleteCategory(id uuid.UUID) error {
	category, err := s.categoryRepo.FindByID(id)
	if err != nil {
		return err
	}
	return s.categoryRepo.Delete(category)
}

func (s *NovelManagementService) GetAllGenres() ([]dto.GenreDTO, error) {
	genres, err := s.genreRepo.FindAll()
	if err != nil {
		return nil, err
	}

	result := make([]dto.GenreDTO, 0, len(genres))
	for _, genre := range genres {
		result = append(result, dto.GenreDTO{
			ID:          genre.ID,
			Name:        genre.Name,
			Description: genre.Description,
		})
	}
	return result, nil
}

func (s *NovelManagementService) CreateGenre(req dto.GenreDTO) (*dto.GenreDTO, error) {
	genre := &model.Genre{
		Name:        req.Name,
		Description: req.Description,
		Slug:        util.Slugify(req.Name),
	}
	if err := s.genreRepo.Save(genre); err != nil {
		return nil, err
	}
	return &dto.GenreDTO{
		ID:          genre.ID,
		Name:        genre.Name,
		Description: genre.Description,
	}, nil
}

func (s *NovelManagementService) UpdateGenre(id uuid.UUID, req dto.GenreDTO) (*dto.GenreDTO, error) {
	genre, err := s.genreRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	genre.Name = req.Name
	genre.Description = req.Description
	genre.Slug = util.Slugify(req.Name)
	if err := s.genreRepo.Save(genre); err != nil {
		return nil, err
	}
	return &dto.GenreDTO{
		ID:          genre.ID,
		Name:        genre.Name,
		Description: genre.Description,
	}, nil
}

func (s *NovelManagementService) DeleteGenre(id uuid.UUID) error {
	genre, err := s.genreRepo.FindByID(id)
	if err != nil {
		return err
	}
	return s.genreRepo.Delete(genre)
}

func (s *NovelManagementService) GetAllTags() ([]dto.TagDTO, error) {
	tags, err := s.tagRepo.FindAll()
	if err != nil {
		return nil, err
	}

	result := make([]dto.TagDTO, 0, len(tags))
	for _, tag := range tags {
		result = append(result, dto.TagDTO{
			ID:          tag.ID,
			Name:        tag.Name,
			Description: tag.Description,
		})
	}
	return result, nil
}

func (s *NovelManagementService) CreateTag(req dto.TagDTO) (*dto.TagDTO, error) {
	tag := &model.Tag{
		Name:        req.Name,
		Description: req.Description,
		Slug:        util.Slugify(req.Name),
	}
	if err := s.tagRepo.Save(tag); err != nil {
		return nil, err
	}
	return &dto.TagDTO{
		ID:          tag.ID,
		Name:        tag.Name,
		Description: tag.Description,
	}, nil
}

func (s *NovelManagementService) UpdateTag(id uuid.UUID, req dto.TagDTO) (*dto.TagDTO, error) {
	tag, err := s.tagRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	tag.Name = req.Name
	tag.Description = req.Description
	tag.Slug = util.Slugify(req.Name)
	if err := s.tagRepo.Save(tag); err != nil {
		return nil, err
	}
	return &dto.TagDTO{
		ID:          tag.ID,
		Name:        tag.Name,
		Description: tag.Description,
	}, nil
}

func (s *NovelManagementService) DeleteTag(id uuid.UUID) error {
	tag, err := s.tagRepo.FindByID(id)
	if err != nil {
		return err
	}
	return s.tagRepo.Delete(tag)
}

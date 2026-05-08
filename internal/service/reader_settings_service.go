package service

import (
	"errors"

	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/dto"
	"github.com/vippro67/novel-vip-backend-go/internal/model"
	"github.com/vippro67/novel-vip-backend-go/internal/repository"
	"gorm.io/gorm"
)

type ReaderSettingsService interface {
	GetUserSettings(userID uuid.UUID) (*dto.ReaderSettingsDTO, error)
	UpdateSettings(userID uuid.UUID, req dto.ReaderSettingsUpdateDTO) (*dto.ReaderSettingsDTO, error)
	ResetSettings(userID uuid.UUID) (*dto.ReaderSettingsDTO, error)
	GetFontOptions() []string
	GetThemeOptions() []string
	ApplyTheme(userID uuid.UUID, theme string) (*dto.ReaderSettingsDTO, error)
}

type readerSettingsService struct {
	repo *repository.ReaderSettingsRepository
}

func NewReaderSettingsService(repo *repository.ReaderSettingsRepository) ReaderSettingsService {
	return &readerSettingsService{repo}
}

func mapReaderSettings(s *model.ReaderSettings) dto.ReaderSettingsDTO {
	if s == nil {
		return dto.ReaderSettingsDTO{}
	}
	return dto.ReaderSettingsDTO{
		FontSize:         s.FontSize,
		FontFamily:       s.FontFamily,
		Theme:            s.Theme,
		LineHeight:       s.LineHeight,
		TextAlign:        s.TextAlign,
		PageWidth:        s.PageWidth,
		ShowChapterTitle: s.ShowChapterTitle,
	}
}

func (s *readerSettingsService) GetUserSettings(userID uuid.UUID) (*dto.ReaderSettingsDTO, error) {
	settings, err := s.repo.FindByUser(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Return default settings
			defaultSettings := &model.ReaderSettings{
				UserID:           userID,
				FontSize:         16,
				FontFamily:       "serif",
				Theme:            "light",
				LineHeight:       1.6,
				TextAlign:        "left",
				PageWidth:        800,
				ShowChapterTitle: true,
			}
			err = s.repo.Save(defaultSettings)
			if err != nil {
				return nil, err
			}
			d := mapReaderSettings(defaultSettings)
			return &d, nil
		}
		return nil, err
	}
	d := mapReaderSettings(settings)
	return &d, nil
}

func (s *readerSettingsService) UpdateSettings(userID uuid.UUID, req dto.ReaderSettingsUpdateDTO) (*dto.ReaderSettingsDTO, error) {
	settings, err := s.repo.FindByUser(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			settings = &model.ReaderSettings{UserID: userID}
		} else {
			return nil, err
		}
	}

	if req.FontSize != nil {
		settings.FontSize = *req.FontSize
	}
	if req.FontFamily != nil {
		settings.FontFamily = *req.FontFamily
	}
	if req.Theme != nil {
		settings.Theme = *req.Theme
	}
	if req.LineHeight != nil {
		settings.LineHeight = *req.LineHeight
	}
	if req.TextAlign != nil {
		settings.TextAlign = *req.TextAlign
	}
	if req.PageWidth != nil {
		settings.PageWidth = *req.PageWidth
	}
	if req.ShowChapterTitle != nil {
		settings.ShowChapterTitle = *req.ShowChapterTitle
	}

	if err := s.repo.Save(settings); err != nil {
		return nil, err
	}
	d := mapReaderSettings(settings)
	return &d, nil
}

func (s *readerSettingsService) ResetSettings(userID uuid.UUID) (*dto.ReaderSettingsDTO, error) {
	settings, err := s.repo.FindByUser(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			settings = &model.ReaderSettings{UserID: userID}
		} else {
			return nil, err
		}
	}

	settings.FontSize = 16
	settings.FontFamily = "serif"
	settings.Theme = "light"
	settings.LineHeight = 1.6
	settings.TextAlign = "left"
	settings.PageWidth = 800
	settings.ShowChapterTitle = true

	if err := s.repo.Save(settings); err != nil {
		return nil, err
	}
	d := mapReaderSettings(settings)
	return &d, nil
}

func (s *readerSettingsService) GetFontOptions() []string {
	return []string{"serif", "sans-serif", "monospace"}
}

func (s *readerSettingsService) GetThemeOptions() []string {
	return []string{"light", "dark", "sepia"}
}

func (s *readerSettingsService) ApplyTheme(userID uuid.UUID, theme string) (*dto.ReaderSettingsDTO, error) {
	valid := false
	for _, t := range s.GetThemeOptions() {
		if t == theme {
			valid = true
			break
		}
	}
	if !valid {
		return nil, errors.New("invalid theme")
	}

	themePtr := &theme
	return s.UpdateSettings(userID, dto.ReaderSettingsUpdateDTO{Theme: themePtr})
}

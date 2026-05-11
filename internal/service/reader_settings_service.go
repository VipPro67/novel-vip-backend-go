package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/cache"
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
	repo  *repository.ReaderSettingsRepository
	cache cache.Cache
}

func NewReaderSettingsService(repo *repository.ReaderSettingsRepository, cacheClient cache.Cache) ReaderSettingsService {
	return &readerSettingsService{repo: repo, cache: cacheClient}
}

func mapReaderSettings(s *model.ReaderSettings) dto.ReaderSettingsDTO {
	if s == nil {
		return dto.ReaderSettingsDTO{}
	}
	return dto.ReaderSettingsDTO{
		ID:                   s.ID,
		UserID:               s.UserID,
		FontSize:             s.FontSize,
		FontFamily:           s.FontFamily,
		LineHeight:           s.LineHeight,
		Theme:                s.Theme,
		MarginSize:           s.MarginSize,
		ParagraphSpacing:     s.ParagraphSpacing,
		AutoScroll:           s.AutoScroll,
		AutoScrollSpeed:      s.AutoScrollSpeed,
		KeepScreenOn:         s.KeepScreenOn,
		ShowProgress:         s.ShowProgress,
		ShowChapterTitle:     s.ShowChapterTitle,
		ShowTime:             s.ShowTime,
		ShowBattery:          s.ShowBattery,
		TextColor:            s.TextColor,
		BackgroundColor:      s.BackgroundColor,
		AudioEnabled:         s.AudioEnabled,
		AudioAutoNextChapter: s.AudioAutoNextChapter,
		AudioSpeed:           s.AudioSpeed,
		CorrectionEnabled:    s.CorrectionEnabled,
		CreatedAt:            s.CreatedAt,
		UpdatedAt:            s.UpdatedAt,
	}
}

func (s *readerSettingsService) GetUserSettings(userID uuid.UUID) (*dto.ReaderSettingsDTO, error) {
	cacheKey := fmt.Sprintf("reader_settings:user:%s", userID.String())
	if s.cache != nil {
		var cached dto.ReaderSettingsDTO
		if found, err := s.cache.Get(context.Background(), cacheKey, &cached); err == nil && found {
			return &cached, nil
		}
	}

	settings, err := s.repo.FindByUser(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Return default settings
			defaultSettings := &model.ReaderSettings{
				UserID:               userID,
				FontSize:             16,
				FontFamily:           "Arial",
				Theme:                "light",
				LineHeight:           1.5,
				MarginSize:           20,
				ParagraphSpacing:     10,
				AutoScroll:           false,
				AutoScrollSpeed:      1,
				KeepScreenOn:         true,
				ShowProgress:         true,
				ShowChapterTitle:     true,
				ShowTime:             true,
				ShowBattery:          true,
				TextColor:            "#000000",
				BackgroundColor:      "#FFFFFF",
				AudioEnabled:         false,
				AudioAutoNextChapter: false,
				AudioSpeed:           1.0,
				CorrectionEnabled:    false,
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
	if s.cache != nil {
		_ = s.cache.Set(context.Background(), cacheKey, d, 10*time.Minute)
	}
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
	if req.MarginSize != nil {
		settings.MarginSize = *req.MarginSize
	}
	if req.ParagraphSpacing != nil {
		settings.ParagraphSpacing = *req.ParagraphSpacing
	}
	if req.AutoScroll != nil {
		settings.AutoScroll = *req.AutoScroll
	}
	if req.AutoScrollSpeed != nil {
		settings.AutoScrollSpeed = *req.AutoScrollSpeed
	}
	if req.KeepScreenOn != nil {
		settings.KeepScreenOn = *req.KeepScreenOn
	}
	if req.ShowProgress != nil {
		settings.ShowProgress = *req.ShowProgress
	}
	if req.ShowChapterTitle != nil {
		settings.ShowChapterTitle = *req.ShowChapterTitle
	}
	if req.ShowTime != nil {
		settings.ShowTime = *req.ShowTime
	}
	if req.ShowBattery != nil {
		settings.ShowBattery = *req.ShowBattery
	}
	if req.TextColor != nil {
		settings.TextColor = *req.TextColor
	}
	if req.BackgroundColor != nil {
		settings.BackgroundColor = *req.BackgroundColor
	}
	if req.AudioEnabled != nil {
		settings.AudioEnabled = *req.AudioEnabled
	}
	if req.AudioAutoNextChapter != nil {
		settings.AudioAutoNextChapter = *req.AudioAutoNextChapter
	}
	if req.AudioSpeed != nil {
		settings.AudioSpeed = *req.AudioSpeed
	}
	if req.CorrectionEnabled != nil {
		settings.CorrectionEnabled = *req.CorrectionEnabled
	}

	if err := s.repo.Save(settings); err != nil {
		return nil, err
	}
	d := mapReaderSettings(settings)
	if s.cache != nil {
		_ = s.cache.Delete(context.Background(), fmt.Sprintf("reader_settings:user:%s", userID.String()))
	}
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
	settings.FontFamily = "Arial"
	settings.Theme = "light"
	settings.LineHeight = 1.5
	settings.MarginSize = 20
	settings.ParagraphSpacing = 10
	settings.AutoScroll = false
	settings.AutoScrollSpeed = 1
	settings.KeepScreenOn = true
	settings.ShowProgress = true
	settings.ShowChapterTitle = true
	settings.ShowTime = true
	settings.ShowBattery = true
	settings.TextColor = "#000000"
	settings.BackgroundColor = "#FFFFFF"
	settings.AudioEnabled = false
	settings.AudioAutoNextChapter = false
	settings.AudioSpeed = 1.0
	settings.CorrectionEnabled = false

	if err := s.repo.Save(settings); err != nil {
		return nil, err
	}
	d := mapReaderSettings(settings)
	if s.cache != nil {
		_ = s.cache.Delete(context.Background(), fmt.Sprintf("reader_settings:user:%s", userID.String()))
	}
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

package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/cache"
	"github.com/vippro67/novel-vip-backend-go/internal/dto"
	"github.com/vippro67/novel-vip-backend-go/internal/model"
	"github.com/vippro67/novel-vip-backend-go/internal/repository"
)

type UserService interface {
	GetAllUsers(page, size int, sortBy, sortDir string) (*dto.UserPageResult, error)
	GetUserProfile(id uuid.UUID) (*dto.UserDTO, error)
	UpdateUserProfile(id uuid.UUID, req dto.UpdateUserRequest) (*dto.UserDTO, error)
	SearchUsers(req dto.UserSearchRequest) (*dto.UserPageResult, error)
	UpdateUserRoles(id uuid.UUID, roles []string) (*dto.UserDTO, error)
	DeleteUser(id uuid.UUID) error
}

type userService struct {
	userRepo *repository.UserRepository
	roleRepo *repository.RoleRepository
	cache    cache.Cache
}

func NewUserService(userRepo *repository.UserRepository, roleRepo *repository.RoleRepository, cacheClient cache.Cache) UserService {
	return &userService{
		userRepo: userRepo,
		roleRepo: roleRepo,
		cache:    cacheClient,
	}
}

func mapUserToDTO(u *model.User) dto.UserDTO {
	roles := make([]string, 0, len(u.Roles))
	for _, r := range u.Roles {
		roles = append(roles, string(r.Name))
	}

	return dto.UserDTO{
		ID:                u.ID,
		Username:          u.Username,
		Email:             u.Email,
		FullName:          u.FullName,
		Avatar:            u.Avatar,
		EmailVerified:     u.EmailVerified,
		Wallet:            u.Wallet,
		CultivationPoints: u.CultivationPoints,
		DisplayRankEffect: u.DisplayRankEffect,
		Roles:             roles,
		CreatedAt:         u.CreatedAt,
	}
}

func (s *userService) GetAllUsers(page, size int, sortBy, sortDir string) (*dto.UserPageResult, error) {
	offset := page * size
	users, total, err := s.userRepo.FindAll(offset, size)
	if err != nil {
		return nil, err
	}

	var content []dto.UserDTO
	for _, u := range users {
		content = append(content, mapUserToDTO(&u))
	}

	totalPages := int(math.Ceil(float64(total) / float64(size)))
	return &dto.UserPageResult{
		Content:       content,
		TotalElements: total,
		TotalPages:    totalPages,
		CurrentPage:   page,
		PageSize:      size,
		HasNext:       page < totalPages-1,
		HasPrevious:   page > 0,
	}, nil
}

func (s *userService) GetUserProfile(id uuid.UUID) (*dto.UserDTO, error) {
	cacheKey := fmt.Sprintf("user:profile:%s", id.String())
	if s.cache != nil {
		var cached dto.UserDTO
		if found, err := s.cache.Get(context.Background(), cacheKey, &cached); err == nil && found {
			return &cached, nil
		}
	}

	u, err := s.userRepo.FindByID(id)
	if err != nil {
		return nil, errors.New("user not found")
	}
	dtoUser := mapUserToDTO(u)
	if s.cache != nil {
		_ = s.cache.Set(context.Background(), cacheKey, dtoUser, 10*time.Minute)
	}
	return &dtoUser, nil
}

func (s *userService) UpdateUserProfile(id uuid.UUID, req dto.UpdateUserRequest) (*dto.UserDTO, error) {
	u, err := s.userRepo.FindByID(id)
	if err != nil {
		return nil, errors.New("user not found")
	}

	if req.FullName != "" {
		u.FullName = req.FullName
	}
	if req.Avatar != "" {
		u.Avatar = req.Avatar
	}

	if err := s.userRepo.Save(u); err != nil {
		return nil, err
	}
	if s.cache != nil {
		_ = s.cache.Delete(context.Background(), fmt.Sprintf("user:profile:%s", id.String()))
	}
	dtoUser := mapUserToDTO(u)
	return &dtoUser, nil
}

func (s *userService) SearchUsers(req dto.UserSearchRequest) (*dto.UserPageResult, error) {
	cacheKey := fmt.Sprintf("users:search:%s:%s:%s:%v:page:%d:size:%d", req.Username, req.Email, req.Role, req.Active, req.Page, req.Size)
	if s.cache != nil {
		var cached dto.UserPageResult
		if found, err := s.cache.Get(context.Background(), cacheKey, &cached); err == nil && found {
			return &cached, nil
		}
	}
	offset := req.Page * req.Size
	users, total, err := s.userRepo.SearchUsers(req.Username, req.Email, req.Role, req.Active, offset, req.Size, req.SortBy, req.SortDir)
	if err != nil {
		return nil, err
	}

	var content []dto.UserDTO
	for _, u := range users {
		content = append(content, mapUserToDTO(&u))
	}

	totalPages := int(math.Ceil(float64(total) / float64(req.Size)))
	result := &dto.UserPageResult{
		Content:       content,
		TotalElements: total,
		TotalPages:    totalPages,
		CurrentPage:   req.Page,
		PageSize:      req.Size,
		HasNext:       req.Page < totalPages-1,
		HasPrevious:   req.Page > 0,
	}
	if s.cache != nil {
		_ = s.cache.Set(context.Background(), cacheKey, result, 10*time.Minute)
	}
	return result, nil
}

func (s *userService) UpdateUserRoles(id uuid.UUID, roles []string) (*dto.UserDTO, error) {
	u, err := s.userRepo.FindByID(id)
	if err != nil {
		return nil, errors.New("user not found")
	}

	var modelRoles []model.Role
	for _, roleName := range roles {
		r, err := s.roleRepo.FindByName(model.ERole(roleName))
		if err == nil {
			modelRoles = append(modelRoles, *r)
		}
	}

	if len(modelRoles) == 0 {
		return nil, errors.New("invalid role data")
	}

	if err := s.userRepo.UpdateRoles(u, modelRoles); err != nil {
		return nil, err
	}

	// Fetch again to get updated roles
	u, _ = s.userRepo.FindByID(id)
	dtoUser := mapUserToDTO(u)
	return &dtoUser, nil
}

func (s *userService) DeleteUser(id uuid.UUID) error {
	u, err := s.userRepo.FindByID(id)
	if err != nil {
		return errors.New("user not found")
	}
	if s.cache != nil {
		_ = s.cache.Delete(context.Background(), fmt.Sprintf("user:profile:%s", id.String()))
		_ = s.cache.DeletePattern(context.Background(), "users:search:*")
	}
	return s.userRepo.Delete(u)
}

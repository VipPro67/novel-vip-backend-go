package repository

import (
	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/model"
	"gorm.io/gorm"
)

type UserRepository struct{ db *gorm.DB }

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db}
}

func (r *UserRepository) FindByID(id uuid.UUID) (*model.User, error) {
	var u model.User
	err := r.db.Preload("Roles").Preload("CurrentRank").First(&u, "id = ?", id).Error
	return &u, err
}

func (r *UserRepository) FindByEmail(email string) (*model.User, error) {
	var u model.User
	err := r.db.Preload("Roles").Where("email = ?", email).First(&u).Error
	return &u, err
}

func (r *UserRepository) FindByUsername(username string) (*model.User, error) {
	var u model.User
	err := r.db.Preload("Roles").Where("username = ?", username).First(&u).Error
	return &u, err
}

func (r *UserRepository) FindByEmailVerificationToken(token string) (*model.User, error) {
	var u model.User
	err := r.db.Where("email_verification_token = ?", token).First(&u).Error
	return &u, err
}

func (r *UserRepository) ExistsByUsername(username string) bool {
	var count int64
	r.db.Model(&model.User{}).Where("username = ?", username).Count(&count)
	return count > 0
}

func (r *UserRepository) ExistsByEmail(email string) bool {
	var count int64
	r.db.Model(&model.User{}).Where("email = ?", email).Count(&count)
	return count > 0
}

func (r *UserRepository) Save(u *model.User) error {
	return r.db.Save(u).Error
}

func (r *UserRepository) Delete(u *model.User) error {
	return r.db.Delete(u).Error
}

func (r *UserRepository) Count() int64 {
	var count int64
	r.db.Model(&model.User{}).Count(&count)
	return count
}

func (r *UserRepository) CountCreatedAfter(t interface{}) int64 {
	var count int64
	r.db.Model(&model.User{}).Where("created_at > ?", t).Count(&count)
	return count
}

func (r *UserRepository) FindAll(offset, limit int) ([]model.User, int64, error) {
	var users []model.User
	var total int64
	r.db.Model(&model.User{}).Count(&total)
	err := r.db.Preload("Roles").Offset(offset).Limit(limit).Find(&users).Error
	return users, total, err
}

func (r *UserRepository) SearchUsers(username, email, role string, active *bool, offset, limit int, sortBy, sortDir string) ([]model.User, int64, error) {
	var users []model.User
	var total int64

	query := r.db.Model(&model.User{})

	if username != "" {
		query = query.Where("username ILIKE ?", "%"+username+"%")
	}
	if email != "" {
		query = query.Where("email ILIKE ?", "%"+email+"%")
	}
	if active != nil {
		query = query.Where("email_verified = ?", *active)
	}
	if role != "" {
		query = query.Joins("JOIN user_roles ON user_roles.user_id = users.id").
			Joins("JOIN roles ON roles.id = user_roles.role_id").
			Where("roles.name = ?", role)
	}

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	if sortBy == "" {
		sortBy = "id"
	}
	if sortDir == "" {
		sortDir = "asc"
	}
	order := sortBy + " " + sortDir

	err = query.Preload("Roles").Order(order).Offset(offset).Limit(limit).Find(&users).Error
	return users, total, err
}

func (r *UserRepository) UpdateRoles(u *model.User, roles []model.Role) error {
	return r.db.Model(u).Association("Roles").Replace(roles)
}

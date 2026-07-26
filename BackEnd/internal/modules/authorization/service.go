package authorization

import (
	"context"
	"errors"

	"web_doscom/internal/modules/authorization/entity"

	"gorm.io/gorm"
)

var ErrPermissionDenied = errors.New("permission denied")

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

func (s *Service) FindRoleByID(ctx context.Context, roleID int) (*entity.Role, error) {
	var role entity.Role
	if err := s.db.WithContext(ctx).First(&role, roleID).Error; err != nil {
		return nil, err
	}

	return &role, nil
}

func (s *Service) FindRoleByKey(ctx context.Context, roleKey string) (*entity.Role, error) {
	var role entity.Role
	if err := s.db.WithContext(ctx).Where("key = ?", roleKey).First(&role).Error; err != nil {
		return nil, err
	}

	return &role, nil
}

func (s *Service) RoleHasPermission(ctx context.Context, roleID int, permissionKey string) (bool, error) {
	var count int64
	err := s.db.WithContext(ctx).
		Table("role_permissions AS rp").
		Joins("JOIN permissions AS p ON p.id = rp.permission_id").
		Where("rp.role_id = ? AND p.key = ?", roleID, permissionKey).
		Count(&count).
		Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (s *Service) Authorize(ctx context.Context, roleID int, permissionKey string) error {
	allowed, err := s.RoleHasPermission(ctx, roleID, permissionKey)
	if err != nil {
		return err
	}
	if !allowed {
		return ErrPermissionDenied
	}

	return nil
}

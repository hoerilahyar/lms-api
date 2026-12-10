package role

import (
	"errors"
	"strings"

	"gorm.io/gorm"
)

var (
	ErrRoleNotFound       = errors.New("role not found")
	ErrRoleCodeExists     = errors.New("role code already registered")
	ErrPermissionNotFound = errors.New("one or more permissions not found")
	ErrSystemRole         = errors.New("system role cannot be deleted")
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(req CreateRoleRequest) (*RoleResponse, error) {
	code := strings.ToLower(strings.TrimSpace(req.Code))

	exists, err := s.repo.ExistsByCode(code)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrRoleCodeExists
	}

	permissions, err := s.repo.FindPermissionsByIDs(req.PermissionIDs)
	if err != nil {
		return nil, err
	}

	if len(permissions) != len(uniqueIDs(req.PermissionIDs)) {
		return nil, ErrPermissionNotFound
	}

	item := Role{
		Name:        strings.TrimSpace(req.Name),
		Code:        code,
		Description: strings.TrimSpace(req.Description),
		IsSystem:    false,
		Permissions: permissions,
	}

	if err := s.repo.Create(&item); err != nil {
		return nil, err
	}

	result := ToRoleResponse(item)
	return &result, nil
}

func (s *Service) GetAll() ([]RoleResponse, error) {
	items, err := s.repo.FindAll()
	if err != nil {
		return nil, err
	}

	result := make([]RoleResponse, 0, len(items))

	for _, item := range items {
		result = append(result, ToRoleResponse(item))
	}

	return result, nil
}

func (s *Service) GetByID(id uint64) (*RoleResponse, error) {
	item, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrRoleNotFound
		}
		return nil, err
	}

	result := ToRoleResponse(*item)
	return &result, nil
}

func (s *Service) Update(
	id uint64,
	req UpdateRoleRequest,
) (*RoleResponse, error) {
	item, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrRoleNotFound
		}
		return nil, err
	}

	permissions, err := s.repo.FindPermissionsByIDs(req.PermissionIDs)
	if err != nil {
		return nil, err
	}

	if len(permissions) != len(uniqueIDs(req.PermissionIDs)) {
		return nil, ErrPermissionNotFound
	}

	item.Name = strings.TrimSpace(req.Name)
	item.Description = strings.TrimSpace(req.Description)

	err = s.repo.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(item).Error; err != nil {
			return err
		}

		return tx.Model(item).
			Association("Permissions").
			Replace(permissions)
	})

	if err != nil {
		return nil, err
	}

	updated, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	result := ToRoleResponse(*updated)
	return &result, nil
}

func (s *Service) Delete(id uint64) error {
	item, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrRoleNotFound
		}
		return err
	}

	if item.IsSystem {
		return ErrSystemRole
	}

	return s.repo.Delete(id)
}

func uniqueIDs(ids []uint64) []uint64 {
	seen := make(map[uint64]struct{}, len(ids))
	result := make([]uint64, 0, len(ids))

	for _, id := range ids {
		if _, exists := seen[id]; exists {
			continue
		}

		seen[id] = struct{}{}
		result = append(result, id)
	}

	return result
}

package role

import (
	"errors"
	"slices"
	"strings"

	"gorm.io/gorm"

	"github.com/hoerilahyar/lms-api/internal/modules/permission"
	"github.com/hoerilahyar/lms-api/pkg/apperror"
)

var (
	ErrRoleNotFound       = apperror.ErrRoleNotFound
	ErrRoleCodeExists     = apperror.ErrDuplicate.WithMessage("Role code already exists")
	ErrPermissionNotFound = apperror.ErrBadRequest.WithMessage("One or more permissions not found")
	ErrSystemRole         = apperror.ErrForbidden.WithMessage("System role cannot be deleted")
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

	permissions, err := s.findPermissions(req.PermissionIDs)
	if err != nil {
		return nil, err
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

	// Any permission_ids not included in the request mean those permissions remain unchanged.
	var permissions []permission.Permission
	if req.PermissionIDs != nil {
		if permissions, err = s.findPermissions(*req.PermissionIDs); err != nil {
			return nil, err
		}
	}

	item.Name = strings.TrimSpace(req.Name)
	item.Description = strings.TrimSpace(req.Description)

	if err := s.repo.Update(item, req.PermissionIDs != nil, permissions); err != nil {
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

// findPermissions ensuring that all IDs actually exist.
func (s *Service) findPermissions(ids []uint64) ([]permission.Permission, error) {
	unique := slices.Compact(slices.Sorted(slices.Values(ids)))

	permissions, err := s.repo.FindPermissionsByIDs(unique)
	if err != nil {
		return nil, err
	}
	if len(permissions) != len(unique) {
		return nil, ErrPermissionNotFound
	}

	return permissions, nil
}

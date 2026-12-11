package role_permission

import (
	"github.com/hoerilahyar/lms-api/pkg/apperror"
)

var (
	ErrAlreadyAssigned    = apperror.ErrDuplicate.WithMessage("Permission already assigned to role")
	ErrAssignmentNotFound = apperror.ErrNotFound.WithMessage("Role permission assignment not found")
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Assign(roleID, permissionID uint64) (*RolePermissionResponse, error) {
	exists, err := s.repo.RoleExists(roleID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, apperror.ErrRoleNotFound
	}

	exists, err = s.repo.PermissionExists(permissionID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, apperror.ErrPermissionNotFound
	}

	assigned, err := s.repo.Assign(roleID, permissionID)
	if err != nil {
		return nil, err
	}
	if !assigned {
		return nil, ErrAlreadyAssigned
	}

	return &RolePermissionResponse{
		RoleID:       roleID,
		PermissionID: permissionID,
		Message:      "Permission assigned successfully",
	}, nil
}

func (s *Service) Revoke(roleID, permissionID uint64) (*RolePermissionResponse, error) {
	revoked, err := s.repo.Revoke(roleID, permissionID)
	if err != nil {
		return nil, err
	}
	if !revoked {
		return nil, ErrAssignmentNotFound
	}

	return &RolePermissionResponse{
		RoleID:       roleID,
		PermissionID: permissionID,
		Message:      "Permission revoked successfully",
	}, nil
}

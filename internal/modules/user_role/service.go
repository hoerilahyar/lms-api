package user_role

import (
	"github.com/hoerilahyar/lms-api/pkg/apperror"
)

var (
	ErrRoleNotFound       = apperror.ErrBadRequest.WithMessage("One or more roles not found")
	ErrAssignmentNotFound = apperror.ErrNotFound.WithMessage("User role assignment not found")
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(userID uint64) (*Response, error) {
	if err := s.ensureUser(userID); err != nil {
		return nil, err
	}

	roles, err := s.repo.List(userID)
	if err != nil {
		return nil, err
	}

	result := &Response{UserID: userID, Roles: make([]RoleDTO, 0, len(roles))}
	for _, item := range roles {
		result.Roles = append(result.Roles, RoleDTO{
			ID:          item.ID,
			Name:        item.Name,
			Code:        item.Code,
			Description: item.Description,
		})
	}

	return result, nil
}

func (s *Service) Replace(userID uint64, req ReplaceRequest) (*Response, error) {
	if err := s.ensureUser(userID); err != nil {
		return nil, err
	}

	if len(req.RoleIDs) > 0 {
		count, err := s.repo.CountRoles(req.RoleIDs)
		if err != nil {
			return nil, err
		}
		if count != int64(len(req.RoleIDs)) {
			return nil, ErrRoleNotFound
		}
	}

	if err := s.repo.Replace(userID, req.RoleIDs); err != nil {
		return nil, err
	}

	return s.List(userID)
}

func (s *Service) Remove(userID, roleID uint64) error {
	removed, err := s.repo.Remove(userID, roleID)
	if err != nil {
		return err
	}
	if !removed {
		return ErrAssignmentNotFound
	}
	return nil
}

func (s *Service) ensureUser(userID uint64) error {
	exists, err := s.repo.UserExists(userID)
	if err != nil {
		return err
	}
	if !exists {
		return apperror.ErrUserNotFound
	}
	return nil
}

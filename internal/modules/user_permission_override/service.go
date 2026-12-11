package user_permission_override

import (
	"github.com/hoerilahyar/lms-api/pkg/apperror"
)

var (
	ErrNotFound           = apperror.ErrNotFound.WithMessage("Permission override not found")
	ErrPermissionNotFound = apperror.ErrBadRequest.WithMessage("One or more permissions not found")
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(userID uint64) ([]Response, error) {
	if err := s.ensureUser(userID); err != nil {
		return nil, err
	}

	rows, err := s.repo.List(userID)
	if err != nil {
		return nil, err
	}

	result := make([]Response, 0, len(rows))
	for _, item := range rows {
		result = append(result, Response{
			ID:     item.ID,
			UserID: item.UserID,
			Permission: PermissionDTO{
				ID:   item.Permission.ID,
				Name: item.Permission.Name,
				Code: item.Permission.Code,
			},
			Effect: item.Effect,
		})
	}

	return result, nil
}

func (s *Service) Replace(userID uint64, req SetRequest) ([]Response, error) {
	if err := s.ensureUser(userID); err != nil {
		return nil, err
	}

	ids := make([]uint64, 0, len(req.Permissions))
	rows := make([]UserPermissionOverride, 0, len(req.Permissions))
	for _, input := range req.Permissions {
		ids = append(ids, input.PermissionID)
		rows = append(rows, UserPermissionOverride{
			UserID:       userID,
			PermissionID: input.PermissionID,
			Effect:       input.Effect,
		})
	}

	if len(ids) > 0 {
		count, err := s.repo.CountPermissions(ids)
		if err != nil {
			return nil, err
		}
		if count != int64(len(ids)) {
			return nil, ErrPermissionNotFound
		}
	}

	if err := s.repo.Replace(userID, ids, rows); err != nil {
		return nil, err
	}

	return s.List(userID)
}

func (s *Service) Remove(userID, permissionID uint64) error {
	removed, err := s.repo.Remove(userID, permissionID)
	if err != nil {
		return err
	}
	if !removed {
		return ErrNotFound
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

package user_permission

import (
	"github.com/hoerilahyar/lms-api/pkg/apperror"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(userID uint64) (*Response, error) {
	exists, err := s.repo.UserExists(userID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, apperror.ErrUserNotFound
	}

	permissions, err := s.repo.List(userID)
	if err != nil {
		return nil, err
	}

	return &Response{UserID: userID, Permissions: permissions}, nil
}

package permission

import (
	"errors"
	"strings"

	"gorm.io/gorm"

	"github.com/hoerilahyar/lms-api/pkg/apperror"
)

var (
	ErrPermissionNotFound   = apperror.ErrPermissionNotFound
	ErrPermissionCodeExists = apperror.ErrDuplicate.WithMessage("Permission code already exists")
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(req CreatePermissionRequest) (*PermissionResponse, error) {
	code := strings.ToLower(strings.TrimSpace(req.Code))

	exists, err := s.repo.ExistsByCode(code)
	if err != nil {
		return nil, err
	}

	if exists {
		return nil, ErrPermissionCodeExists
	}

	item := Permission{
		Name:        strings.TrimSpace(req.Name),
		Code:        code,
		Description: strings.TrimSpace(req.Description),
	}

	if err := s.repo.Create(&item); err != nil {
		return nil, err
	}

	result := ToPermissionResponse(item)
	return &result, nil
}

func (s *Service) GetAll() ([]PermissionResponse, error) {
	items, err := s.repo.FindAll()
	if err != nil {
		return nil, err
	}

	result := make([]PermissionResponse, 0, len(items))

	for _, item := range items {
		result = append(result, ToPermissionResponse(item))
	}

	return result, nil
}

func (s *Service) GetByID(id uint64) (*PermissionResponse, error) {
	item, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPermissionNotFound
		}
		return nil, err
	}

	result := ToPermissionResponse(*item)
	return &result, nil
}

func (s *Service) Update(
	id uint64,
	req UpdatePermissionRequest,
) (*PermissionResponse, error) {
	item, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPermissionNotFound
		}
		return nil, err
	}

	item.Name = strings.TrimSpace(req.Name)
	item.Description = strings.TrimSpace(req.Description)

	if err := s.repo.Update(item); err != nil {
		return nil, err
	}

	result := ToPermissionResponse(*item)
	return &result, nil
}

func (s *Service) Delete(id uint64) error {
	_, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrPermissionNotFound
		}
		return err
	}

	return s.repo.Delete(id)
}

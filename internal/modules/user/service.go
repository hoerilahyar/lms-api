package user

import (
	"errors"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/hoerilahyar/lms-api/pkg/apperror"
)

var (
	ErrNotFound    = apperror.ErrUserNotFound
	ErrEmailExists = apperror.ErrDuplicate.WithMessage("Email already exists")
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(req CreateRequest) (*Response, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))

	exists, err := s.repo.ExistsEmail(email, 0)
	if err != nil {
		return nil, err
	}

	if exists {
		return nil, ErrEmailExists
	}

	passwordHash, err := bcrypt.GenerateFromPassword(
		[]byte(req.Password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return nil, err
	}

	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	u := User{
		Name:     strings.TrimSpace(req.Name),
		Email:    email,
		Password: string(passwordHash),
		IsActive: isActive,
	}

	if err := s.repo.Create(&u); err != nil {
		return nil, err
	}

	result := mapResponse(u)

	return &result, nil
}

func (s *Service) GetAll() ([]Response, error) {
	users, err := s.repo.FindAll()
	if err != nil {
		return nil, err
	}

	result := make([]Response, 0, len(users))

	for _, u := range users {
		result = append(result, mapResponse(u))
	}

	return result, nil
}

func (s *Service) GetByID(id uint64) (*Response, error) {
	u, err := s.repo.FindByID(id)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}

	if err != nil {
		return nil, err
	}

	result := mapResponse(*u)

	return &result, nil
}

func (s *Service) Update(
	id uint64,
	req UpdateRequest,
) (*Response, error) {
	u, err := s.repo.FindByID(id)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}

	if err != nil {
		return nil, err
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))

	exists, err := s.repo.ExistsEmail(email, id)
	if err != nil {
		return nil, err
	}

	if exists {
		return nil, ErrEmailExists
	}

	u.Name = strings.TrimSpace(req.Name)
	u.Email = email

	if req.IsActive != nil {
		u.IsActive = *req.IsActive
	}

	if err := s.repo.Update(u); err != nil {
		return nil, err
	}

	result := mapResponse(*u)

	return &result, nil
}

func (s *Service) Delete(id uint64) error {
	u, err := s.repo.FindByID(id)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrNotFound
	}

	if err != nil {
		return err
	}

	return s.repo.Delete(u)
}

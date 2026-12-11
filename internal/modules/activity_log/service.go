package activity_log

import "github.com/hoerilahyar/lms-api/pkg/response"

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetAll(filter Filter) ([]ActivityLog, *response.Meta, error) {
	if filter.Page == 0 {
		filter.Page = 1
	}
	if filter.Limit == 0 {
		filter.Limit = 20
	}

	items, total, err := s.repo.FindAll(filter)
	if err != nil {
		return nil, nil, err
	}

	return items, &response.Meta{
		Page:       filter.Page,
		Limit:      filter.Limit,
		TotalItems: total,
		TotalPages: int((total + int64(filter.Limit) - 1) / int64(filter.Limit)),
	}, nil
}

func (s *Service) GetByID(id uint64) (*ActivityLog, error) {
	return s.repo.FindByID(id)
}

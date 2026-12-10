package user_permission_override

import (
	"errors"

	"gorm.io/gorm"
)

var ErrNotFound = errors.New("permission override not found")

type Service struct{ repo *Repository }

func NewService(r *Repository) *Service { return &Service{r} }
func (s *Service) List(uid uint64) ([]Response, error) {
	rows, e := s.repo.List(uid)
	if e != nil {
		return nil, e
	}
	out := make([]Response, 0, len(rows))
	for _, v := range rows {
		out = append(out, Response{ID: v.ID, UserID: v.UserID, Permission: PermissionDTO{ID: v.Permission.ID, Name: v.Permission.Name, Code: v.Permission.Code}, Effect: v.Effect})
	}
	return out, nil
}
func (s *Service) Replace(uid uint64, q SetRequest) error { return s.repo.Replace(uid, q.Permissions) }
func (s *Service) Delete(uid, pid uint64) error {
	e := s.repo.Delete(uid, pid)
	if errors.Is(e, gorm.ErrRecordNotFound) {
		return ErrNotFound
	}
	return e
}

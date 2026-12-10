package user_role

type Service struct{ repo *Repository }

func NewService(r *Repository) *Service { return &Service{r} }
func (s *Service) Get(uid uint64) (*Response, error) {
	rows, e := s.repo.List(uid)
	if e != nil {
		return nil, e
	}
	out := &Response{UserID: uid, Roles: make([]RoleDTO, 0, len(rows))}
	for _, v := range rows {
		out.Roles = append(out.Roles, RoleDTO{v.ID, v.Name, v.Code, v.Description})
	}
	return out, nil
}
func (s *Service) Replace(uid uint64, q ReplaceRequest) error { return s.repo.Replace(uid, q.RoleIDs) }
func (s *Service) Remove(uid, rid uint64) error               { return s.repo.Remove(uid, rid) }

package user_permission

type Service struct{ repo *Repository }

func NewService(r *Repository) *Service { return &Service{r} }
func (s *Service) Get(uid uint64) (*Response, error) {
	rows, e := s.repo.GetEffective(uid)
	if e != nil {
		return nil, e
	}
	return &Response{UserID: uid, Permissions: rows}, nil
}

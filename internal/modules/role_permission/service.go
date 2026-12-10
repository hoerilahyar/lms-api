package role_permission

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) AssignPermission(roleID uint64, permissionID uint64) (*RolePermissionResponse, error) {
	if err := s.repo.AssignPermission(roleID, permissionID); err != nil {
		return nil, err
	}

	return &RolePermissionResponse{
		RoleID:       roleID,
		PermissionID: permissionID,
		Message:      "Permission assigned successfully",
	}, nil
}

func (s *Service) RevokePermission(roleID uint64, permissionID uint64) (*RolePermissionResponse, error) {
	if err := s.repo.RevokePermission(roleID, permissionID); err != nil {
		return nil, err
	}

	return &RolePermissionResponse{
		RoleID:       roleID,
		PermissionID: permissionID,
		Message:      "Permission revoked successfully",
	}, nil
}

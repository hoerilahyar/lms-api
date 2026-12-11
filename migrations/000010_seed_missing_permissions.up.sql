INSERT INTO permissions (name, code, description) VALUES
('Create Permissions', 'permission.create', 'Create permissions'),
('Update Permissions', 'permission.update', 'Update permissions'),
('Delete Permissions', 'permission.delete', 'Delete permissions'),
('Manage User Roles', 'user.role.manage', 'Assign and remove user roles'),
('Manage User Permissions', 'user.permission.manage', 'Manage user permission overrides')
ON CONFLICT (code) DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p
WHERE r.code = 'admin'
  AND p.code IN ('permission.create', 'permission.update', 'permission.delete',
                 'user.role.manage', 'user.permission.manage')
ON CONFLICT DO NOTHING;

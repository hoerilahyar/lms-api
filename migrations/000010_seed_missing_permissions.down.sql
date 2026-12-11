DELETE FROM permissions
WHERE code IN ('permission.create', 'permission.update', 'permission.delete',
               'user.role.manage', 'user.permission.manage');

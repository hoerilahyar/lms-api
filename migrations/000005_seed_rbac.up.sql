INSERT INTO roles (name, code, description, is_system) VALUES
('Administrator', 'admin', 'Full system administration access', TRUE),
('Instructor', 'instructor', 'Manages courses and learning materials', TRUE),
('Student', 'student', 'Accesses courses and enrollments', TRUE)
ON CONFLICT (code) DO NOTHING;

INSERT INTO permissions (name, code, description) VALUES
('Read Users', 'user.read', 'View user records'),
('Create Users', 'user.create', 'Create users'),
('Update Users', 'user.update', 'Update users'),
('Delete Users', 'user.delete', 'Delete users'),
('Read Roles', 'role.read', 'View roles'),
('Create Roles', 'role.create', 'Create roles'),
('Update Roles', 'role.update', 'Update roles'),
('Delete Roles', 'role.delete', 'Delete roles'),
('Manage Role Permissions', 'role.permission.manage', 'Assign and revoke permissions for roles'),
('Read Permissions', 'permission.read', 'View permissions'),
('Read Courses', 'course.read', 'View courses'),
('Create Courses', 'course.create', 'Create courses'),
('Update Courses', 'course.update', 'Update courses'),
('Delete Courses', 'course.delete', 'Delete courses'),
('Enroll Courses', 'course.enroll', 'Enroll in courses')
ON CONFLICT (code) DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p
WHERE r.code = 'admin'
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r JOIN permissions p
ON p.code IN ('course.read', 'course.create', 'course.update')
WHERE r.code = 'instructor'
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r JOIN permissions p
ON p.code IN ('course.read', 'course.enroll')
WHERE r.code = 'student'
ON CONFLICT DO NOTHING;

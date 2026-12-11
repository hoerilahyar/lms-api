DELETE FROM role_permissions
WHERE role_id IN (SELECT id FROM roles WHERE code IN ('admin','instructor','student'));
DELETE FROM roles WHERE code IN ('admin','instructor','student');
DELETE FROM permissions WHERE code IN (
'user.read','user.create','user.update','user.delete',
'role.read','role.create','role.update','role.delete','role.permission.manage','permission.read',
'course.read','course.create','course.update','course.delete','course.enroll'
);

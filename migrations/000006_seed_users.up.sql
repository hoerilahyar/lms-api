INSERT INTO users (
    name,
    email,
    password,
    is_active
)
VALUES
(
    'System Administrator',
    'admin@lms.local',
    '$2a$10$qWL4xuHc9dJTtlG5ViYnCe4TqjCSZQV3eNFlKjARSst8sLMrh7CoW',
    TRUE
),
(
    'Hoeril Ahyar',
    'hoeril@lms.local',
    '$2a$10$qWL4xuHc9dJTtlG5ViYnCe4TqjCSZQV3eNFlKjARSst8sLMrh7CoW',
    TRUE
),
(
    'Instructor Demo',
    'instructor@lms.local',
    '$2a$10$qWL4xuHc9dJTtlG5ViYnCe4TqjCSZQV3eNFlKjARSst8sLMrh7CoW',
    TRUE
),
(
    'Student Demo',
    'student@lms.local',
    '$2a$10$qWL4xuHc9dJTtlG5ViYnCe4TqjCSZQV3eNFlKjARSst8sLMrh7CoW',
    TRUE
)
ON CONFLICT DO NOTHING;


-- =========================================
-- ASSIGN USER ROLES
-- =========================================

INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id
FROM users u
JOIN roles r ON
    (u.email = 'admin@lms.local' AND r.code = 'admin')
    OR
    (u.email = 'hoeril@lms.local' AND r.code = 'admin')
    OR
    (u.email = 'instructor@lms.local' AND r.code = 'instructor')
    OR
    (u.email = 'student@lms.local' AND r.code = 'student')
ON CONFLICT (user_id, role_id) DO NOTHING;

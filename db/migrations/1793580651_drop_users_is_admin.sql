-- The admin role in user_roles is now the only source of admin status.
-- Grant it to anyone who had the old flag, then drop the column.
INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id
FROM users u
CROSS JOIN roles r
WHERE u.is_admin AND r.name = 'admin'
ON CONFLICT DO NOTHING;

ALTER TABLE users DROP COLUMN is_admin;

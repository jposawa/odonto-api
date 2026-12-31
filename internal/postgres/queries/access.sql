-- name: GetUserByAuthUID :one
SELECT * FROM users WHERE auth_uid = $1;

-- name: LinkInvitedUser :one
UPDATE users
SET auth_uid = @auth_uid, name = COALESCE(NULLIF(@name::text, ''), name)
WHERE email = @email AND auth_uid IS NULL
RETURNING *;

-- name: CreateUser :one
INSERT INTO users (auth_uid, name, email)
VALUES (@auth_uid, @name, @email)
ON CONFLICT DO NOTHING
RETURNING *;

-- name: ListMemberships :many
SELECT
    clinics.id AS clinic_id,
    clinics.name AS clinic_name,
    ARRAY(
        SELECT permission_key FROM member_effective_permissions
        WHERE member_id = clinic_members.id ORDER BY permission_key
    )::text[] AS permissions
FROM clinic_members
JOIN clinics ON clinics.id = clinic_members.clinic_id
WHERE clinic_members.user_id = $1 AND clinic_members.disabled_at IS NULL
ORDER BY clinics.name, clinics.id;

-- name: ListMembers :many
SELECT
    clinic_members.id,
    users.name,
    users.email,
    ARRAY(
        SELECT roles.name FROM clinic_member_roles
        JOIN roles ON roles.id = clinic_member_roles.role_id
        WHERE clinic_member_roles.member_id = clinic_members.id ORDER BY roles.name
    )::text[] AS roles,
    ARRAY(
        SELECT permission_key FROM member_effective_permissions
        WHERE member_id = clinic_members.id ORDER BY permission_key
    )::text[] AS permissions
FROM clinic_members
JOIN users ON users.id = clinic_members.user_id
WHERE clinic_members.clinic_id = $1 AND clinic_members.disabled_at IS NULL
ORDER BY users.name, clinic_members.id;

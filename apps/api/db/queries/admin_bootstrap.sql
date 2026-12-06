-- name: CreateBootstrapUser :one
INSERT INTO users (
  account_type,
  username,
  display_name,
  profile_visible,
  password_hash,
  password_algo,
  activation_required
) VALUES (
  $1,
  $2,
  $3,
  false,
  $4,
  'argon2id',
  true
)
RETURNING id;

-- name: GrantRole :exec
INSERT INTO role_grants (user_id, role, major_id, granted_by)
VALUES ($1, $2, $3, $4);

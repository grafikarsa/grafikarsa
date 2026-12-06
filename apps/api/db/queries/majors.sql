-- name: ListMajors :many
SELECT id, code, name FROM majors ORDER BY name;

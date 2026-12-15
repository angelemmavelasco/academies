-- name: GetUsers :many
select * from users;

-- name: GetUserByUsername :one
select * from users
where username = $1 limit 1;

-- name: GetUserByEmail :one
select * from users
where email = $1 limit 1;

-- name: CreateUser :one
insert into users (
	username, email, password_hash
) values (
	$1, $2, $3
)
returning *;


-- name: CreateOrganization :one
insert into organizations (
	code, organization, description
) values (
	$1, $2, $3
)
returning *;
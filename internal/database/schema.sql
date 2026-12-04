

create extension if not exists citext;

create DOMAIN email as citext
	check (value ~* '[A-Za-z0-9._+%-]+@[A-Za-z0-9.-]+[.][A-Za-z]+$');

create table if not exists users (
	id uuid primary key default gen_random_uuid(),
	username text not null unique,
	password_hash text not null,
	email email unique
);

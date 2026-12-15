create table if not exists organizations (
	id uuid primary key default gen_random_uuid(),
	code text not null unique,
    organization text not null unique,
    description text default ''
);

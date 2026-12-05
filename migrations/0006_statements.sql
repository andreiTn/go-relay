create table if not exists statements (
    id text primary key,
    account_id text not null references accounts (id),
    window_start timestamptz not null,
    window_end timestamptz not null,
    status text not null,
    units integer,
    total_cents integer
);